package cache_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/bitwizeshift/go-http-middleware/httpserver/cache"
	"github.com/bitwizeshift/go-http-middleware/httpserver/cache/cachetest"
	"github.com/bitwizeshift/go-http-middleware/httpserver/httpservertest"
	"github.com/bitwizeshift/go-http-middleware/httpserver/requestkey"
	"github.com/bitwizeshift/go-http-middleware/httpserver/requestkey/requestkeytest"
)

// textPlain is the Content-Type that the recorder sets on a live write.
const textPlain = "text/plain; charset=utf-8"

// errorRecorder is a [cache.ErrorPolicy] that keeps the last error of each
// method.
type errorRecorder struct {
	key error
	get error
	set error
}

func (er *errorRecorder) OnKeyError(_ *http.Request, err error) {
	er.key = err
}

func (er *errorRecorder) OnGetError(_ *http.Request, err error) {
	er.get = err
}

func (er *errorRecorder) OnSetError(_ *http.Request, err error) {
	er.set = err
}

var _ cache.ErrorPolicy = (*errorRecorder)(nil)

// header returns an [http.Header] that holds each name and value pair of
// fields, in canonical form.
func header(fields ...string) http.Header {
	h := make(http.Header, len(fields)/2)
	for i := 0; i+1 < len(fields); i += 2 {
		h.Set(fields[i], fields[i+1])
	}
	return h
}

// okHeader returns the headers of a live response, with fields added.
func okHeader(fields ...string) http.Header {
	h := header(fields...)
	h.Set("Content-Type", textPlain)
	return h
}

// stored returns a [cache.MemoryCache] that holds the page handler serves,
// under key.
func stored(t *testing.T, key string, handler http.Handler) *cache.MemoryCache {
	t.Helper()
	store := &cache.MemoryCache{}
	page := &cache.Page{
		Cache: store,
		TTL:   time.Minute,
		Keyer: requestkeytest.FixedKeyer(key),
	}
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	page.Chain(handler).ServeHTTP(httptest.NewRecorder(), r)
	return store
}

// corrupt returns a [cache.MemoryCache] that holds bytes under key that are
// not a stored page.
func corrupt(t *testing.T, key string) *cache.MemoryCache {
	t.Helper()
	store := &cache.MemoryCache{}
	set(t, store, key, []byte("not a page"), time.Minute)
	return store
}

