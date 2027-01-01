package auth_test

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	oauth2auth "github.com/bitwizeshift/go-http-middleware/contrib/oauth2/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/httpclient/httpclienttest"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
)

const endpoint = "https://issuer.example/introspect"

// tokenAsSubject returns an active token whose subject is token.
func tokenAsSubject(_ context.Context, token string) (oauth2auth.TokenInfo, error) {
	return oauth2auth.TokenInfo{Active: true, Subject: token}, nil
}

func newResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

// introspectionServer starts a server that responds to every request with body,
// and returns its URL.
func introspectionServer(t testing.TB, body string) string {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(server.Close)
	return server.URL
}

// basicAuth returns the Authorization header value for username and password.
func basicAuth(username, password string) string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(username+":"+password))
}

// sentRequest is the content of a request that a [recordingTransport] received.
type sentRequest struct {
	Method string
	URL    string
	Header http.Header
	Form   url.Values
}

// recordingTransport is an [http.RoundTripper] that stores the content of the
// request and responds with an active token.
type recordingTransport struct {
	sent sentRequest
}

func (rt *recordingTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if err := r.ParseForm(); err != nil {
		return nil, err
	}
	rt.sent = sentRequest{
		Method: r.Method,
		URL:    r.URL.String(),
		Header: r.Header,
		Form:   r.PostForm,
	}
	return newResponse(http.StatusOK, `{"active":true}`), nil
}

var _ http.RoundTripper = (*recordingTransport)(nil)

