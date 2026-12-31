package negotiate_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/internal/negotiate"
)

func TestMediaTypes(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		types  []string
		values []string
		want   int
		wantOK bool
	}{
		{
			name:   "AbsentField",
			types:  []string{"application/json", "text/html"},
			values: nil,
			want:   0,
			wantOK: true,
		}, {
			name:   "AbsentFieldInvalidFirstOffer",
			types:  []string{"", "text/html"},
			values: nil,
			want:   1,
			wantOK: true,
		}, {
			name:   "AbsentFieldNoOffers",
			types:  nil,
			values: nil,
			want:   0,
			wantOK: false,
		}, {
			name:   "EmptyField",
			types:  []string{"application/json", "text/html"},
			values: []string{""},
			want:   0,
			wantOK: false,
		}, {
			name:   "ExactRange",
			types:  []string{"application/json", "text/html"},
			values: []string{"text/html"},
			want:   1,
			wantOK: true,
		}, {
			name:   "ExactRangeMixedCase",
			types:  []string{"application/json", "text/HTML"},
			values: []string{"TEXT/html"},
			want:   1,
			wantOK: true,
		}, {
			name:   "NoMatchingOffer",
			types:  []string{"application/json", "text/html"},
			values: []string{"image/png"},
			want:   0,
			wantOK: false,
		}, {
			name:   "NoMatchingSubtype",
			types:  []string{"text/html"},
			values: []string{"text/plain"},
			want:   0,
			wantOK: false,
		}, {
			name:   "SubtypeWildcard",
			types:  []string{"application/json", "text/html"},
			values: []string{"text/*"},
			want:   1,
			wantOK: true,
		}, {
			name:   "FullWildcard",
			types:  []string{"application/json", "text/html"},
			values: []string{"*/*"},
			want:   0,
			wantOK: true,
		}, {
			name:   "OfferWithoutSubtype",
			types:  []string{"text", "text/html"},
			values: nil,
			want:   1,
			wantOK: true,
		}, {
			name:   "OfferSubtypeWildcard",
			types:  []string{"text/*", "text/html"},
			values: nil,
			want:   1,
			wantOK: true,
		}, {
			name:   "OfferFullWildcard",
			types:  []string{"*/*", "text/html"},
			values: nil,
			want:   1,
			wantOK: true,
		}, {
			name:   "OfferWithWeight",
			types:  []string{"text/html;q=0.5", "text/html"},
			values: nil,
			want:   1,
			wantOK: true,
		}, {
			name:   "OfferMalformedParameter",
			types:  []string{"text/html;level", "text/html"},
			values: nil,
			want:   1,
			wantOK: true,
		}, {
			name:   "OfferLineBreak",
			types:  []string{"text/html\r\n", "text/html"},
			values: nil,
			want:   1,
			wantOK: true,
		}, {
			name:   "HigherWeight",
			types:  []string{"application/json", "text/html"},
			values: []string{"application/json;q=0.5, text/html;q=0.8"},
			want:   1,
			wantOK: true,
		}, {
			name:   "HigherWeightSecondLine",
			types:  []string{"application/json", "text/html"},
			values: []string{"application/json;q=0.5", "text/html"},
			want:   1,
			wantOK: true,
		}, {
			name:   "EqualWeights",
			types:  []string{"application/json", "text/html"},
			values: []string{"text/html, application/json"},
			want:   0,
			wantOK: true,
		}, {
			name:   "DuplicateOffers",
			types:  []string{"application/json", "text/html", "text/html"},
			values: []string{"text/html"},
			want:   1,
			wantOK: true,
		}, {
			name:   "DuplicateRanges",
			types:  []string{"application/json", "text/html"},
			values: []string{"application/json;q=0.1, text/html;q=0.5, application/json;q=0.9"},
			want:   1,
			wantOK: true,
		}, {
			name:   "InvalidRange",
			types:  []string{"application/json", "text/html"},
			values: []string{"application, text/html;q=0.1"},
			want:   1,
			wantOK: true,
		}, {
			name:   "InvalidTypeWildcard",
			types:  []string{"application/json", "text/html"},
			values: []string{"*/json, text/html;q=0.1"},
			want:   1,
			wantOK: true,
		}, {
			name:   "ExactRangeOverridesSubtypeWildcard",
			types:  []string{"text/html", "text/plain"},
			values: []string{"text/*, text/html;q=0.1"},
			want:   1,
			wantOK: true,
		}, {
			name:   "ExactRangeOverridesFullWildcard",
			types:  []string{"application/json", "text/html"},
			values: []string{"application/json;q=0.1, */*"},
			want:   1,
			wantOK: true,
		}, {
			name:   "SubtypeWildcardOverridesFullWildcard",
			types:  []string{"application/json", "text/html"},
			values: []string{"*/*, application/*;q=0.1"},
			want:   1,
			wantOK: true,
		}, {
			name:   "RejectedRangeOverridesWildcard",
			types:  []string{"text/html"},
			values: []string{"*/*, text/html;q=0"},
			want:   0,
			wantOK: false,
		}, {
			name:   "RejectedSubtypeWildcardOverridesFullWildcard",
			types:  []string{"application/json", "text/html"},
			values: []string{"*/*, application/*;q=0"},
			want:   1,
			wantOK: true,
		}, {
			name:   "ParameterOverridesPlainRange",
			types:  []string{"text/html", "text/html;level=1"},
			values: []string{"text/html;q=0.5, text/html;level=1"},
			want:   1,
			wantOK: true,
		}, {
			name:   "PlainRangeAfterParameter",
			types:  []string{"text/html;level=1", "text/html"},
			values: []string{"text/html;level=1;q=0.1, text/html"},
			want:   1,
			wantOK: true,
		}, {
			name:   "PlainRangeMatchesParameterizedOffer",
			types:  []string{"text/html;level=1"},
			values: []string{"text/html"},
			want:   0,
			wantOK: true,
		}, {
			name:   "ParameterAbsentFromOffer",
			types:  []string{"text/html"},
			values: []string{"text/html;level=1"},
			want:   0,
			wantOK: false,
		}, {
			name:   "ParameterValueMismatch",
			types:  []string{"text/html;level=2"},
			values: []string{"text/html;level=1"},
			want:   0,
			wantOK: false,
		}, {
			name:   "ParameterValueCase",
			types:  []string{"text/html;title=A"},
			values: []string{"text/html;title=a"},
			want:   0,
			wantOK: false,
		}, {
			name:   "CharsetValueMixedCase",
			types:  []string{"text/html;charset=UTF-8"},
			values: []string{"text/html;charset=utf-8"},
			want:   0,
			wantOK: true,
		}, {
			name:   "QuotedComma",
			types:  []string{"application/json", "text/html"},
			values: []string{`application/json;title="a,b", text/html;q=0.1`},
			want:   1,
			wantOK: true,
		}, {
			name:   "QuotedCommaMatchesOffer",
			types:  []string{"text/html", `text/html;title="a,b"`},
			values: []string{`text/html;title="a,b"`},
			want:   1,
			wantOK: true,
		}, {
			name:   "QuotedEscapedQuote",
			types:  []string{"text/html", `text/html;title="a\",b"`},
			values: []string{`text/html;title="a\",b"`},
			want:   1,
			wantOK: true,
		}, {
			name:   "WeightZero",
			types:  []string{"text/html"},
			values: []string{"text/html;q=0"},
			want:   0,
			wantOK: false,
		}, {
			name:   "WeightZeroThreeDigits",
			types:  []string{"text/html"},
			values: []string{"text/html;q=0.000"},
			want:   0,
			wantOK: false,
		}, {
			name:   "WeightSmallest",
			types:  []string{"text/html"},
			values: []string{"text/html;q=0.001"},
			want:   0,
			wantOK: true,
		}, {
			name:   "WeightTenths",
			types:  []string{"application/json", "text/html"},
			values: []string{"application/json;q=0.19, text/html;q=0.2"},
			want:   1,
			wantOK: true,
		}, {
			name:   "WeightHundredths",
			types:  []string{"application/json", "text/html"},
			values: []string{"application/json;q=0.019, text/html;q=0.02"},
			want:   1,
			wantOK: true,
		}, {
			name:   "WeightThousandths",
			types:  []string{"application/json", "text/html"},
			values: []string{"application/json;q=0.123, text/html;q=0.124"},
			want:   1,
			wantOK: true,
		}, {
			name:   "WeightOne",
			types:  []string{"application/json", "text/html"},
			values: []string{"application/json;q=0.999, text/html;q=1"},
			want:   1,
			wantOK: true,
		}, {
			name:   "WeightOneThreeDigits",
			types:  []string{"application/json", "text/html"},
			values: []string{"application/json;q=0.999, text/html;q=1.000"},
			want:   1,
			wantOK: true,
		}, {
			name:   "WeightTrailingPoint",
			types:  []string{"application/json", "text/html"},
			values: []string{"application/json;q=0.999, text/html;q=1."},
			want:   1,
			wantOK: true,
		}, {
			name:   "WeightEmpty",
			types:  []string{"text/html"},
			values: []string{`text/html;q=""`},
			want:   0,
			wantOK: false,
		}, {
			name:   "WeightAboveOne",
			types:  []string{"text/html"},
			values: []string{"text/html;q=1.001"},
			want:   0,
			wantOK: false,
		}, {
			name:   "WeightNegative",
			types:  []string{"text/html"},
			values: []string{"text/html;q=-1"},
			want:   0,
			wantOK: false,
		}, {
			name:   "WeightFourDigits",
			types:  []string{"text/html"},
			values: []string{"text/html;q=0.1234"},
			want:   0,
			wantOK: false,
		}, {
			name:   "WeightWithoutPoint",
			types:  []string{"text/html"},
			values: []string{"text/html;q=05"},
			want:   0,
			wantOK: false,
		}, {
			name:   "WeightNotNumeric",
			types:  []string{"text/html"},
			values: []string{"text/html;q=0.x"},
			want:   0,
			wantOK: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := negotiate.MediaTypes(tc.types...)

			// Act
			index, ok := sut(tc.values)

			// Assert
			if got, want := ok, tc.wantOK; !cmp.Equal(got, want) {
				t.Fatalf("Matcher(...) = %v, want %v", got, want)
			}
			if got, want := index, tc.want; !cmp.Equal(got, want) {
				t.Errorf("Matcher(...) = %d, want %d", got, want)
			}
		})
	}
}
