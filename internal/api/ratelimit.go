package api

import (
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// RateLimiter manages rate limits for different clients (by IP)
type RateLimiter struct {
	visitors map[string]*rate.Limiter
	mu       sync.Mutex
	rate     rate.Limit
	burst    int
}

func NewRateLimiter(r rate.Limit, burst int) *RateLimiter {
	limiter := &RateLimiter{
		visitors: make(map[string]*rate.Limiter),
		rate:     r,
		burst:    burst,
	}

	// Background cleanup of old visitors could be added here
	go limiter.cleanupLoop()

	return limiter
}

func (rl *RateLimiter) GetLimiter(ip string) *rate.Limiter {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	limiter, exists := rl.visitors[ip]
	if !exists {
		limiter = rate.NewLimiter(rl.rate, rl.burst)
		rl.visitors[ip] = limiter
	}

	return limiter
}

func (rl *RateLimiter) cleanupLoop() {
	ticker := time.NewTicker(10 * time.Minute)
	for range ticker.C {
		rl.mu.Lock()
		// Simple cleanup: reset map if too large or implement LRU
		// For now just resetting to prevent memory leak if many IPs connect
		if len(rl.visitors) > 1000 {
			rl.visitors = make(map[string]*rate.Limiter)
		}
		rl.mu.Unlock()
	}
}

func (s *Server) rateLimitMiddleware(next http.Handler) http.Handler {
	// Allow 10 requests per second with burst of 30
	limiter := NewRateLimiter(10, 30)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get IP address
		ip := r.RemoteAddr // Simple IP extraction, might need X-Forwarded-For if behind proxy

		lim := limiter.GetLimiter(ip)
		if !lim.Allow() {
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}
