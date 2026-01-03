package handler

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// RateLimiter 速率限制器
type RateLimiter struct {
	requests map[string]*tokenBucket
	mu       sync.RWMutex
	bucketSize int
	refillRate time.Duration
}

// tokenBucket 令牌桶
type tokenBucket struct {
	tokens     float64
	lastUpdate time.Time
}

// NewRateLimiter 创建新的速率限制器
func NewRateLimiter(bucketSize int, refillRate time.Duration) *RateLimiter {
	return &RateLimiter{
		requests:   make(map[string]*tokenBucket),
		bucketSize: bucketSize,
		refillRate: refillRate,
	}
}

// RateLimitConfig 速率限制配置
type RateLimitConfig struct {
	RequestsPerSecond float64
	BurstSize         int
}

// RateLimitMiddleware 速率限制中间件
// 使用令牌桶算法实现平滑的速率限制
func RateLimiting(config RateLimitConfig) gin.HandlerFunc {
	limiter := NewRateLimiter(config.BurstSize, time.Second / time.Duration(config.RequestsPerSecond))
	
	// 清理过期的桶 (每5分钟)
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			limiter.cleanup()
		}
	}()
	
	return func(c *gin.Context) {
		ip := c.ClientIP()
		
		if !limiter.allow(ip) {
			c.Header("Retry-After", "1")
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":   "Rate limit exceeded",
				"message": "Too many requests. Please try again later.",
				"retry_after": 1,
			})
			c.Abort()
			return
		}
		
		c.Next()
	}
}

// allow 检查是否允许请求
func (rl *RateLimiter) allow(identifier string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	
	bucket, exists := rl.requests[identifier]
	now := time.Now()
	
	if !exists {
		// 新请求，创建一个满的桶
		rl.requests[identifier] = &tokenBucket{
			tokens:     float64(rl.bucketSize),
			lastUpdate: now,
		}
		return true
	}
	
	// 计算需要补充的令牌数
	elapsed := now.Sub(bucket.lastUpdate)
	tokensToAdd := float64(elapsed) / float64(rl.refillRate) * float64(rl.bucketSize)
	bucket.tokens += tokensToAdd
	if bucket.tokens > float64(rl.bucketSize) {
		bucket.tokens = float64(rl.bucketSize)
	}
	bucket.lastUpdate = now
	
	// 消耗一个令牌
	if bucket.tokens >= 1 {
		bucket.tokens--
		return true
	}
	
	return false
}

// cleanup 清理过期的桶 (1小时未活动的客户端)
func (rl *RateLimiter) cleanup() {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	
	threshold := time.Now().Add(-1 * time.Hour)
	for ip, bucket := range rl.requests {
		if bucket.lastUpdate.Before(threshold) {
			delete(rl.requests, ip)
		}
	}
}

// StrictRateLimiter 更严格的速率限制 (用于敏感端点)
type StrictRateLimiter struct {
	attempts map[string][]time.Time
	mu       sync.RWMutex
	maxAttempts int
	windowSize  time.Duration
}

// NewStrictRateLimiter 创建严格速率限制器
func NewStrictRateLimiter(maxAttempts int, windowSize time.Duration) *StrictRateLimiter {
	return &StrictRateLimiter{
		attempts:    make(map[string][]time.Time),
		maxAttempts: maxAttempts,
		windowSize:  windowSize,
	}
}

// IsBlocked 检查是否被阻止
func (srl *StrictRateLimiter) IsBlocked(identifier string) bool {
	srl.mu.Lock()
	defer srl.mu.Unlock()
	
	now := time.Now()
	attempts := srl.attempts[identifier]
	
	// 清理旧的尝试记录
	var validAttempts []time.Time
	for _, t := range attempts {
		if now.Sub(t) < srl.windowSize {
			validAttempts = append(validAttempts, t)
		}
	}
	srl.attempts[identifier] = validAttempts
	
	// 检查是否超过限制
	if len(validAttempts) >= srl.maxAttempts {
		return true
	}
	
	return false
}

// RecordAttempt 记录一次尝试
func (srl *StrictRateLimiter) RecordAttempt(identifier string) {
	srl.mu.Lock()
	defer srl.mu.Unlock()
	
	now := time.Now()
	attempts := srl.attempts[identifier]
	
	// 清理旧的尝试记录
	var validAttempts []time.Time
	for _, t := range attempts {
		if now.Sub(t) < srl.windowSize {
			validAttempts = append(validAttempts, t)
		}
	}
	validAttempts = append(validAttempts, now)
	srl.attempts[identifier] = validAttempts
}

// Reset 重置计数器
func (srl *StrictRateLimiter) Reset(identifier string) {
	srl.mu.Lock()
	defer srl.mu.Unlock()
	delete(srl.attempts, identifier)
}

// StrictRateLimitMiddleware 严格速率限制中间件 (用于登录等敏感操作)
func StrictRateLimitMiddleware(maxAttempts int, windowSize time.Duration) gin.HandlerFunc {
	limiter := NewStrictRateLimiter(maxAttempts, windowSize)
	
	return func(c *gin.Context) {
		ip := c.ClientIP()
		
		if limiter.IsBlocked(ip) {
			retryAfter := int(windowSize.Seconds())
			c.Header("Retry-After", string(rune(retryAfter)))
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":        "Too many attempts",
				"message":      "Too many failed attempts. Please try again later.",
				"retry_after":  retryAfter,
			})
			c.Abort()
			return
		}
		
		c.Set("rate_limiter", limiter)
		c.Set("client_ip", ip)
		c.Next()
	}
}

// RecordFailedAttempt 记录失败尝试 (在认证失败时调用)
func RecordFailedAttempt(c *gin.Context) {
	if limiter, exists := c.Get("rate_limiter"); exists {
		if rl, ok := limiter.(*StrictRateLimiter); ok {
			if ip, exists := c.Get("client_ip"); exists {
				rl.RecordAttempt(ip.(string))
			}
		}
	}
}

// ResetRateLimit 重置速率限制 (在认证成功时调用)
func ResetRateLimit(c *gin.Context) {
	if limiter, exists := c.Get("rate_limiter"); exists {
		if rl, ok := limiter.(*StrictRateLimiter); ok {
			if ipVal, exists := c.Get("client_ip"); exists {
				rl.Reset(ipVal.(string))
			}
		}
	}
}

// 配置常量
const (
	// 一般API请求限制: 100 请求/秒, 突发 200
	DefaultRateLimit = 100
	DefaultBurstSize = 200
	
	// 登录限制: 5 次/分钟
	LoginRateLimit   = 5
	LoginWindowSize  = 1 * time.Minute
	
	// 注册限制: 3 次/分钟
	RegisterRateLimit = 3
	RegisterWindowSize = 1 * time.Minute
)
