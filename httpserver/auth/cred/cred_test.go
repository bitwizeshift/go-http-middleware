package cred_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/cred"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/cred/credtest"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func requestWithHeader(name, value string) *http.Request {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set(name, value)
	return request
}

func requestWithCookie(name, value string) *http.Request {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.AddCookie(&http.Cookie{Name: name, Value: value})
	return request
}

func TestCredentialError_Error(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		want string
	}{
		{
			name: "ReportsKind",
			want: "cookie",
		}, {
			name: "ReportsField",
			want: `"session"`,
		}, {
			name: "ReportsReason",
			want: "test error",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := &cred.CredentialError{
				Kind:   cred.KindCookie,
				Field:  "session",
				Reason: errors.New("test error"),
			}

			// Act
			message := sut.Error()
			reported := strings.Contains(message, tc.want)

			// Assert
			if got, want := reported, true; !cmp.Equal(got, want) {
				t.Errorf("CredentialError.Error() = %q, want substring %q", message, tc.want)
			}
		})
	}
}

func TestCredentialError_Unwrap_ReturnsReason(t *testing.T) {
	t.Parallel()

	// Arrange
	testErr := errors.New("test error")
	sut := &cred.CredentialError{
		Kind:   cred.KindCookie,
		Field:  "session",
		Reason: testErr,
	}

	// Act
	err := sut.Unwrap()

	// Assert
	if got, want := err, testErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
		t.Fatalf("CredentialError.Unwrap() = %v, want %v", got, want)
	}
}

func TestCredentialReaderFunc_ReadCredential(t *testing.T) {
	t.Parallel()

	testErr := errors.New("test error")
	testCases := []struct {
		name    string
		request *http.Request
		want    cred.Credential
		wantErr error
	}{
		{
			name:    "FuncReturnsCredential",
			request: requestWithHeader("X-Credential", "secret"),
			want:    "secret",
			wantErr: nil,
		}, {
			name:    "FuncReturnsError",
			request: httptest.NewRequest(http.MethodGet, "/", nil),
			want:    "",
			wantErr: testErr,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := cred.CredentialReaderFunc(func(r *http.Request) (cred.Credential, error) {
				return cred.Credential(r.Header.Get("X-Credential")), tc.wantErr
			})

			// Act
			credential, err := sut.ReadCredential(tc.request)

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("CredentialReaderFunc.ReadCredential(...) error = %v, want %v", got, want)
			}
			if got, want := credential, tc.want; !cmp.Equal(got, want) {
				t.Errorf("CredentialReaderFunc.ReadCredential(...) = %q, want %q", got, want)
			}
		})
	}
}

func TestBearer(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		request *http.Request
		want    cred.Credential
		wantErr *cred.CredentialError
	}{
		{
			name:    "MissingBearerField",
			request: httptest.NewRequest(http.MethodGet, "/", nil),
			wantErr: &cred.CredentialError{
				Kind:   cred.KindScheme,
				Field:  "Bearer",
				Reason: cred.ErrMissingHeader,
			},
		}, {
			name:    "ContainsEmptyBearerField",
			request: requestWithHeader("Authorization", "Bearer "),
			wantErr: &cred.CredentialError{
				Kind:   cred.KindScheme,
				Field:  "Bearer",
				Reason: cred.ErrMissingAuthCredential,
			},
		}, {
			name:    "ContainsAuthorizationToken",
			request: requestWithHeader("Authorization", "Bearer auth"),
			want:    "auth",
			wantErr: nil,
		}, {
			name:    "DifferentSchemeCase",
			request: requestWithHeader("Authorization", "bearer auth"),
			want:    "auth",
			wantErr: nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			req := tc.request
			sut := cred.Bearer()

			// Act
			credential, e := sut.ReadCredential(req)
			err, _ := errors.AsType[*cred.CredentialError](e)

			// Assert
			opts := cmp.Options{credtest.CompareCredentialErrors()}
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, opts) {
				t.Fatalf("Bearer() error mismatch (-want +got):\n%s", cmp.Diff(want, got, opts))
			}
			if got, want := credential, tc.want; !cmp.Equal(got, want) {
				t.Errorf("Bearer() = %v, want %v", got, want)
			}
		})
	}
}

