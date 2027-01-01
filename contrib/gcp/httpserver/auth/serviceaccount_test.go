package auth_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	gcpauth "github.com/bitwizeshift/go-http-middleware/contrib/gcp/httpserver/auth"
	gcpauthtest "github.com/bitwizeshift/go-http-middleware/contrib/gcp/httpserver/auth/authtest"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth"
	"github.com/bitwizeshift/go-http-middleware/httpserver/auth/authtest"
)

func TestServiceAccountVerifier_Verify(t *testing.T) {
	t.Parallel()

	const email = "caller@project.iam.gserviceaccount.com"

	accountPayload := gcpauthtest.GooglePayload("account-1")
	iapPayload := gcpauthtest.IAPPayload("account-1")

	verifiedEmailPayload := gcpauthtest.GooglePayload("account-1")
	verifiedEmailPayload.Claims = map[string]any{
		"email":          email,
		"email_verified": true,
	}

	unverifiedEmailPayload := gcpauthtest.GooglePayload("account-1")
	unverifiedEmailPayload.Claims = map[string]any{
		"email":          email,
		"email_verified": false,
	}

	testCases := []struct {
		name           string
		audience       string
		serviceAccount string
		validator      gcpauth.Validator
		want           auth.Subject
		wantErr        error
	}{
		{
			name:           "UniqueIDMatches",
			audience:       "audience",
			serviceAccount: "account-1",
			validator:      fixedValidator(accountPayload),
			want:           auth.Subject{ID: "account-1"},
			wantErr:        nil,
		}, {
			name:           "VerifiedEmailMatches",
			audience:       "audience",
			serviceAccount: email,
			validator:      fixedValidator(verifiedEmailPayload),
			want:           auth.Subject{ID: "account-1"},
			wantErr:        nil,
		}, {
			name:           "TokenAndAudienceForwarded",
			audience:       "audience",
			serviceAccount: "account-1",
			validator:      exactValidator(accountPayload, "token", "audience"),
			want:           auth.Subject{ID: "account-1"},
			wantErr:        nil,
		}, {
			name:           "UnverifiedEmailMatches",
			audience:       "audience",
			serviceAccount: email,
			validator:      fixedValidator(unverifiedEmailPayload),
			want:           auth.Subject{},
			wantErr:        &auth.AuthenticationError{Err: gcpauth.ErrServiceAccount},
		}, {
			name:           "AccountDoesNotMatch",
			audience:       "audience",
			serviceAccount: "account-2",
			validator:      fixedValidator(verifiedEmailPayload),
			want:           auth.Subject{},
			wantErr:        &auth.AuthenticationError{Err: gcpauth.ErrServiceAccount},
		}, {
			name:           "EmptyServiceAccount",
			audience:       "audience",
			serviceAccount: "",
			validator:      fixedValidator(accountPayload),
			want:           auth.Subject{},
			wantErr:        &auth.AuthenticationError{Err: gcpauth.ErrServiceAccount},
		}, {
			name:           "EmptyAudience",
			audience:       "",
			serviceAccount: "account-1",
			validator:      fixedValidator(accountPayload),
			want:           auth.Subject{},
			wantErr:        &auth.AuthenticationError{Err: gcpauth.ErrMissingAudience},
		}, {
			name:           "TokenNotIssuedByGoogle",
			audience:       "audience",
			serviceAccount: "account-1",
			validator:      fixedValidator(iapPayload),
			want:           auth.Subject{},
			wantErr:        &auth.AuthenticationError{Err: gcpauth.ErrIssuer},
		}, {
			name:           "TokenRejected",
			audience:       "audience",
			serviceAccount: "account-1",
			validator:      errValidator(errTest),
			want:           auth.Subject{},
			wantErr:        &auth.AuthenticationError{Err: errTest},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := &gcpauth.ServiceAccountVerifier{
				Audience:       tc.audience,
				ServiceAccount: tc.serviceAccount,
				Validator:      tc.validator,
			}
			ctx := t.Context()

			// Act
			subject, err := sut.Verify(ctx, "token")

			// Assert
			opts := cmp.Options{authtest.CompareAuthenticationErrors()}
			if got, want := err, tc.wantErr; !cmp.Equal(got, want, opts) {
				t.Fatalf("ServiceAccountVerifier.Verify(...) error = %v, want %v", got, want)
			}
			if got, want := subject, tc.want; !cmp.Equal(got, want) {
				t.Errorf("ServiceAccountVerifier.Verify(...) mismatch (-want +got):\n%s", cmp.Diff(want, got))
			}
		})
	}
}
