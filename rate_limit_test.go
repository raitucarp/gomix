package gomix

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// limited is a handler behind limit that answers OK.
func limited(limit Middleware) http.Handler {
	return limit(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.WriteHeader(http.StatusOK)
	}))
}

func askFrom(handler http.Handler, address string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.RemoteAddr = address
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

// clockAt makes a RateLimit read now from moment, which the test moves.
func clockAt(moment *time.Time) RateLimitOption {
	return func(settings *rateLimitSettings) { settings.now = func() time.Time { return *moment } }
}

func TestARateLimitTurnsAwayTheRequestsOverItsRate(t *testing.T) {
	now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	handler := limited(RateLimit(PerMinute(3), clockAt(&now)))
	for request := 1; request <= 3; request++ {
		if recorder := askFrom(handler, "10.0.0.1:1000"); recorder.Code != http.StatusOK {
			t.Fatalf("request %d got %d", request, recorder.Code)
		}
	}
	refused := askFrom(handler, "10.0.0.1:1000")
	if refused.Code != http.StatusTooManyRequests {
		t.Fatalf("the fourth request got %d", refused.Code)
	}
	if retry := refused.Header().Get("Retry-After"); retry != "20" {
		t.Errorf("Retry-After = %s, want 20", retry)
	}
	if refused.Header().Get("Content-Type") != string(MediaTypeProblemJSON) {
		t.Error("the refusal is not a problem")
	}
	if policy := refused.Header().Get("RateLimit-Policy"); policy != `"default";q=3;w=60` {
		t.Errorf("RateLimit-Policy = %s", policy)
	}
	if limit := refused.Header().Get("RateLimit"); limit != `"default";r=0;t=60` {
		t.Errorf("RateLimit = %s", limit)
	}
	if askFrom(handler, "10.0.0.2:1000").Code != http.StatusOK {
		t.Error("another client shares the first one's bucket")
	}
	now = now.Add(20 * time.Second)
	if recorder := askFrom(handler, "10.0.0.1:1000"); recorder.Code != http.StatusOK {
		t.Errorf("after refilling a token the client got %d", recorder.Code)
	}
}

func TestABurstBelowTheRateSpreadsRequestsOut(t *testing.T) {
	now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	handler := limited(RateLimit(PerMinute(60).Burst(2), clockAt(&now)))
	askFrom(handler, "10.0.0.1:1")
	askFrom(handler, "10.0.0.1:1")
	if askFrom(handler, "10.0.0.1:1").Code != http.StatusTooManyRequests {
		t.Error("a third request at once passed a burst of two")
	}
	now = now.Add(time.Second)
	if askFrom(handler, "10.0.0.1:1").Code != http.StatusOK {
		t.Error("a request a second later was refused")
	}
}

func TestARateLimitCountsExactlyUnderLoad(t *testing.T) {
	handler := limited(RateLimit(PerHour(50)))
	var allowed atomic.Int64
	var clients sync.WaitGroup
	for range 20 {
		clients.Go(func() {
			for range 10 {
				if askFrom(handler, "10.0.0.9:9").Code == http.StatusOK {
					allowed.Add(1)
				}
			}
		})
	}
	clients.Wait()
	if allowed.Load() != 50 {
		t.Errorf("%d of 200 requests passed a limit of 50", allowed.Load())
	}
}

func TestForwardedClientAddressTrustsOnlyItsProxies(t *testing.T) {
	key := ForwardedClientAddress(1)
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.RemoteAddr = "10.0.0.1:443"
	request.Header.Add("X-Forwarded-For", "6.6.6.6, 203.0.113.7")
	if got := key(request); got != "203.0.113.7" {
		t.Errorf("key = %s, want the address the proxy added", got)
	}
	request.Header.Del("X-Forwarded-For")
	if got := key(request); got != "10.0.0.1" {
		t.Errorf("without the header the key is %s", got)
	}
}

func TestSignedInUserKeyFollowsTheUser(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.RemoteAddr = "10.0.0.3:5"
	if got := SignedInUserKey()(request); got != "address:10.0.0.3" {
		t.Errorf("a visitor's key is %s", got)
	}
}

func TestOperationRateLimitListsItsProblem(t *testing.T) {
	declared := operation{handler: http.NotFoundHandler()}
	OperationRateLimit(PerSecond(1))(&declared)
	if !slices.Contains(declared.problems, StatusTooManyRequests) {
		t.Error("the operation does not list StatusTooManyRequests")
	}
}

func TestAFullBucketIsForgotten(t *testing.T) {
	store := NewMemoryRateLimitStore()
	now := time.Now()
	store.Take(context.Background(), "gone", PerSecond(1), now)
	store.sweep(PerSecond(1), now.Add(time.Minute))
	if store.Count() != 0 {
		t.Errorf("the store keeps %d buckets", store.Count())
	}
}

func TestARateNeedsARequest(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("PerMinute(0) did not panic")
		}
	}()
	PerMinute(0)
}
