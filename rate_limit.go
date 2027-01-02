package gomix

import (
	"fmt"
	"log"
	"math"
	"net/http"
	"strconv"
	"time"
)

// The headers a rate limit answers with, as the IETF's RateLimit header
// fields draft writes them.
const (
	HeaderRateLimit       HeaderName = "Ratelimit"
	HeaderRateLimitPolicy HeaderName = "Ratelimit-Policy"
)

// rateLimitSettings are what RateLimit is told.
type rateLimitSettings struct {
	key    RateLimitKey
	store  RateLimitStore
	policy string
	now    func() time.Time
}

// RateLimitOption changes how RateLimit counts.
type RateLimitOption func(settings *rateLimitSettings)

// RateLimit lets each client make requests at rate, and answers the rest
// with a TooManyRequests problem and Retry-After, the seconds until it may
// ask again. Every answer says where the client stands in the RateLimit
// and RateLimit-Policy headers. Clients are told apart by ClientAddress
// unless RateLimitKeyedBy says otherwise, and each RateLimit keeps its own
// buckets in memory unless RateLimitStoredIn names a store.
//
//	PageAt("/sign-in", PageComponent(signInPage), PageMiddleware(RateLimit(PerMinute(5))))
//	RestAPI(UseMiddleware(RateLimit(PerSecond(5).Burst(20))), ...)
func RateLimit(rate Rate, options ...RateLimitOption) Middleware {
	settings := rateLimitSettings{key: ClientAddress(), policy: "default", now: time.Now}
	for _, option := range options {
		option(&settings)
	}
	if settings.store == nil {
		settings.store = NewMemoryRateLimitStore()
	}
	policy := fmt.Sprintf("%q;q=%d;w=%d", settings.policy, rate.burst, int(math.Ceil(rate.period.Seconds())))
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			now := settings.now()
			allowance, err := settings.store.Take(request.Context(), settings.key(request), rate, now)
			if err != nil {
				// A store that fails lets requests through: a limit
				// that cannot count is no reason to refuse everyone.
				log.Printf("gomix: rate limit: %v", err)
				next.ServeHTTP(writer, request)
				return
			}
			header := writer.Header()
			header.Set(string(HeaderRateLimitPolicy), policy)
			header.Set(string(HeaderRateLimit), fmt.Sprintf("%q;r=%d;t=%d", settings.policy, allowance.Remaining, secondsUntil(now, allowance.Full)))
			if !allowance.Allowed {
				retry := max(1, secondsUntil(now, allowance.NextToken))
				header.Set(string(HeaderRetryAfter), strconv.Itoa(retry))
				TooManyRequests(fmt.Sprintf("Too many requests: try again in %d seconds.", retry)).ServeHTTP(writer, request)
				return
			}
			next.ServeHTTP(writer, request)
		})
	}
}

// secondsUntil is the whole seconds from now until moment, rounded up.
func secondsUntil(now time.Time, moment time.Time) int {
	return max(0, int(math.Ceil(moment.Sub(now).Seconds())))
}

// RateLimitKeyedBy tells clients apart by key, such as SignedInUserKey,
// in place of ClientAddress.
func RateLimitKeyedBy(key RateLimitKey) RateLimitOption {
	return func(settings *rateLimitSettings) { settings.key = key }
}

// RateLimitStoredIn keeps the buckets in store, such as one shared by
// many servers, or by several limits that count together.
func RateLimitStoredIn(store RateLimitStore) RateLimitOption {
	return func(settings *rateLimitSettings) { settings.store = store }
}

// RateLimitPolicy names the limit in the RateLimit headers, for a client
// that meets several: "default" unless named.
func RateLimitPolicy(name string) RateLimitOption {
	return func(settings *rateLimitSettings) { settings.policy = name }
}

// OperationRateLimit lets each client call the operation at rate, as
// RateLimit does a group's, and lists StatusTooManyRequests among the
// problems its document says it may answer.
//
//	Post(SignInRoute, signIn, OperationRateLimit(PerMinute(5)))
func OperationRateLimit(rate Rate, options ...RateLimitOption) OperationOption {
	limit := RateLimit(rate, options...)
	return func(operation *operation) {
		operation.handler = limit(operation.handler)
		operation.problems = append(operation.problems, StatusTooManyRequests)
	}
}