func TestTokenInfoFrom(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		subject auth.Subject
		want    oauth2auth.TokenInfo
		wantOK  bool
	}{
		{
			name:    "InfoPresent",
			subject: auth.Subject{Details: oauth2auth.TokenInfo{Subject: "user-1"}},
			want:    oauth2auth.TokenInfo{Subject: "user-1"},
			wantOK:  true,
		}, {
			name:    "NoDetails",
			subject: auth.Subject{ID: "user-1"},
			want:    oauth2auth.TokenInfo{},
			wantOK:  false,
		}, {
			name:    "OtherDetails",
			subject: auth.Subject{Details: "user-1"},
			want:    oauth2auth.TokenInfo{},
			wantOK:  false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			subject := tc.subject

			// Act
			info, ok := oauth2auth.TokenInfoFrom(subject)

			// Assert
			if got, want := ok, tc.wantOK; !cmp.Equal(got, want) {
				t.Fatalf("TokenInfoFrom(...) ok = %t, want %t", got, want)
			}
			if got, want := info, tc.want; !cmp.Equal(got, want) {
				t.Errorf("TokenInfoFrom(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}

func TestTokenInfo_UnmarshalJSON(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		data    string
		want    oauth2auth.TokenInfo
		wantErr error
	}{
		{
			name: "AllMembers",
			data: `{
				"active": true,
				"sub": "user-1",
				"scope": "read write",
				"client_id": "client-1",
				"iss": "https://issuer.example",
				"aud": ["api", "admin"],
				"exp": 1700000000
			}`,
			want: oauth2auth.TokenInfo{
				Active:   true,
				Subject:  "user-1",
				Scope:    "read write",
				ClientID: "client-1",
				Issuer:   "https://issuer.example",
				Audience: []string{"api", "admin"},
				Expires:  1700000000,
			},
			wantErr: nil,
		}, {
			name:    "InactiveToken",
			data:    `{"active":false}`,
			want:    oauth2auth.TokenInfo{},
			wantErr: nil,
		}, {
			name:    "AudienceString",
			data:    `{"active":true,"aud":"api"}`,
			want:    oauth2auth.TokenInfo{Active: true, Audience: []string{"api"}},
			wantErr: nil,
		}, {
			name:    "AudienceNull",
			data:    `{"active":true,"aud":null}`,
			want:    oauth2auth.TokenInfo{Active: true},
			wantErr: nil,
		}, {
			name:    "UnknownMember",
			data:    `{"active":true,"token_type":"Bearer"}`,
			want:    oauth2auth.TokenInfo{Active: true},
			wantErr: nil,
		}, {
			name:    "AudienceNotString",
			data:    `{"aud":1}`,
			want:    oauth2auth.TokenInfo{},
			wantErr: cmpopts.AnyError,
		}, {
			name:    "ActiveNotBool",
			data:    `{"active":"true"}`,
			want:    oauth2auth.TokenInfo{},
			wantErr: cmpopts.AnyError,
		}, {
			name:    "TruncatedJSON",
			data:    `{`,
			want:    oauth2auth.TokenInfo{},
			wantErr: io.ErrUnexpectedEOF,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			var sut oauth2auth.TokenInfo
			data := []byte(tc.data)

			// Act
			err := sut.UnmarshalJSON(data)

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("TokenInfo.UnmarshalJSON(...) error = %v, want %v", got, want)
			}
			if got, want := sut, tc.want; !cmp.Equal(got, want) {
				t.Errorf("TokenInfo.UnmarshalJSON(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}

func TestIntrospectorFunc_Introspect(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := oauth2auth.IntrospectorFunc(tokenAsSubject)
	ctx := t.Context()
	wantInfo := oauth2auth.TokenInfo{Active: true, Subject: "token"}

	// Act
	info, err := sut.Introspect(ctx, "token")

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("IntrospectorFunc.Introspect(...) error = %v, want %v", got, want)
	}
	if got, want := info, wantInfo; !cmp.Equal(got, want) {
		t.Errorf("IntrospectorFunc.Introspect(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
	}
}

func TestHTTPIntrospector_Introspect(t *testing.T) {
	t.Parallel()

	testErr := errors.New("test error")

	testCases := []struct {
		name      string
		endpoint  string
		transport http.RoundTripper
		want      oauth2auth.TokenInfo
		wantErr   error
	}{
		{
			name:     "ActiveToken",
			endpoint: endpoint,
			transport: httpclienttest.FixedRoundTripper(
				newResponse(http.StatusOK, `{"active":true,"sub":"user-1","aud":"api"}`),
			),
			want: oauth2auth.TokenInfo{
				Active:   true,
				Subject:  "user-1",
				Audience: []string{"api"},
			},
			wantErr: nil,
		}, {
			name:     "InactiveToken",
			endpoint: endpoint,
			transport: httpclienttest.FixedRoundTripper(
				newResponse(http.StatusOK, `{"active":false}`),
			),
			want:    oauth2auth.TokenInfo{},
			wantErr: nil,
		}, {
			name:     "ClientRejected",
			endpoint: endpoint,
			transport: httpclienttest.FixedRoundTripper(
				newResponse(http.StatusUnauthorized, `{"error":"invalid_client"}`),
			),
			want:    oauth2auth.TokenInfo{},
			wantErr: oauth2auth.ErrStatus,
		}, {
			name:     "TruncatedResponse",
			endpoint: endpoint,
			transport: httpclienttest.FixedRoundTripper(
				newResponse(http.StatusOK, `{`),
			),
			want:    oauth2auth.TokenInfo{},
			wantErr: io.ErrUnexpectedEOF,
		}, {
			name:      "TransportFails",
			endpoint:  endpoint,
			transport: httpclienttest.ErrRoundTripper(testErr),
			want:      oauth2auth.TokenInfo{},
			wantErr:   testErr,
		}, {
			name:      "MalformedEndpoint",
			endpoint:  "https://issuer.example/%zz",
			transport: httpclienttest.EchoRoundTripper(),
			want:      oauth2auth.TokenInfo{},
			wantErr:   url.EscapeError("%zz"),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := &oauth2auth.HTTPIntrospector{
				Endpoint: tc.endpoint,
				Client:   &http.Client{Transport: tc.transport},
			}
			ctx := t.Context()

			// Act
			info, err := sut.Introspect(ctx, "token")

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("HTTPIntrospector.Introspect(...) error = %v, want %v", got, want)
			}
			if got, want := info, tc.want; !cmp.Equal(got, want) {
				t.Errorf("HTTPIntrospector.Introspect(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}

func TestHTTPIntrospector_Introspect_AnyToken_SendsRequest(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		clientID     string
		clientSecret string
		token        string
		want         sentRequest
	}{
		{
			name:         "PlainValues",
			clientID:     "client-1",
			clientSecret: "secret",
			token:        "token",
			want: sentRequest{
				Method: http.MethodPost,
				URL:    endpoint,
				Header: http.Header{
					"Accept":        {"application/json"},
					"Authorization": {basicAuth("client-1", "secret")},
					"Content-Type":  {"application/x-www-form-urlencoded"},
				},
				Form: url.Values{
					"token":           {"token"},
					"token_type_hint": {"access_token"},
				},
			},
		}, {
			name:         "ReservedCharacters",
			clientID:     "client:1",
			clientSecret: "s&cret+",
			token:        "token+/=",
			want: sentRequest{
				Method: http.MethodPost,
				URL:    endpoint,
				Header: http.Header{
					"Accept":        {"application/json"},
					"Authorization": {basicAuth("client%3A1", "s%26cret%2B")},
					"Content-Type":  {"application/x-www-form-urlencoded"},
				},
				Form: url.Values{
					"token":           {"token+/="},
					"token_type_hint": {"access_token"},
				},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			transport := &recordingTransport{}
			sut := &oauth2auth.HTTPIntrospector{
				Endpoint:     endpoint,
				ClientID:     tc.clientID,
				ClientSecret: tc.clientSecret,
				Client:       &http.Client{Transport: transport},
			}
			ctx := t.Context()
			wantInfo := oauth2auth.TokenInfo{Active: true}

			// Act
			info, err := sut.Introspect(ctx, tc.token)

			// Assert
			if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("HTTPIntrospector.Introspect(...) error = %v, want %v", got, want)
			}
			if got, want := info, wantInfo; !cmp.Equal(got, want) {
				t.Errorf("HTTPIntrospector.Introspect(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
			}
			if got, want := transport.sent, tc.want; !cmp.Equal(got, want) {
				t.Errorf("HTTPIntrospector.Introspect(...) request mismatch (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}

func TestHTTPIntrospector_Introspect_NilClient_UsesDefaultClient(t *testing.T) {
	t.Parallel()

	// Arrange
	sut := &oauth2auth.HTTPIntrospector{
		Endpoint: introspectionServer(t, `{"active":true,"sub":"user-1"}`),
	}
	ctx := t.Context()
	wantInfo := oauth2auth.TokenInfo{Active: true, Subject: "user-1"}

	// Act
	info, err := sut.Introspect(ctx, "token")

	// Assert
	if got, want := err, error(nil); !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("HTTPIntrospector.Introspect(...) error = %v, want %v", got, want)
	}
	if got, want := info, wantInfo; !cmp.Equal(got, want) {
		t.Errorf("HTTPIntrospector.Introspect(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
	}
}
