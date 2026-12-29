module github.com/bitwizeshift/go-http-middleware/contrib/redis

go 1.27.0

require (
	github.com/alicebob/miniredis/v2 v2.41.0
	github.com/bitwizeshift/go-http-middleware v0.0.0
	github.com/google/go-cmp v0.7.0
	github.com/redis/go-redis/v9 v9.24.1
)

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/yuin/gopher-lua v1.1.1 // indirect
	go.uber.org/atomic v1.12.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
)

replace github.com/bitwizeshift/go-http-middleware => ../..
