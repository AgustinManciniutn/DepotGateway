package IServices

import ()

type IRateLimiter interface {
	RateLimitMiddleware(clientID string) bool
}
