package model

import (
	"strings"
	"time"
)

// 健康检查状态常量。
const (
	HealthCheckEnabled  = "enabled"
	HealthCheckDisabled = "disabled"
)

// 健康检查结果常量。
const (
	CheckResultUp      = "up"
	CheckResultDown    = "down"
	CheckResultUnknown = "unknown"
)

// HealthCheck 表示一个上游健康检查任务。
type HealthCheck struct {
	ID                  string    `json:"id"`
	UpstreamID          string    `json:"upstream_id"`
	Path                string    `json:"path"`
	IntervalMs          int       `json:"interval_ms"`
	TimeoutMs           int       `json:"timeout_ms"`
	Threshold           int       `json:"threshold"`
	Status              string    `json:"status"`
	LastResult          string    `json:"last_result"`
	ConsecutiveFailures int       `json:"consecutive_failures"`
	LastCheckAt         time.Time `json:"last_check_at,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// Validate 规范化并校验健康检查字段。
func (h *HealthCheck) Validate() error {
	h.UpstreamID = strings.TrimSpace(h.UpstreamID)
	h.Path = strings.TrimSpace(h.Path)
	if h.UpstreamID == "" {
		return NewValidationError("upstream_id", "上游服务 ID 不能为空")
	}
	if h.Path == "" {
		h.Path = "/health"
	}
	if !strings.HasPrefix(h.Path, "/") {
		return NewValidationError("path", "检查路径必须以 / 开头")
	}
	if h.IntervalMs <= 0 {
		return NewValidationError("interval_ms", "检查间隔必须大于 0")
	}
	if h.TimeoutMs <= 0 {
		return NewValidationError("timeout_ms", "检查超时必须大于 0")
	}
	if h.Threshold <= 0 {
		return NewValidationError("threshold", "失败阈值必须大于 0")
	}
	if h.ConsecutiveFailures < 0 {
		return NewValidationError("consecutive_failures", "连续失败次数不能为负数")
	}
	if h.Status == "" {
		h.Status = HealthCheckEnabled
	}
	if h.Status != HealthCheckEnabled && h.Status != HealthCheckDisabled {
		return NewValidationError("status", "健康检查状态不合法")
	}
	if h.LastResult == "" {
		h.LastResult = CheckResultUnknown
	}
	return nil
}

// HealthCheckFilter 健康检查列表筛选条件。
type HealthCheckFilter struct {
	UpstreamID string
	Status     string
	LastResult string
}

// Match 判断健康检查是否命中筛选条件。
func (f HealthCheckFilter) Match(h *HealthCheck) bool {
	if f.UpstreamID != "" && h.UpstreamID != f.UpstreamID {
		return false
	}
	if f.Status != "" && h.Status != f.Status {
		return false
	}
	if f.LastResult != "" && h.LastResult != f.LastResult {
		return false
	}
	return true
}
