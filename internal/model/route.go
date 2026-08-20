package model

import (
	"strings"
	"time"
)

// HTTP 方法常量。
const (
	MethodGet    = "GET"
	MethodPost   = "POST"
	MethodPut    = "PUT"
	MethodDelete = "DELETE"
	MethodAny    = "ANY"
)

// Route 表示一条网关路由规则。
type Route struct {
	ID           string    `json:"id"`
	Path         string    `json:"path"`
	Method       string    `json:"method"`
	UpstreamID   string    `json:"upstream_id"`
	RateLimitID  string    `json:"rate_limit_id,omitempty"`
	AuthRequired bool      `json:"auth_required"`
	Enabled      bool      `json:"enabled"`
	Priority     int       `json:"priority"`
	Description  string    `json:"description,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// ValidMethods 合法 HTTP 方法集合。
var ValidMethods = map[string]bool{
	MethodGet: true, MethodPost: true, MethodPut: true, MethodDelete: true, MethodAny: true,
}

// Validate 规范化并校验路由字段。
func (r *Route) Validate() error {
	r.Path = strings.TrimSpace(r.Path)
	r.Method = strings.TrimSpace(r.Method)
	r.UpstreamID = strings.TrimSpace(r.UpstreamID)
	r.RateLimitID = strings.TrimSpace(r.RateLimitID)
	r.Description = strings.TrimSpace(r.Description)
	if r.Path == "" {
		return NewValidationError("path", "路由路径不能为空")
	}
	if !strings.HasPrefix(r.Path, "/") {
		return NewValidationError("path", "路由路径必须以 / 开头")
	}
	if r.Method == "" {
		r.Method = MethodAny
	}
	if !ValidMethods[r.Method] {
		return NewValidationError("method", "HTTP 方法不合法")
	}
	if r.UpstreamID == "" {
		return NewValidationError("upstream_id", "上游服务 ID 不能为空")
	}
	if r.Priority < 0 {
		return NewValidationError("priority", "优先级不能为负数")
	}
	return nil
}

// Match 判断路由是否匹配请求方法与路径（支持精确匹配与通配符 *）。
func (r *Route) Match(method, path string) bool {
	if r.Method != MethodAny && r.Method != method {
		return false
	}
	if r.Path == path {
		return true
	}
	if strings.HasSuffix(r.Path, "*") {
		prefix := strings.TrimSuffix(r.Path, "*")
		return strings.HasPrefix(path, prefix)
	}
	return false
}

// RouteFilter 路由列表筛选条件。
type RouteFilter struct {
	Method     string
	UpstreamID string
	Enabled    *bool
	Keyword    string
}

// Match 判断路由是否命中筛选条件。
func (f RouteFilter) Match(r *Route) bool {
	if f.Method != "" && r.Method != f.Method {
		return false
	}
	if f.UpstreamID != "" && r.UpstreamID != f.UpstreamID {
		return false
	}
	if f.Enabled != nil && r.Enabled != *f.Enabled {
		return false
	}
	if k := strings.ToLower(strings.TrimSpace(f.Keyword)); k != "" {
		if !strings.Contains(strings.ToLower(r.Path), k) &&
			!strings.Contains(strings.ToLower(r.Description), k) {
			return false
		}
	}
	return true
}
