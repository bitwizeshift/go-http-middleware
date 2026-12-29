package auth_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"google.golang.org/api/idtoken"

	gcpauth "github.com/bitwizeshift/go-http-middleware/contrib/gcp/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/authtest"
)

const googleIssuer = "https://accounts.google.com"

var (
	errTest = errors.New("test error")

	// errNotExact is the error that exactValidator reports for a token or an
	// audience that it does not expect.
	errNotExact = errors.New("token or audience mismatch")
)

func fixedValidator(payload *idtoken.Payload) gcpauth.Validator {
	return gcpauth.ValidatorFunc(func(context.Context, string, string) (*idtoken.Payload, error) {
		return payload, nil
	})
}

func errValidator(err error) gcpauth.Validator {
	return gcpauth.ValidatorFunc(func(context.Context, string, string) (*idtoken.Payload, error) {
		return nil, err
	})
}

// exactValidator returns payload only for wantToken and wantAudience, and
// reports errNotExact otherwise.
func exactValidator(payload *idtoken.Payload, wantToken, wantAudience string) gcpauth.Validator {
	return gcpauth.ValidatorFunc(func(_ context.Context, idToken, audience string) (*idtoken.Payload, error) {
		if idToken != wantToken || audience != wantAudience {
			return nil, errNotExact
		}
		return payload, nil
	})
}

func payloadFrom(issuer string) *idtoken.Payload {
	return &idtoken.Payload{Issuer: issuer, Subject: "user-1"}
}

func TestIDTokenVerifier_Verify(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		validator gcpauth.Validator
		want      auth.Subject
		wantErr   error
	}{
		{
			name:      "TokenAccepted",
			validator: fixedValidator(payloadFrom(googleIssuer)),
			want:      auth.Subject{ID: "user-1"},
			wantErr:   nil,
		}, {
			name:      "TokenRejected",
			validator: errValidator(errTest),
			want:      auth.Subject{},
			wantErr:   &auth.AuthenticationError{Err: errTest},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := &gcpauth.IDTokenVerifier{Validator: tc.validator}
			ctx := t.Context()

			// Act
			subject, err := sut.Verify(ctx, "token")

			// Assert
			opts := cmp.Options{authtest.CompareAuthenticationErrors()}
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, opts) {
				t.Fatalf("IDTokenVerifier.Verify(...) error = %v, want %v", got, want)
			}
			if got, want := subject, tc.want; !cmp.Equal(got, want) {
				t.Errorf("IDTokenVerifier.Verify(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}

func TestIDTokenVerifier_VerifyPayload(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		audience  string
		issuers   []string
		validator gcpauth.Validator
		want      *idtoken.Payload
		wantErr   error
	}{
		{
			name:      "DefaultIssuer",
			audience:  "",
			issuers:   nil,
			validator: fixedValidator(payloadFrom(googleIssuer)),
			want:      payloadFrom(googleIssuer),
			wantErr:   nil,
		}, {
			name:      "DefaultIssuerShortForm",
			audience:  "",
			issuers:   nil,
			validator: fixedValidator(payloadFrom("accounts.google.com")),
			want:      payloadFrom("accounts.google.com"),
			wantErr:   nil,
		}, {
			name:      "NotDefaultIssuer",
			audience:  "",
			issuers:   nil,
			validator: fixedValidator(payloadFrom(gcpauth.IAPIssuer)),
			want:      nil,
			wantErr:   &auth.AuthenticationError{Err: gcpauth.ErrIssuer},
		}, {
			name:      "ListedIssuer",
			audience:  "",
			issuers:   []string{gcpauth.IAPIssuer},
			validator: fixedValidator(payloadFrom(gcpauth.IAPIssuer)),
			want:      payloadFrom(gcpauth.IAPIssuer),
			wantErr:   nil,
		}, {
			name:      "DefaultIssuerNotListed",
			audience:  "",
			issuers:   []string{gcpauth.IAPIssuer},
			validator: fixedValidator(payloadFrom(googleIssuer)),
			want:      nil,
			wantErr:   &auth.AuthenticationError{Err: gcpauth.ErrIssuer},
		}, {
			name:      "TokenAndAudienceForwarded",
			audience:  "audience",
			issuers:   nil,
			validator: exactValidator(payloadFrom(googleIssuer), "token", "audience"),
			want:      payloadFrom(googleIssuer),
			wantErr:   nil,
		}, {
			name:      "TokenRejected",
			audience:  "",
			issuers:   nil,
			validator: errValidator(errTest),
			want:      nil,
			wantErr:   &auth.AuthenticationError{Err: errTest},
		}, {
			name:      "DefaultValidatorMalformedToken",
			audience:  "",
			issuers:   nil,
			validator: nil,
			want:      nil,
			wantErr:   &auth.AuthenticationError{Err: cmpopts.AnyError},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := &gcpauth.IDTokenVerifier{
				Audience:  tc.audience,
				Issuers:   tc.issuers,
				Validator: tc.validator,
			}
			ctx := t.Context()

			// Act
			payload, err := sut.VerifyPayload(ctx, "token")

			// Assert
			opts := cmp.Options{authtest.CompareAuthenticationErrors()}
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, opts) {
				t.Fatalf("IDTokenVerifier.VerifyPayload(...) error = %v, want %v", got, want)
			}
			if got, want := payload, tc.want; !cmp.Equal(got, want) {
				t.Errorf("IDTokenVerifier.VerifyPayload(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}
