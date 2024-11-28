package middleware

import (
	"gateway-core/IServices"
	"net/http"
)

func NewRateLimiterMiddleware(RateLimiter IServices.IRateLimiter) *RateLimiterMiddleware {
	return &RateLimiterMiddleware{
		rateLimiter: RateLimiter,
	}
}

type RateLimiterMiddleware struct {
	rateLimiter IServices.IRateLimiter
}

// authMiddleware ensures the request has a valid Authorization header
//
// Returns: weather to call next or not.
func (instance *RateLimiterMiddleware) MiddlewareHandler(next http.HandlerFunc) http.HandlerFunc {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var allowed = instance.rateLimiter.RateLimitMiddleware(r.RemoteAddr)
		if !allowed {
			http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
		} else {
			next.ServeHTTP(w, r)
		}
	})
}
