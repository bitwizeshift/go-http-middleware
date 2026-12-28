package logging_test

import (
	"net/http"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

// sameRequests returns a [cmp.Option] that treats two [http.Request] pointers
// as equal when they point to the same request.
func sameRequests() cmp.Option {
	return cmp.Comparer(func(lhs, rhs *http.Request) bool {
		return lhs == rhs
	})
}

// equateResponses returns a [cmp.Option] that compares two [http.Response]
// values on the fields that a [telemetry.ResponseLogger] receives: the
// status, the status code, the header, and the content length.
func equateResponses() cmp.Option {
	return cmp.Options{
		cmpopts.IgnoreFields(http.Response{},
			"Proto", "ProtoMajor", "ProtoMinor", "Body", "TransferEncoding",
			"Close", "Uncompressed", "Trailer", "Request", "TLS",
		),
		cmpopts.EquateEmpty(),
	}
}