func TestScheme(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		request *http.Request
		want    cred.Credential
		wantErr error
	}{
		{
			name:    "Present",
			request: requestWithHeader("Authorization", "Basic secret"),
			want:    "secret",
			wantErr: nil,
		}, {
			name:    "DifferentSchemeCase",
			request: requestWithHeader("Authorization", "bAsIc secret"),
			want:    "secret",
			wantErr: nil,
		}, {
			name:    "OtherScheme",
			request: requestWithHeader("Authorization", "Bearer secret"),
			want:    "",
			wantErr: &cred.CredentialError{
				Kind:   cred.KindScheme,
				Field:  "Basic",
				Reason: cred.ErrMissingHeader,
			},
		}, {
			name:    "Absent",
			request: httptest.NewRequest(http.MethodGet, "/", nil),
			want:    "",
			wantErr: &cred.CredentialError{
				Kind:   cred.KindScheme,
				Field:  "Basic",
				Reason: cred.ErrMissingHeader,
			},
		}, {
			name:    "EmptyCredential",
			request: requestWithHeader("Authorization", "Basic "),
			want:    "",
			wantErr: &cred.CredentialError{
				Kind:   cred.KindScheme,
				Field:  "Basic",
				Reason: cred.ErrMissingAuthCredential,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := cred.Scheme("Basic")

			// Act
			credential, err := sut.ReadCredential(tc.request)

			// Assert
			opts := cmp.Options{credtest.CompareCredentialErrors()}
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, opts) {
				t.Fatalf("Scheme(...).ReadCredential(...) error = %v, want %v", got, want)
			}
			if got, want := credential, tc.want; !cmp.Equal(got, want) {
				t.Errorf("Scheme(...).ReadCredential(...) = %q, want %q", got, want)
			}
		})
	}
}

func TestHeader(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		request *http.Request
		want    cred.Credential
		wantErr error
	}{
		{
			name:    "Present",
			request: requestWithHeader("X-Api-Key", "secret"),
			want:    "secret",
			wantErr: nil,
		}, {
			name:    "DifferentNameCase",
			request: requestWithHeader("x-api-key", "secret"),
			want:    "secret",
			wantErr: nil,
		}, {
			name:    "SurroundingWhitespace",
			request: requestWithHeader("X-Api-Key", "  secret  "),
			want:    "secret",
			wantErr: nil,
		}, {
			name:    "Absent",
			request: httptest.NewRequest(http.MethodGet, "/", nil),
			want:    "",
			wantErr: &cred.CredentialError{
				Kind:   cred.KindHeader,
				Field:  "X-Api-Key",
				Reason: cred.ErrMissingHeader,
			},
		}, {
			name:    "OtherHeader",
			request: requestWithHeader("X-Other", "secret"),
			want:    "",
			wantErr: &cred.CredentialError{
				Kind:   cred.KindHeader,
				Field:  "X-Api-Key",
				Reason: cred.ErrMissingHeader,
			},
		}, {
			name:    "EmptyValue",
			request: requestWithHeader("X-Api-Key", ""),
			want:    "",
			wantErr: &cred.CredentialError{
				Kind:   cred.KindHeader,
				Field:  "X-Api-Key",
				Reason: cred.ErrMissingHeader,
			},
		}, {
			name:    "OnlyWhitespace",
			request: requestWithHeader("X-Api-Key", "  "),
			want:    "",
			wantErr: &cred.CredentialError{
				Kind:   cred.KindHeader,
				Field:  "X-Api-Key",
				Reason: cred.ErrMissingHeader,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := cred.Header("X-Api-Key")

			// Act
			credential, err := sut.ReadCredential(tc.request)

			// Assert
			opts := cmp.Options{credtest.CompareCredentialErrors()}
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, opts) {
				t.Fatalf("Header(...).ReadCredential(...) error = %v, want %v", got, want)
			}
			if got, want := credential, tc.want; !cmp.Equal(got, want) {
				t.Errorf("Header(...).ReadCredential(...) = %q, want %q", got, want)
			}
		})
	}
}

