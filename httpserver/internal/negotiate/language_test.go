package negotiate_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bitwizeshift/go-http-middleware/httpserver/internal/negotiate"
)

func TestLanguages(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		tags   []string
		values []string
		want   int
		wantOK bool
	}{
		{
			name:   "AbsentField",
			tags:   []string{"en", "fr"},
			values: nil,
			want:   0,
			wantOK: true,
		}, {
			name:   "AbsentFieldInvalidFirstOffer",
			tags:   []string{"", "en"},
			values: nil,
			want:   1,
			wantOK: true,
		}, {
			name:   "AbsentFieldNoOffers",
			tags:   nil,
			values: nil,
			want:   0,
			wantOK: false,
		}, {
			name:   "EmptyField",
			tags:   []string{"en", "fr"},
			values: []string{""},
			want:   0,
			wantOK: false,
		}, {
			name:   "ExactRange",
			tags:   []string{"en", "fr"},
			values: []string{"fr"},
			want:   1,
			wantOK: true,
		}, {
			name:   "ExactRangeMixedCase",
			tags:   []string{"en", "fr-CA"},
			values: []string{"FR-ca"},
			want:   1,
			wantOK: true,
		}, {
			name:   "NumericRegion",
			tags:   []string{"en", "es-419"},
			values: []string{"es-419"},
			want:   1,
			wantOK: true,
		}, {
			name:   "NoMatchingOffer",
			tags:   []string{"en", "fr"},
			values: []string{"de"},
			want:   0,
			wantOK: false,
		}, {
			name:   "RangeLessSpecificThanOffer",
			tags:   []string{"fr-CA"},
			values: []string{"fr"},
			want:   0,
			wantOK: false,
		}, {
			name:   "DuplicateOffers",
			tags:   []string{"en", "fr", "FR"},
			values: []string{"fr"},
			want:   1,
			wantOK: true,
		}, {
			name:   "WildcardOffer",
			tags:   []string{"*", "en"},
			values: []string{"*"},
			want:   1,
			wantOK: true,
		}, {
			name:   "OfferSubtagTooLong",
			tags:   []string{"abcdefghi", "en"},
			values: nil,
			want:   1,
			wantOK: true,
		}, {
			name:   "OfferSubtagEmpty",
			tags:   []string{"en--US", "en"},
			values: nil,
			want:   1,
			wantOK: true,
		}, {
			name:   "OfferPrimarySubtagNumeric",
			tags:   []string{"419", "en"},
			values: nil,
			want:   1,
			wantOK: true,
		}, {
			name:   "OfferUnderscore",
			tags:   []string{"en_US", "en"},
			values: nil,
			want:   1,
			wantOK: true,
		}, {
			name:   "HigherWeight",
			tags:   []string{"en", "fr"},
			values: []string{"en;q=0.5, fr;q=0.8"},
			want:   1,
			wantOK: true,
		}, {
			name:   "HigherWeightThousandths",
			tags:   []string{"en", "fr"},
			values: []string{"en;q=0.123, fr;q=0.124"},
			want:   1,
			wantOK: true,
		}, {
			name:   "ImplicitWeight",
			tags:   []string{"en", "fr"},
			values: []string{"en;q=0.999, fr"},
			want:   1,
			wantOK: true,
		}, {
			name:   "EqualWeights",
			tags:   []string{"en", "fr"},
			values: []string{"fr, en"},
			want:   1,
			wantOK: true,
		}, {
			name:   "EqualWeightsMultipleLines",
			tags:   []string{"en", "fr"},
			values: []string{"fr", "en"},
			want:   1,
			wantOK: true,
		}, {
			name:   "HigherWeightSecondLine",
			tags:   []string{"en", "fr"},
			values: []string{"en;q=0.5", "fr"},
			want:   1,
			wantOK: true,
		}, {
			name:   "WeightWhitespace",
			tags:   []string{"en", "fr"},
			values: []string{"en ; q = 0.5 , fr ; Q = 0.8"},
			want:   1,
			wantOK: true,
		}, {
			name:   "WeightZero",
			tags:   []string{"en"},
			values: []string{"en;q=0"},
			want:   0,
			wantOK: false,
		}, {
			name:   "DuplicateRanges",
			tags:   []string{"en", "fr"},
			values: []string{"en;q=0.1, fr;q=0.5, en;q=0.9"},
			want:   1,
			wantOK: true,
		}, {
			name:   "InvalidRange",
			tags:   []string{"en", "fr"},
			values: []string{"en_US, fr;q=0.1"},
			want:   1,
			wantOK: true,
		}, {
			name:   "InvalidWeight",
			tags:   []string{"en", "fr"},
			values: []string{"en;q=2, fr;q=0.1"},
			want:   1,
			wantOK: true,
		}, {
			name:   "WeightWithoutValue",
			tags:   []string{"en", "fr"},
			values: []string{"en;q, fr;q=0.1"},
			want:   1,
			wantOK: true,
		}, {
			name:   "UnknownParameter",
			tags:   []string{"en", "fr"},
			values: []string{"en;level=1, fr;q=0.1"},
			want:   1,
			wantOK: true,
		}, {
			name:   "FallbackToParent",
			tags:   []string{"en", "fr"},
			values: []string{"fr-CA"},
			want:   1,
			wantOK: true,
		}, {
			name:   "FallbackToGrandparent",
			tags:   []string{"en", "zh"},
			values: []string{"zh-Hant-TW"},
			want:   1,
			wantOK: true,
		}, {
			name:   "FallbackPrefersLongestTag",
			tags:   []string{"zh", "zh-Hant"},
			values: []string{"zh-Hant-TW"},
			want:   1,
			wantOK: true,
		}, {
			name:   "FallbackBeforeNextRange",
			tags:   []string{"en", "fr"},
			values: []string{"fr-CA, en;q=0.9"},
			want:   1,
			wantOK: true,
		}, {
			name:   "FallbackRemovesSingleton",
			tags:   []string{"en-a", "en"},
			values: []string{"en-a-bbb"},
			want:   1,
			wantOK: true,
		}, {
			name:   "FallbackPrivateUse",
			tags:   []string{"x"},
			values: []string{"x-private"},
			want:   0,
			wantOK: false,
		}, {
			name:   "FallbackToRejectedParent",
			tags:   []string{"fr"},
			values: []string{"fr-CA, fr;q=0"},
			want:   0,
			wantOK: false,
		}, {
			name:   "FallbackToRejectedParentNextRange",
			tags:   []string{"fr", "en"},
			values: []string{"fr-CA, fr;q=0, en;q=0.1"},
			want:   1,
			wantOK: true,
		}, {
			name:   "SpecificRangeOfRejectedParent",
			tags:   []string{"fr", "fr-CA"},
			values: []string{"fr;q=0, fr-CA"},
			want:   1,
			wantOK: true,
		}, {
			name:   "Wildcard",
			tags:   []string{"en", "fr"},
			values: []string{"*"},
			want:   0,
			wantOK: true,
		}, {
			name:   "WildcardAfterExplicitRange",
			tags:   []string{"en", "fr"},
			values: []string{"*, fr;q=0.1"},
			want:   1,
			wantOK: true,
		}, {
			name:   "WildcardNoMatchingRange",
			tags:   []string{"en", "fr"},
			values: []string{"de, *;q=0.1"},
			want:   0,
			wantOK: true,
		}, {
			name:   "WildcardSkipsRejectedOffer",
			tags:   []string{"en", "fr"},
			values: []string{"*, en;q=0"},
			want:   1,
			wantOK: true,
		}, {
			name:   "WildcardSkipsChildOfRejectedRange",
			tags:   []string{"en-US", "fr"},
			values: []string{"*, en;q=0"},
			want:   1,
			wantOK: true,
		}, {
			name:   "WildcardAllOffersRejected",
			tags:   []string{"en"},
			values: []string{"*, en;q=0"},
			want:   0,
			wantOK: false,
		}, {
			name:   "WildcardWeightZero",
			tags:   []string{"en"},
			values: []string{"*;q=0"},
			want:   0,
			wantOK: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sut := negotiate.Languages(tc.tags...)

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