func TestPage(t *testing.T) {
	t.Parallel()

	testErr := errors.New("test error")
	testCases := []struct {
		name       string
		cache      cache.Cache
		keyer      requestkey.Keyer
		method     string
		handler    http.Handler
		key        string
		wantStatus int
		wantHeader http.Header
		wantBody   string
		wantStored bool
		wantKeyErr error
		wantGetErr error
		wantSetErr error
	}{
		{
			name:       "Hit",
			cache:      stored(t, "GET /", httpservertest.HeaderHandler(header("X-Live", "1"), "page")),
			keyer:      nil,
			method:     http.MethodGet,
			handler:    httpservertest.StatusHandler(http.StatusInternalServerError),
			key:        "GET /",
			wantStatus: http.StatusOK,
			wantHeader: header("X-Live", "1"),
			wantBody:   "page",
			wantStored: true,
			wantKeyErr: nil,
			wantGetErr: nil,
			wantSetErr: nil,
		},
		{
			name:       "HeadHit",
			cache:      stored(t, "HEAD /", httpservertest.HeaderHandler(nil, "page")),
			keyer:      nil,
			method:     http.MethodHead,
			handler:    httpservertest.StatusHandler(http.StatusInternalServerError),
			key:        "HEAD /",
			wantStatus: http.StatusOK,
			wantHeader: header(),
			wantBody:   "page",
			wantStored: true,
			wantKeyErr: nil,
			wantGetErr: nil,
			wantSetErr: nil,
		},
		{
			name:       "KeyedByKeyer",
			cache:      stored(t, "k", httpservertest.HeaderHandler(nil, "page")),
			keyer:      requestkeytest.FixedKeyer("k"),
			method:     http.MethodGet,
			handler:    httpservertest.StatusHandler(http.StatusInternalServerError),
			key:        "k",
			wantStatus: http.StatusOK,
			wantHeader: header(),
			wantBody:   "page",
			wantStored: true,
			wantKeyErr: nil,
			wantGetErr: nil,
			wantSetErr: nil,
		},
		{
			name:       "Miss",
			cache:      &cache.MemoryCache{},
			keyer:      nil,
			method:     http.MethodGet,
			handler:    httpservertest.BodyHandler("live"),
			key:        "GET /",
			wantStatus: http.StatusOK,
			wantHeader: okHeader(),
			wantBody:   "live",
			wantStored: true,
			wantKeyErr: nil,
			wantGetErr: nil,
			wantSetErr: nil,
		},
		{
			name:       "NotStoredOnError",
			cache:      &cache.MemoryCache{},
			keyer:      nil,
			method:     http.MethodGet,
			handler:    httpservertest.StatusHandler(http.StatusNotFound),
			key:        "GET /",
			wantStatus: http.StatusNotFound,
			wantHeader: header(),
			wantBody:   "",
			wantStored: false,
			wantKeyErr: nil,
			wantGetErr: nil,
			wantSetErr: nil,
		},
		{
			name:       "PostForwarded",
			cache:      stored(t, "POST /", httpservertest.HeaderHandler(nil, "page")),
			keyer:      nil,
			method:     http.MethodPost,
			handler:    httpservertest.BodyHandler("live"),
			key:        "POST /",
			wantStatus: http.StatusOK,
			wantHeader: okHeader(),
			wantBody:   "live",
			wantStored: true,
			wantKeyErr: nil,
			wantGetErr: nil,
			wantSetErr: nil,
		},
		{
			name:       "KeyErr",
			cache:      &cache.MemoryCache{},
			keyer:      requestkeytest.ErrKeyer(testErr),
			method:     http.MethodGet,
			handler:    httpservertest.BodyHandler("live"),
			key:        "GET /",
			wantStatus: http.StatusOK,
			wantHeader: okHeader(),
			wantBody:   "live",
			wantStored: false,
			wantKeyErr: testErr,
			wantGetErr: nil,
			wantSetErr: nil,
		},
		{
			name:       "GetErr",
			cache:      cachetest.ErrCache(testErr),
			keyer:      nil,
			method:     http.MethodGet,
			handler:    httpservertest.BodyHandler("live"),
			key:        "GET /",
			wantStatus: http.StatusOK,
			wantHeader: okHeader(),
			wantBody:   "live",
			wantStored: false,
			wantKeyErr: nil,
			wantGetErr: testErr,
			wantSetErr: testErr,
		},
		{
			name:       "CorruptEntry",
			cache:      corrupt(t, "GET /"),
			keyer:      nil,
			method:     http.MethodGet,
			handler:    httpservertest.BodyHandler("live"),
			key:        "GET /",
			wantStatus: http.StatusOK,
			wantHeader: okHeader(),
			wantBody:   "live",
			wantStored: true,
			wantKeyErr: nil,
			wantGetErr: cmpopts.AnyError,
			wantSetErr: nil,
		},
		{
			name:       "SetErr",
			cache:      cachetest.SetErrCache(testErr),
			keyer:      nil,
			method:     http.MethodGet,
			handler:    httpservertest.BodyHandler("live"),
			key:        "GET /",
			wantStatus: http.StatusOK,
			wantHeader: okHeader(),
			wantBody:   "live",
			wantStored: false,
			wantKeyErr: nil,
			wantGetErr: nil,
			wantSetErr: testErr,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			policy := &errorRecorder{}
			sut := &cache.Page{
				Cache:       tc.cache,
				TTL:         time.Minute,
				Keyer:       tc.keyer,
				ErrorPolicy: policy,
			}
			handler := sut.Chain(tc.handler)
			r := httptest.NewRequest(tc.method, "/", nil)
			rec := httptest.NewRecorder()
			ctx := context.Background()

			// Act
			handler.ServeHTTP(rec, r)
			_, err := tc.cache.Get(ctx, tc.key)

			// Assert
			if got, want := rec.Code, tc.wantStatus; !cmp.Equal(got, want) {
				t.Errorf("Page.Chain(...) status = %d, want %d", got, want)
			}
			if got, want := rec.Header(), tc.wantHeader; !cmp.Equal(got, want) {
				t.Errorf("Page.Chain(...) header (-want +got):\n%s", cmp.Diff(want, got))
			}
			if got, want := rec.Body.String(), tc.wantBody; !cmp.Equal(got, want) {
				t.Errorf("Page.Chain(...) body = %q, want %q", got, want)
			}
			if got, want := err == nil, tc.wantStored; !cmp.Equal(got, want) {
				t.Errorf("Page.Chain(...) stored %q = %t, want %t", tc.key, got, want)
			}
			if got, want := policy.key, tc.wantKeyErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Errorf("Page.Chain(...) OnKeyError = %v, want %v", got, want)
			}
			if got, want := policy.get, tc.wantGetErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Errorf("Page.Chain(...) OnGetError = %v, want %v", got, want)
			}
			if got, want := policy.set, tc.wantSetErr; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
				t.Errorf("Page.Chain(...) OnSetError = %v, want %v", got, want)
			}
		})
	}
}

func TestPage_WithNilErrorPolicy_ForwardsRequest(t *testing.T) {
	t.Parallel()

	// Arrange
	testErr := errors.New("test error")
	sut := &cache.Page{
		Cache:       cachetest.ErrCache(testErr),
		TTL:         time.Minute,
		Keyer:       nil,
		ErrorPolicy: nil,
	}
	handler := sut.Chain(httpservertest.BodyHandler("live"))
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	// Act
	handler.ServeHTTP(rec, r)

	// Assert
	if got, want := rec.Code, http.StatusOK; !cmp.Equal(got, want) {
		t.Errorf("Page.Chain(...) status = %d, want %d", got, want)
	}
	if got, want := rec.Body.String(), "live"; !cmp.Equal(got, want) {
		t.Errorf("Page.Chain(...) body = %q, want %q", got, want)
	}
}

func TestPage_StoresPageForTTL(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		// Arrange
		store := &cache.MemoryCache{}
		sut := &cache.Page{
			Cache: store,
			TTL:   time.Minute,
		}
		handler := sut.Chain(httpservertest.BodyHandler("live"))
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		handler.ServeHTTP(httptest.NewRecorder(), r)
		time.Sleep(time.Minute)
		ctx := context.Background()

		// Act
		value, err := store.Get(ctx, "GET /")

		// Assert
		if got, want := err, cache.ErrCacheMiss; !cmp.Equal(got, want, cmpopts.EquateErrors()) {
			t.Fatalf("MemoryCache.Get(...) = %v, want %v", got, want)
		}
		if got, want := value, []byte(nil); !cmp.Equal(got, want) {
			t.Errorf("MemoryCache.Get(...) = %q, want %q", got, want)
		}
	})
}
