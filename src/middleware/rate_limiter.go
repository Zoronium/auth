package middleware

import (
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
)

// RateLimiter implements a simple in-memory rate limiter
type RateLimiter struct {
	requests map[string]*clientRequests
	mu       sync.RWMutex
	max      int
	window   time.Duration
}

type clientRequests struct {
	count       int
	windowStart time.Time
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(max int, window time.Duration) *RateLimiter {
	rl := &RateLimiter{
		requests: make(map[string]*clientRequests),
		max:      max,
		window:   window,
	}

	// Cleanup goroutine
	go rl.cleanup()

	return rl
}

// Middleware returns a Fiber middleware handler
func (rl *RateLimiter) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get client identifier (IP address)
		clientIP := c.IP()

		rl.mu.Lock()
		defer rl.mu.Unlock()

		now := time.Now()
		req, exists := rl.requests[clientIP]

		if !exists || now.Sub(req.windowStart) > rl.window {
			// New window
			rl.requests[clientIP] = &clientRequests{
				count:       1,
				windowStart: now,
			}
			return c.Next()
		}

		if req.count >= rl.max {
			// Rate limit exceeded
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error":       "rate limit exceeded",
				"retry_after": rl.window.Seconds(),
			})
		}

		// Increment count
		req.count++
		return c.Next()
	}
}

// cleanup removes expired entries periodically
func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(rl.window)
	defer ticker.Stop()

	for range ticker.C {
		rl.mu.Lock()
		now := time.Now()
		for key, req := range rl.requests {
			if now.Sub(req.windowStart) > rl.window*2 {
				delete(rl.requests, key)
			}
		}
		rl.mu.Unlock()
	}
}
