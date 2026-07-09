package middleware

import (
	"sync"

	"github.com/gofiber/fiber/v2"
)

var (
	ErrRateLimited = fiber.Map{
		"error": fiber.Map{
			"code":    "RATE_LIMITED",
			"message": "Too many concurrent downloads. Maximum 2 simultaneous downloads per IP.",
		},
	}
)

type DownloadLimiter struct {
	mu       sync.Mutex
	active   map[string]int
	maxPerIP int
}

func NewDownloadLimiter(maxPerIP int) *DownloadLimiter {
	return &DownloadLimiter{
		active:   make(map[string]int),
		maxPerIP: maxPerIP,
	}
}

func (dl *DownloadLimiter) Limit(next fiber.Handler) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ip := c.IP()

		dl.mu.Lock()
		count := dl.active[ip]
		if count >= dl.maxPerIP {
			dl.mu.Unlock()
			return c.Status(429).JSON(ErrRateLimited)
		}
		dl.active[ip] = count + 1
		dl.mu.Unlock()

		defer func() {
			dl.mu.Lock()
			dl.active[ip]--
			if dl.active[ip] <= 0 {
				delete(dl.active, ip)
			}
			dl.mu.Unlock()
		}()

		return next(c)
	}
}