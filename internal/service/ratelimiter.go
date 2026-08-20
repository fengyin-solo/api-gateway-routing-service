package service

import (
	"sync"
	"time"

	"apigw/internal/model"
)

// bucket 令牌桶状态。
type bucket struct {
	tokens   float64
	lastSeen time.Time
}

// rateLimiter 内存限流器，支持令牌桶与滑动窗口两种算法。
type rateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*bucket
	windows map[string][]time.Time
}

func newRateLimiter() *rateLimiter {
	return &rateLimiter{
		buckets: make(map[string]*bucket),
		windows: make(map[string][]time.Time),
	}
}

// Allow 判断 key 是否允许放行。
func (rl *rateLimiter) Allow(key string, rule *model.RateLimitRule) bool {
	if rule == nil || rule.Status != model.RateLimitEnabled {
		return true
	}
	switch rule.Algorithm {
	case model.AlgorithmSlidingWindow:
		return rl.allowSlidingWindow(key, rule)
	default:
		return rl.allowTokenBucket(key, rule)
	}
}

// allowTokenBucket 令牌桶算法：按窗口时长折算补桶速率。
func (rl *rateLimiter) allowTokenBucket(key string, rule *model.RateLimitRule) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	burst := rule.Burst
	if burst <= 0 {
		burst = rule.Limit
	}
	b, ok := rl.buckets[key]
	if !ok {
		b = &bucket{tokens: float64(burst), lastSeen: now}
		rl.buckets[key] = b
	} else {
		rate := float64(rule.Limit) / float64(rule.WindowMs)
		elapsed := now.Sub(b.lastSeen).Milliseconds()
		b.tokens += float64(elapsed) * rate
		if b.tokens > float64(burst) {
			b.tokens = float64(burst)
		}
		b.lastSeen = now
	}
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// allowSlidingWindow 滑动窗口算法：统计窗口内请求次数。
func (rl *rateLimiter) allowSlidingWindow(key string, rule *model.RateLimitRule) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	windowStart := now.Add(-time.Duration(rule.WindowMs) * time.Millisecond)
	ts := rl.windows[key]
	kept := make([]time.Time, 0, len(ts))
	for _, t := range ts {
		if t.After(windowStart) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= rule.Limit {
		rl.windows[key] = kept
		return false
	}
	kept = append(kept, now)
	rl.windows[key] = kept
	return true
}
