package model

import (
	"strings"
	"time"
)

// 限流算法常量。
const (
	AlgorithmTokenBucket   = "token_bucket"
	AlgorithmSlidingWindow = "sliding_window"
)

// 限流规则状态常量。
const (
	RateLimitEnabled  = "enabled"
	RateLimitDisabled = "disabled"
)

// RateLimitRule 表示一条限流策略。
type RateLimitRule struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Algorithm string    `json:"algorithm"`
	Limit     int       `json:"limit"`
	Burst     int       `json:"burst"`
	WindowMs  int       `json:"window_ms"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Validate 规范化并校验限流策略字段。
func (r *RateLimitRule) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.Algorithm = strings.TrimSpace(r.Algorithm)
	if r.Name == "" {
		return NewValidationError("name", "策略名称不能为空")
	}
	if r.Algorithm == "" {
		r.Algorithm = AlgorithmTokenBucket
	}
	switch r.Algorithm {
	case AlgorithmTokenBucket, AlgorithmSlidingWindow:
	default:
		return NewValidationError("algorithm", "限流算法不合法")
	}
	if r.Limit <= 0 {
		return NewValidationError("limit", "限流阈值必须大于 0")
	}
	if r.Burst < 0 {
		return NewValidationError("burst", "突发容量不能为负数")
	}
	if r.WindowMs <= 0 {
		return NewValidationError("window_ms", "窗口时长必须大于 0")
	}
	if r.Status == "" {
		r.Status = RateLimitEnabled
	}
	if r.Status != RateLimitEnabled && r.Status != RateLimitDisabled {
		return NewValidationError("status", "限流策略状态不合法")
	}
	return nil
}

// RateLimitFilter 限流策略列表筛选条件。
type RateLimitFilter struct {
	Status    string
	Algorithm string
}

// Match 判断限流策略是否命中筛选条件。
func (f RateLimitFilter) Match(r *RateLimitRule) bool {
	if f.Status != "" && r.Status != f.Status {
		return false
	}
	if f.Algorithm != "" && r.Algorithm != f.Algorithm {
		return false
	}
	return true
}
