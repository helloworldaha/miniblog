// Copyright 2024 孔令飞 <colin404@foxmail.com>. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file. The original repo for
// this file is https://github.com/onexstack/miniblog. The professional
// version of this repository is https://github.com/onexstack/onex.

package gin

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"

	"github.com/onexstack/miniblog/internal/pkg/errno"
	"github.com/onexstack/onexstack/pkg/core"
)

// visitor 包含限流器和最后访问时间
type visitor struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// RateLimiter 是一个基于内存的请求限流器
type RateLimiter struct {
	visitors    map[string]*visitor
	mu          sync.RWMutex
	rate        rate.Limit
	burst       int
	cleanupTime time.Duration
}

// NewRateLimiter 创建一个新的限流器
// rate: 每秒允许的请求数
// burst: 令牌桶的最大容量（突发请求数）
func NewRateLimiter(r rate.Limit, b int) *RateLimiter {
	rl := &RateLimiter{
		visitors:    make(map[string]*visitor),
		rate:        r,
		burst:       b,
		cleanupTime: time.Minute,
	}

	// 启动清理 goroutine
	go rl.cleanupVisitors()

	return rl
}

// getVisitor 获取或创建访问者的限流器
func (rl *RateLimiter) getVisitor(ip string) *rate.Limiter {
	rl.mu.RLock()
	v, exists := rl.visitors[ip]
	rl.mu.RUnlock()

	if !exists {
		rl.mu.Lock()
		defer rl.mu.Unlock()
		// 双重检查
		v, exists = rl.visitors[ip]
		if !exists {
			limiter := rate.NewLimiter(rl.rate, rl.burst)
			rl.visitors[ip] = &visitor{limiter, time.Now()}
			return limiter
		}
	}

	// 更新最后访问时间
	rl.mu.Lock()
	v.lastSeen = time.Now()
	rl.mu.Unlock()

	return v.limiter
}

// cleanupVisitors 定期清理长时间未访问的记录
func (rl *RateLimiter) cleanupVisitors() {
	ticker := time.NewTicker(rl.cleanupTime)
	defer ticker.Stop()

	for range ticker.C {
		rl.mu.Lock()
		for ip, v := range rl.visitors {
			if time.Since(v.lastSeen) > 3*time.Minute {
				delete(rl.visitors, ip)
			}
		}
		rl.mu.Unlock()
	}
}

// Limit 返回一个 Gin 限流中间件
func (rl *RateLimiter) Limit() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		limiter := rl.getVisitor(ip)

		if !limiter.Allow() {
			core.WriteResponse(c, errno.ErrRateLimitExceeded, nil)
			c.AbortWithStatus(http.StatusTooManyRequests)
			return
		}

		c.Next()
	}
}

// defaultRateLimiter 默认限流器：每秒 10 个请求，突发 20 个
var defaultRateLimiter = NewRateLimiter(10, 20)

// RateLimitMiddleware 默认限流中间件
func RateLimitMiddleware() gin.HandlerFunc {
	return defaultRateLimiter.Limit()
}
