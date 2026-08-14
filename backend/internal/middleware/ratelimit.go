package middleware

import (
	"context"
	"fmt"
	"github.com/gin-gonic/gin"
	"hilltalk/backend/internal/repository"
	"hilltalk/backend/internal/utils"
	"sync"
	"time"
)

type rateEntry struct {
	window time.Time
	count  int
}

func RateLimit(limit int, distributed repository.CacheStore) gin.HandlerFunc {
	if distributed != nil {
		return distributedRateLimit(limit, distributed)
	}
	var mu sync.Mutex
	entries := map[string]rateEntry{}
	return func(c *gin.Context) {
		now := time.Now()
		key := c.ClientIP()
		mu.Lock()
		entry := entries[key]
		if now.Sub(entry.window) >= time.Minute {
			entry = rateEntry{window: now}
		}
		entry.count++
		entries[key] = entry
		allowed := entry.count <= limit
		mu.Unlock()
		if !allowed {
			c.Header("Retry-After", "60")
			utils.Error(c, 429, "RATE_LIMITED", "请求过于频繁，请稍后再试", nil)
			return
		}
		c.Next()
	}
}

func distributedRateLimit(limit int, store repository.CacheStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), time.Second)
		defer cancel()
		allowed, retryAfter, err := store.Allow(ctx, fmt.Sprintf("hilltalk:ratelimit:%s", c.ClientIP()), limit, time.Minute)
		if err != nil {
			utils.Error(c, 503, "DEPENDENCY_UNAVAILABLE", "限流服务暂时不可用", nil)
			return
		}
		if !allowed {
			seconds := int(retryAfter.Seconds())
			if seconds < 1 {
				seconds = 1
			}
			c.Header("Retry-After", fmt.Sprint(seconds))
			utils.Error(c, 429, "RATE_LIMITED", "请求过于频繁，请稍后再试", nil)
			return
		}
		c.Next()
	}
}
