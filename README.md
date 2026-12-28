# `go-http-middleware`

The Go HTTP Middleware library is a collection of adapter middleware objects
that compose to create robust `http.Client` and `http.Handler`s.

## Quick Links

* [🚂 Teaser](#teaser) \
  A quick example of how this library can be practically used.

* [🚀 Getting Started](#getting-started) \
  How to get started using this library.

* [🧩 Available Middleware](#available-middleware) \
  A highlight of available middleware options.

* [⚖️ License](#license) \
  Information about this project's license.

## Teaser

```go
func main() {
	// Shared middleware applies to every route, in order.
	router := httpserver.NewRouter(
		requestid.Generate("X-Request-ID", requestid.UUIDV7Generator()),
		logging.LogResponse(logging.DefaultResponseLogger),
		recovery.Recover(recovery.DefaultPanicReporter),
	)

	// Route middleware applies after the shared middleware.
	router.HandleFunc("GET /hello/{name}", hello,
		limit.Timeout(5*time.Second, "Request timed out"),
		encoding.EncodeResponse(encoding.Gzip(gzip.BestSpeed)),
	)

	server := &http.Server{
		Addr:              ":8080",
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, %s!\n", r.PathValue("name"))
}
```

This produces a middleware-chain so that requests follow a path of:

```mermaid
flowchart TD
	request([Request]) --> id

	subgraph shared["Router"]
			id[requestid.Generate] --> log[logging.LogResponse]
			log --> recover[recovery.Recover]
	end

	subgraph route["GET /hello/{name}"]
			timeout[limit.Timeout] --> encode[encoding.EncodeResponse]
	end

	recover --> timeout
	encode --> handler([hello])
```

## Getting Started

This project can be installed by using `go get`:

```bash
go get github.com/bitwizeshift/go-http-middleware
```

## Available Middleware

### `httpserver`

The `httpserver` package provides composable [`Middleware`] definitions that
build [`http.Handler`]s. Middleware definitions are separated into subpackages
by individual responsibilities, which are summarized here:

* [`httpserver/auth`]: Reusable middleware for authorizaton and authentication.

* [`httpserver/cache`]: Definitions and infrastructure for **route-caching**.
  Expensive but idempotent endpoints can store data in TTL-caches for faster
	recall. Infrastructure is provided to support [REDIS] or other KV-stored
	backed caches.

* [`httpserver/cors`]: Middleware for validating [CORS] for backend API servers.

* [`httpserver/encoding`]: Definitions and infrastructure for encoding
  outbound-responses and decoding inbound-requests. This makes it possible to
	easily add support for things like GZIP or zip encoding.

* [`httpserver/fingerprint`]: Middleware for fingerprinting incoming requests,
  which can be used in further downstream middleware for things like telemetry
	or rate-limiting.

* [`httpserver/header`]: Middleware for adding, removing, merging, or altering
  HTTP in routes. This makes it easy to override or change specific headers,
	such as embedding browser-side TTL information.

* [`httpserver/limit`]: Definitions and infrastructure for supporting limiting
  of resources. This enables client-rate-limiting, concurrent-request limiting,
	and server-timeout limits. Rate-limiting is dynamic and supports counter-based
	mechanisms (window/sliding-window), or token-based mechanisms (token-bucket)
	which can be implemented with [REDIS].

* [`httpserver/recovery`]: Middleware to capture unexpected `panic`s in the
  `http.Handler` chain. Panics get translated back into 500 error.

* [`httpserver/requestid`]: Middleware to either generate or correlate incoming
  server request IDs like `X-Request-ID`.

* [`httpserver/subnet`]: Infrastructure and middleware for resolving requests
  and blocking/guarding access to subnets.

* [`httpserver/telemetry`]: A collection of packages for supporting telemetry
  collection. This includes request/response logging, metrics collection, and
	tracing.

[`httpserver/auth`]: https://pkg.go.dev/github.com/bitwizeshift/go-http-middleware/httpserver/auth
[`httpserver/cache`]: https://pkg.go.dev/github.com/bitwizeshift/go-http-middleware/httpserver/cache
[`httpserver/cors`]: https://pkg.go.dev/github.com/bitwizeshift/go-http-middleware/httpserver/cors
[`httpserver/encoding`]: https://pkg.go.dev/github.com/bitwizeshift/go-http-middleware/httpserver/encoding
[`httpserver/fingerprint`]: https://pkg.go.dev/github.com/bitwizeshift/go-http-middleware/httpserver/fingerprint
[`httpserver/header`]: https://pkg.go.dev/github.com/bitwizeshift/go-http-middleware/httpserver/header
[`httpserver/limit`]: https://pkg.go.dev/github.com/bitwizeshift/go-http-middleware/httpserver/limit
[`httpserver/recovery`]: https://pkg.go.dev/github.com/bitwizeshift/go-http-middleware/httpserver/recovery
[`httpserver/requestid`]: https://pkg.go.dev/github.com/bitwizeshift/go-http-middleware/httpserver/requestid
[`httpserver/subnet`]: https://pkg.go.dev/github.com/bitwizeshift/go-http-middleware/httpserver/subnet
[`httpserver/telemetry`]: https://pkg.go.dev/github.com/bitwizeshift/go-http-middleware/httpserver/telemetry

[`Middleware`]: https://pkg.go.dev/github.com/bitwizeshift/go-http-middleware/httpserver#Middleware
[`http.Handler`]: https://pkg.go.dev/net/http#Handler
[CORS]: https://en.wikipedia.org/wiki/Cross-origin_resource_sharing "Cross-Origin Resource Sharing"
[REDIS]: https://redis.io/ "Remote Dictionary Server"

### `httpclient`

The `httpclient` package provides composable `Middleware` definitions that
build [`http.RoundTripper`]s and [`http.Client`]s. As with `httpserver`,
Middleware definitions are separated into subpackages by individual
responsibilities, which are summarized here:

[`http.RoundTripper`]: https://pkg.go.dev/net/http#RoundTripper
[`http.Client`]: https://pkg.go.dev/net/http#Client

* [`httpclient/retry`]: Middleware for implementing retriable-requests with
  configurable policies for backoff, timeouts, and replays.

[`httpclient/retry`]: https://pkg.go.dev/github.com/bitwizeshift/go-http-middleware/httpclient/retry

## License

This project is licensed under either of

- [Apache License, Version 2.0](./LICENSE-APACHE)
- [MIT License](./LICENSE-MIT)

at your option.

Unless you explicitly state otherwise, any contribution intentionally submitted
for inclusion in this project by you, as defined in the Apache-2.0 license,
shall be dual-licensed as above, without any additional terms or conditions.
