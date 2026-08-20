// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"apigw/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	// Route
	CreateRoute(r *model.Route) error
	GetRoute(id string) (*model.Route, error)
	ListRoutes() []*model.Route
	UpdateRoute(r *model.Route) error
	DeleteRoute(id string) error
	// Upstream
	CreateUpstream(u *model.Upstream) error
	GetUpstream(id string) (*model.Upstream, error)
	GetUpstreamByName(name string) (*model.Upstream, error)
	ListUpstreams() []*model.Upstream
	UpdateUpstream(u *model.Upstream) error
	DeleteUpstream(id string) error
	// RateLimitRule
	CreateRateLimitRule(r *model.RateLimitRule) error
	GetRateLimitRule(id string) (*model.RateLimitRule, error)
	ListRateLimitRules() []*model.RateLimitRule
	UpdateRateLimitRule(r *model.RateLimitRule) error
	DeleteRateLimitRule(id string) error
	// Credential
	CreateCredential(c *model.Credential) error
	GetCredential(id string) (*model.Credential, error)
	GetCredentialByAPIKey(apiKey string) (*model.Credential, error)
	ListCredentials() []*model.Credential
	UpdateCredential(c *model.Credential) error
	DeleteCredential(id string) error
	// AccessLog
	CreateAccessLog(l *model.AccessLog) error
	GetAccessLog(id string) (*model.AccessLog, error)
	ListAccessLogs() []*model.AccessLog
	DeleteAccessLog(id string) error
	// Plugin
	CreatePlugin(p *model.Plugin) error
	GetPlugin(id string) (*model.Plugin, error)
	ListPlugins() []*model.Plugin
	UpdatePlugin(p *model.Plugin) error
	DeletePlugin(id string) error
	// HealthCheck
	CreateHealthCheck(h *model.HealthCheck) error
	GetHealthCheck(id string) (*model.HealthCheck, error)
	GetHealthCheckByUpstream(upstreamID string) (*model.HealthCheck, error)
	ListHealthChecks() []*model.HealthCheck
	UpdateHealthCheck(h *model.HealthCheck) error
	DeleteHealthCheck(id string) error
	// CircuitBreaker
	CreateCircuitBreaker(c *model.CircuitBreaker) error
	GetCircuitBreaker(id string) (*model.CircuitBreaker, error)
	GetCircuitBreakerByUpstream(upstreamID string) (*model.CircuitBreaker, error)
	ListCircuitBreakers() []*model.CircuitBreaker
	UpdateCircuitBreaker(c *model.CircuitBreaker) error
	DeleteCircuitBreaker(id string) error
}
