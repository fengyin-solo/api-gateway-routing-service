package model

import (
	"strings"
	"time"
)

// 插件类型常量。
const (
	PluginAuth      = "auth"
	PluginRateLimit = "ratelimit"
	PluginLogging   = "logging"
	PluginTransform = "transform"
	PluginHeader    = "header"
)

// Plugin 表示一个网关插件。
type Plugin struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Config    string    `json:"config"`
	Enabled   bool      `json:"enabled"`
	Priority  int       `json:"priority"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ValidPluginTypes 合法插件类型集合。
var ValidPluginTypes = map[string]bool{
	PluginAuth: true, PluginRateLimit: true, PluginLogging: true,
	PluginTransform: true, PluginHeader: true,
}

// Validate 规范化并校验插件字段。
func (p *Plugin) Validate() error {
	p.Name = strings.TrimSpace(p.Name)
	p.Type = strings.TrimSpace(p.Type)
	p.Config = strings.TrimSpace(p.Config)
	if p.Name == "" {
		return NewValidationError("name", "插件名称不能为空")
	}
	if p.Type == "" {
		return NewValidationError("type", "插件类型不能为空")
	}
	if !ValidPluginTypes[p.Type] {
		return NewValidationError("type", "插件类型不合法")
	}
	if p.Priority < 0 {
		return NewValidationError("priority", "优先级不能为负数")
	}
	return nil
}

// PluginFilter 插件列表筛选条件。
type PluginFilter struct {
	Type    string
	Enabled *bool
}

// Match 判断插件是否命中筛选条件。
func (f PluginFilter) Match(p *Plugin) bool {
	if f.Type != "" && p.Type != f.Type {
		return false
	}
	if f.Enabled != nil && p.Enabled != *f.Enabled {
		return false
	}
	return true
}
