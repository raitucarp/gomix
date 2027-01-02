package gomix

import (
	"context"
	"sync"
	"time"
)

// RateLimitStore keeps each client's bucket of tokens. A
// MemoryRateLimitStore keeps them in the server's memory; a site on many
// servers shares one store, such as over a cache, so a client's requests
// count wherever they land.
type RateLimitStore interface {
	// Take spends a token of the bucket key names, filled at rate, if it
	// has one, and says what is left.
	Take(ctx context.Context, key string, rate Rate, now time.Time) (Allowance, error)
}

// Allowance is what a bucket says of a request: whether it may go ahead,
// how many tokens are left, and when the bucket will have one again and
// be full again.
type Allowance struct {
	Allowed   bool
	Remaining int
	// NextToken is when the bucket has a token again, for Retry-After.
	NextToken time.Time
	// Full is when the bucket is full again.
	Full time.Time
}

// MemoryRateLimitStore keeps buckets in the server's memory, and forgets
// those left full for a while. It is safe for concurrent use.
type MemoryRateLimitStore struct {
	mutex   sync.Mutex
	buckets map[string]*tokenBucket
	takes   int
}

// tokenBucket is one client's tokens as of the last time it was read.
type tokenBucket struct {
	tokens float64
	at     time.Time
}

// sweepBucketsEvery is how many takes pass between sweeps of full buckets.
const sweepBucketsEvery = 1024

// NewMemoryRateLimitStore is a store with no buckets.
func NewMemoryRateLimitStore() *MemoryRateLimitStore {
	return &MemoryRateLimitStore{buckets: map[string]*tokenBucket{}}
}

// Take spends a token of key's bucket, if it has one.
func (store *MemoryRateLimitStore) Take(ctx context.Context, key string, rate Rate, now time.Time) (Allowance, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	store.takes++
	if store.takes >= sweepBucketsEvery {
		store.takes = 0
		store.sweep(rate, now)
	}
	bucket, found := store.buckets[key]
	if !found {
		bucket = &tokenBucket{tokens: float64(rate.burst), at: now}
		store.buckets[key] = bucket
	}
	bucket.refill(rate, now)
	allowance := Allowance{}
	if bucket.tokens >= 1 {
		bucket.tokens--
		allowance.Allowed = true
	}
	allowance.Remaining = int(bucket.tokens)
	interval := rate.interval()
	allowance.NextToken = now
	if bucket.tokens < 1 {
		allowance.NextToken = now.Add(time.Duration((1 - bucket.tokens) * float64(interval)))
	}
	allowance.Full = now.Add(time.Duration((float64(rate.burst) - bucket.tokens) * float64(interval)))
	return allowance, nil
}

// refill adds the tokens earned since the bucket was last read, up to
// the burst.
func (bucket *tokenBucket) refill(rate Rate, now time.Time) {
	if elapsed := now.Sub(bucket.at); elapsed > 0 {
		bucket.tokens = min(float64(rate.burst), bucket.tokens+float64(elapsed)/float64(rate.interval()))
		bucket.at = now
	}
}

// Count is how many buckets the store keeps.
func (store *MemoryRateLimitStore) Count() int {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	return len(store.buckets)
}

// sweep forgets the buckets that have refilled: a client coming back
// gets a full one anyway.
func (store *MemoryRateLimitStore) sweep(rate Rate, now time.Time) {
	for key, bucket := range store.buckets {
		bucket.refill(rate, now)
		if bucket.tokens >= float64(rate.burst) {
			delete(store.buckets, key)
		}
	}
}
