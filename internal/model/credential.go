package model

import (
	"strings"
	"time"
)

// 鉴权凭证状态常量。
const (
	CredentialActive  = "active"
	CredentialRevoked = "revoked"
)

// credentialTransitions 定义凭证状态机流转。
var credentialTransitions = map[string]map[string]bool{
	CredentialActive:  {CredentialRevoked: true},
	CredentialRevoked: {CredentialActive: true},
}

// CanTransitionCredential 判断凭证能否从 from 流转到 to。
func CanTransitionCredential(from, to string) bool {
	if m, ok := credentialTransitions[from]; ok {
		return m[to]
	}
	return false
}

// Credential 表示一个 API 鉴权凭证。
type Credential struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	APIKey    string    `json:"api_key"`
	Roles     string    `json:"roles"`
	Status    string    `json:"status"`
	ExpiresAt time.Time `json:"expires_at,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Validate 规范化并校验凭证字段。
func (c *Credential) Validate() error {
	c.Name = strings.TrimSpace(c.Name)
	c.APIKey = strings.TrimSpace(c.APIKey)
	c.Roles = strings.TrimSpace(c.Roles)
	if c.Name == "" {
		return NewValidationError("name", "凭证名称不能为空")
	}
	if c.APIKey == "" {
		return NewValidationError("api_key", "API Key 不能为空")
	}
	if c.Status == "" {
		c.Status = CredentialActive
	}
	if c.Status != CredentialActive && c.Status != CredentialRevoked {
		return NewValidationError("status", "凭证状态不合法")
	}
	return nil
}

// IsExpired 判断凭证是否已过期。
func (c *Credential) IsExpired(now time.Time) bool {
	return !c.ExpiresAt.IsZero() && now.After(c.ExpiresAt)
}

// CredentialFilter 凭证列表筛选条件。
type CredentialFilter struct {
	Status  string
	Keyword string
}

// Match 判断凭证是否命中筛选条件。
func (f CredentialFilter) Match(c *Credential) bool {
	if f.Status != "" && c.Status != f.Status {
		return false
	}
	if k := strings.ToLower(strings.TrimSpace(f.Keyword)); k != "" {
		if !strings.Contains(strings.ToLower(c.Name), k) &&
			!strings.Contains(strings.ToLower(c.APIKey), k) {
			return false
		}
	}
	return true
}
