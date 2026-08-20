package model

import (
	"strings"
	"time"
)

// 上游服务状态常量。
const (
	UpstreamHealthy   = "healthy"
	UpstreamUnhealthy = "unhealthy"
	UpstreamDisabled  = "disabled"
)

// upstreamTransitions 定义上游状态机流转。
var upstreamTransitions = map[string]map[string]bool{
	UpstreamHealthy:   {UpstreamUnhealthy: true, UpstreamDisabled: true},
	UpstreamUnhealthy: {UpstreamHealthy: true, UpstreamDisabled: true},
	UpstreamDisabled:  {UpstreamHealthy: true},
}

// CanTransitionUpstream 判断上游能否从 from 流转到 to。
func CanTransitionUpstream(from, to string) bool {
	if m, ok := upstreamTransitions[from]; ok {
		return m[to]
	}
	return false
}

// Upstream 表示一个上游服务节点。
type Upstream struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Target    string    `json:"target"`
	Weight    int       `json:"weight"`
	Status    string    `json:"status"`
	TimeoutMs int       `json:"timeout_ms"`
	Retries   int       `json:"retries"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Validate 规范化并校验上游服务字段。
func (u *Upstream) Validate() error {
	u.Name = strings.TrimSpace(u.Name)
	u.Target = strings.TrimSpace(u.Target)
	if u.Name == "" {
		return NewValidationError("name", "上游服务名称不能为空")
	}
	if u.Target == "" {
		return NewValidationError("target", "上游地址不能为空")
	}
	if !strings.HasPrefix(u.Target, "http://") && !strings.HasPrefix(u.Target, "https://") {
		return NewValidationError("target", "上游地址必须以 http:// 或 https:// 开头")
	}
	if u.Weight <= 0 {
		return NewValidationError("weight", "权重必须大于 0")
	}
	if u.TimeoutMs <= 0 {
		return NewValidationError("timeout_ms", "超时时间必须大于 0")
	}
	if u.Retries < 0 {
		return NewValidationError("retries", "重试次数不能为负数")
	}
	if u.Status == "" {
		u.Status = UpstreamHealthy
	}
	switch u.Status {
	case UpstreamHealthy, UpstreamUnhealthy, UpstreamDisabled:
	default:
		return NewValidationError("status", "上游状态不合法")
	}
	return nil
}

// UpstreamFilter 上游服务列表筛选条件。
type UpstreamFilter struct {
	Status  string
	Keyword string
}

// Match 判断上游是否命中筛选条件。
func (f UpstreamFilter) Match(u *Upstream) bool {
	if f.Status != "" && u.Status != f.Status {
		return false
	}
	if k := strings.ToLower(strings.TrimSpace(f.Keyword)); k != "" {
		if !strings.Contains(strings.ToLower(u.Name), k) &&
			!strings.Contains(strings.ToLower(u.Target), k) {
			return false
		}
	}
	return true
}
