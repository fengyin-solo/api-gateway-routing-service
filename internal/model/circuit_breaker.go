package model

import (
	"strings"
	"time"
)

// 熔断器状态常量。
const (
	CircuitClosed   = "closed"
	CircuitOpen     = "open"
	CircuitHalfOpen = "half_open"
)

// CircuitBreaker 表示一个上游服务的熔断器。
type CircuitBreaker struct {
	ID               string    `json:"id"`
	Name             string    `json:"name"`
	UpstreamID       string    `json:"upstream_id"`
	FailureThreshold int       `json:"failure_threshold"`
	SuccessThreshold int       `json:"success_threshold"`
	OpenTimeoutMs    int       `json:"open_timeout_ms"`
	State            string    `json:"state"`
	FailureCount     int       `json:"failure_count"`
	SuccessCount     int       `json:"success_count"`
	LastStateChange  time.Time `json:"last_state_change,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// Validate 规范化并校验熔断器字段。
func (c *CircuitBreaker) Validate() error {
	c.Name = strings.TrimSpace(c.Name)
	c.UpstreamID = strings.TrimSpace(c.UpstreamID)
	if c.Name == "" {
		return NewValidationError("name", "熔断器名称不能为空")
	}
	if c.UpstreamID == "" {
		return NewValidationError("upstream_id", "上游服务 ID 不能为空")
	}
	if c.FailureThreshold <= 0 {
		return NewValidationError("failure_threshold", "失败阈值必须大于 0")
	}
	if c.SuccessThreshold <= 0 {
		return NewValidationError("success_threshold", "成功阈值必须大于 0")
	}
	if c.OpenTimeoutMs <= 0 {
		return NewValidationError("open_timeout_ms", "熔断打开时长必须大于 0")
	}
	if c.FailureCount < 0 || c.SuccessCount < 0 {
		return NewValidationError("count", "计数不能为负数")
	}
	if c.State == "" {
		c.State = CircuitClosed
	}
	switch c.State {
	case CircuitClosed, CircuitOpen, CircuitHalfOpen:
	default:
		return NewValidationError("state", "熔断器状态不合法")
	}
	return nil
}

// AllowRequest 判断熔断器当前是否允许放行请求。
func (c *CircuitBreaker) AllowRequest() bool {
	return c.State != CircuitOpen
}

// RecordFailure 记录一次失败，闭合态达到阈值则打开熔断。
func (c *CircuitBreaker) RecordFailure(now time.Time) {
	c.FailureCount++
	if c.State == CircuitClosed && c.FailureCount >= c.FailureThreshold {
		c.State = CircuitOpen
		c.SuccessCount = 0
		c.LastStateChange = now
	}
}

// RecordSuccess 记录一次成功，半开态达到成功阈值则闭合熔断。
func (c *CircuitBreaker) RecordSuccess(now time.Time) {
	c.SuccessCount++
	c.FailureCount = 0
	if c.State == CircuitHalfOpen && c.SuccessCount >= c.SuccessThreshold {
		c.State = CircuitClosed
		c.LastStateChange = now
	}
}

// TryHalfOpen 打开态超过冷却时间后尝试进入半开态。
func (c *CircuitBreaker) TryHalfOpen(now time.Time) bool {
	if c.State == CircuitOpen && now.Sub(c.LastStateChange) >= time.Duration(c.OpenTimeoutMs)*time.Millisecond {
		c.State = CircuitHalfOpen
		c.SuccessCount = 0
		c.LastStateChange = now
		return true
	}
	return false
}

// CircuitBreakerFilter 熔断器列表筛选条件。
type CircuitBreakerFilter struct {
	UpstreamID string
	State      string
}

// Match 判断熔断器是否命中筛选条件。
func (f CircuitBreakerFilter) Match(c *CircuitBreaker) bool {
	if f.UpstreamID != "" && c.UpstreamID != f.UpstreamID {
		return false
	}
	if f.State != "" && c.State != f.State {
		return false
	}
	return true
}