func TestCookie(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		request *http.Request
		want    cred.Credential
		wantErr error
	}{
		{
			name:    "Present",
			request: requestWithCookie("session", "secret"),
			want:    "secret",
			wantErr: nil,
		}, {
			name:    "Absent",
			request: httptest.NewRequest(http.MethodGet, "/", nil),
			want:    "",
			wantErr: &cred.CredentialError{
				Kind:   cred.KindCookie,
				Field:  "session",
				Reason: http.ErrNoCookie,
			},
		}, {
			name:    "OtherCookie",
			request: requestWithCookie("other", "secret"),
			want:    "",
			wantErr: &cred.CredentialError{
				Kind:   cred.KindCookie,
				Field:  "session",
				Reason: http.ErrNoCookie,
			},
		}, {
			name:    "EmptyValue",
			request: requestWithCookie("session", ""),
			want:    "",
			wantErr: &cred.CredentialError{
				Kind:   cred.KindCookie,
				Field:  "session",
				Reason: http.ErrNoCookie,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := cred.Cookie("session")

			// Act
			credential, err := sut.ReadCredential(tc.request)

			// Assert
			opts := cmp.Options{credtest.CompareCredentialErrors()}
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, opts) {
				t.Fatalf("Cookie(...).ReadCredential(...) error = %v, want %v", got, want)
			}
			if got, want := credential, tc.want; !cmp.Equal(got, want) {
				t.Errorf("Cookie(...).ReadCredential(...) = %q, want %q", got, want)
			}
		})
	}
}

func TestFirstCredential(t *testing.T) {
	t.Parallel()

	testErr := errors.New("test error")
	testCases := []struct {
		name    string
		readers []cred.CredentialReader
		want    cred.Credential
		wantErr error
	}{
		{
			name: "FirstReaderSucceeds",
			readers: []cred.CredentialReader{
				credtest.StaticReader("first"),
				credtest.ErrReader(cred.KindCookie, "session", testErr),
			},
			want:    "first",
			wantErr: nil,
		}, {
			name: "LaterReaderSucceeds",
			readers: []cred.CredentialReader{
				credtest.ErrReader(cred.KindHeader, "X-Api-Key", testErr),
				credtest.StaticReader("second"),
			},
			want:    "second",
			wantErr: nil,
		}, {
			name: "SeveralReadersSucceed",
			readers: []cred.CredentialReader{
				credtest.StaticReader("first"),
				credtest.StaticReader("second"),
			},
			want:    "first",
			wantErr: nil,
		}, {
			name: "AllReadersFail",
			readers: []cred.CredentialReader{
				credtest.ErrReader(cred.KindHeader, "X-Api-Key", testErr),
				credtest.ErrReader(cred.KindCookie, "session", testErr),
			},
			want:    "",
			wantErr: testErr,
		}, {
			name:    "NoReaders",
			readers: nil,
			want:    "",
			wantErr: cred.ErrNoCredential,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := cred.FirstCredential(tc.readers...)
			request := httptest.NewRequest(http.MethodGet, "/", nil)

			// Act
			credential, err := sut.ReadCredential(request)

			// Assert
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Fatalf("FirstCredential(...).ReadCredential(...) error = %v, want %v", got, want)
			}
			if got, want := credential, tc.want; !cmp.Equal(got, want) {
				t.Errorf("FirstCredential(...).ReadCredential(...) = %q, want %q", got, want)
			}
		})
	}
}
