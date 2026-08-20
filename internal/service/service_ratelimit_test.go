package service

import (
	"sync"
	"testing"

	"apigw/internal/model"
)

func TestRateLimiterConcurrentTokenBucket(t *testing.T) {
	rl := newRateLimiter()
	rule := &model.RateLimitRule{Algorithm: model.AlgorithmTokenBucket, Limit: 100, Burst: 100, WindowMs: 60000, Status: model.RateLimitEnabled}

	var wg sync.WaitGroup
	var mu sync.Mutex
	allowed := 0
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if rl.Allow("shared-key", rule) {
				mu.Lock()
				allowed++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	// 突发容量 100，并发 100 个请求最多放行 100 个
	if allowed > 100 {
		t.Fatalf("放行数不应超过突发容量: %d", allowed)
	}
	if allowed == 0 {
		t.Fatalf("应有放行")
	}
}

func TestRateLimiterConcurrentSlidingWindow(t *testing.T) {
	rl := newRateLimiter()
	rule := &model.RateLimitRule{Algorithm: model.AlgorithmSlidingWindow, Limit: 50, WindowMs: 60000, Status: model.RateLimitEnabled}

	var wg sync.WaitGroup
	var mu sync.Mutex
	allowed := 0
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if rl.Allow("sw-key", rule) {
				mu.Lock()
				allowed++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if allowed > 50 {
		t.Fatalf("滑动窗口放行数不应超过 limit: %d", allowed)
	}
	if allowed != 50 {
		t.Fatalf("应精确放行 50, got %d", allowed)
	}
}

func TestRateLimiterKeysAreIsolated(t *testing.T) {
	rl := newRateLimiter()
	rule := &model.RateLimitRule{Algorithm: model.AlgorithmTokenBucket, Limit: 1, Burst: 1, WindowMs: 60000, Status: model.RateLimitEnabled}
	if !rl.Allow("key-a", rule) {
		t.Fatalf("key-a 首次应放行")
	}
	if rl.Allow("key-a", rule) {
		t.Fatalf("key-a 第二次应拒绝")
	}
	if !rl.Allow("key-b", rule) {
		t.Fatalf("key-b 应独立放行")
	}
}
