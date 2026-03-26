package network

import (
	"time"
)

type RateLimiter struct {
	rate   int
	burst  int
	tokens int
	last   time.Time
}

func NewRateLimiter(rate, burst int) *RateLimiter {
	return &RateLimiter{
		rate:   rate,
		burst:  burst,
		tokens: burst,
		last:   time.Now(),
	}
}

func (r *RateLimiter) Allow() bool {
	now := time.Now()
	r.tokens += int(now.Sub(r.last).Seconds() * float64(r.rate))
	if r.tokens > r.burst {
		r.tokens = r.burst
	}
	r.last = now

	if r.tokens > 0 {
		r.tokens--
		return true
	}
	return false
}
