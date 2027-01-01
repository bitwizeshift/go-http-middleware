module github.com/bitwizeshift/go-http-middleware/contrib/oauth2

go 1.27.0

require (
	github.com/bitwizeshift/go-http-middleware v0.0.0
	golang.org/x/oauth2 v0.38.0
)

require github.com/google/go-cmp v0.7.0 // indirect

replace github.com/bitwizeshift/go-http-middleware => ../..
