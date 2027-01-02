package gomix

import (
	"fmt"
	"time"
)

// Rate is how many requests a client may make in a period, such as
// PerMinute(60): a bucket of that many tokens, which refills evenly over
// the period, so a client may spend them at once and then one each
// second. Burst makes the bucket larger or smaller than the count.
type Rate struct {
	requests int
	period   time.Duration
	burst    int
}

// PerSecond lets a client make requests requests a second.
func PerSecond(requests int) Rate { return newRate(requests, time.Second) }

// PerMinute lets a client make requests requests a minute.
func PerMinute(requests int) Rate { return newRate(requests, time.Minute) }

// PerHour lets a client make requests requests an hour.
func PerHour(requests int) Rate { return newRate(requests, time.Hour) }

// PerDay lets a client make requests requests a day.
func PerDay(requests int) Rate { return newRate(requests, 24*time.Hour) }

// newRate is requests in period, with a bucket of requests tokens. It
// panics on a count below one, which is a mistake in the program.
func newRate(requests int, period time.Duration) Rate {
	if requests < 1 {
		panic(fmt.Sprintf("gomix: a rate needs one request or more, not %d", requests))
	}
	return Rate{requests: requests, period: period, burst: requests}
}

// Burst is how many requests a client may make at once, the size of its
// bucket; the rate still refills it evenly. A burst below the count
// spreads requests out, such as PerMinute(60).Burst(5).
func (rate Rate) Burst(requests int) Rate {
	if requests < 1 {
		panic(fmt.Sprintf("gomix: a burst needs one request or more, not %d", requests))
	}
	rate.burst = requests
	return rate
}

// Requests is how many requests the rate allows in its period.
func (rate Rate) Requests() int { return rate.requests }

// Period is the time the rate counts its requests over.
func (rate Rate) Period() time.Duration { return rate.period }

// BurstSize is how many requests a client may make at once.
func (rate Rate) BurstSize() int { return rate.burst }

// interval is the time the bucket takes to refill one token.
func (rate Rate) interval() time.Duration {
	return rate.period / time.Duration(rate.requests)
}
