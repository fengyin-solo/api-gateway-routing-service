package model

import (
	"strings"
	"time"
)

// 访问决策常量。
const (
	DecisionAllowed = "allowed"
	DecisionDenied  = "denied"
)

// AccessLog 表示一条网关访问日志。
type AccessLog struct {
	ID           string    `json:"id"`
	RouteID      string    `json:"route_id,omitempty"`
	CredentialID string    `json:"credential_id,omitempty"`
	Method       string    `json:"method"`
	Path         string    `json:"path"`
	StatusCode   int       `json:"status_code"`
	DurationMs   int64     `json:"duration_ms"`
	ClientIP     string    `json:"client_ip,omitempty"`
	Decision     string    `json:"decision"`
	Reason       string    `json:"reason,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

// Validate 规范化并校验访问日志字段。
func (l *AccessLog) Validate() error {
	l.Method = strings.TrimSpace(l.Method)
	l.Path = strings.TrimSpace(l.Path)
	l.Decision = strings.TrimSpace(l.Decision)
	l.Reason = strings.TrimSpace(l.Reason)
	if l.Path == "" {
		return NewValidationError("path", "访问路径不能为空")
	}
	if l.Decision == "" {
		l.Decision = DecisionAllowed
	}
	if l.Decision != DecisionAllowed && l.Decision != DecisionDenied {
		return NewValidationError("decision", "访问决策不合法")
	}
	if l.DurationMs < 0 {
		return NewValidationError("duration_ms", "耗时不能为负数")
	}
	return nil
}

// AccessLogFilter 访问日志筛选条件。
type AccessLogFilter struct {
	RouteID    string
	Method     string
	StatusCode int
	Decision   string
	Path       string
}

// Match 判断访问日志是否命中筛选条件。
func (f AccessLogFilter) Match(l *AccessLog) bool {
	if f.RouteID != "" && l.RouteID != f.RouteID {
		return false
	}
	if f.Method != "" && l.Method != f.Method {
		return false
	}
	if f.StatusCode != 0 && l.StatusCode != f.StatusCode {
		return false
	}
	if f.Decision != "" && l.Decision != f.Decision {
		return false
	}
	if k := strings.TrimSpace(f.Path); k != "" {
		if !strings.Contains(l.Path, k) {
			return false
		}
	}
	return true
}
