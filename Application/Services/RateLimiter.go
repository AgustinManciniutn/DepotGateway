package Services

import (
	"golang.org/x/time/rate"
	"sync"
)

// RateLimiter struct to manage limiters for each client (e.g., IP address)
type RateLimiter struct {
	limiters map[string]*rate.Limiter
	mu       sync.Mutex
	rate     rate.Limit
	burst    int
}

type RateLimiterConfig struct {
	Rate  int
	Burst int
}

// NewRateLimiter initializes a new RateLimiter
func NewRateLimiter(config RateLimiterConfig) *RateLimiter {
	return &RateLimiter{
		limiters: make(map[string]*rate.Limiter),
		rate:     rate.Limit(config.Rate),
		burst:    config.Burst,
	}
}

// GetLimiter retrieves or creates a rate limiter for a given client
func (rl *RateLimiter) GetLimiter(clientID string) *rate.Limiter {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	limiter, exists := rl.limiters[clientID]
	if !exists {
		limiter = rate.NewLimiter(rl.rate, rl.burst)
		rl.limiters[clientID] = limiter
	}

	return limiter
}

// RateLimitMiddleware wraps an HTTP handler with rate-limiting logic
func (rl *RateLimiter) RateLimitMiddleware(clientID string) bool {
	// Example client ID from request (e.g., IP or API key)

	limiter := rl.GetLimiter(clientID)
	return limiter.Allow()
}
