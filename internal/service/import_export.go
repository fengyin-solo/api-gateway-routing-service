package service

import (
	"time"

	"apigw/internal/model"
)

// GatewaySnapshot 网关配置快照，用于导入导出。
type GatewaySnapshot struct {
	Upstreams       []*model.Upstream       `json:"upstreams"`
	Routes          []*model.Route          `json:"routes"`
	RateLimitRules  []*model.RateLimitRule  `json:"rate_limit_rules"`
	Credentials     []*model.Credential     `json:"credentials"`
	Plugins         []*model.Plugin         `json:"plugins"`
	HealthChecks    []*model.HealthCheck    `json:"health_checks"`
	CircuitBreakers []*model.CircuitBreaker `json:"circuit_breakers"`
}

// ExportSnapshot 导出当前全部网关配置。
func (s *Service) ExportSnapshot() (*GatewaySnapshot, error) {
	return &GatewaySnapshot{
		Upstreams:       s.store.ListUpstreams(),
		Routes:          s.store.ListRoutes(),
		RateLimitRules:  s.store.ListRateLimitRules(),
		Credentials:     s.store.ListCredentials(),
		Plugins:         s.store.ListPlugins(),
		HealthChecks:    s.store.ListHealthChecks(),
		CircuitBreakers: s.store.ListCircuitBreakers(),
	}, nil
}

// ImportResult 导入结果统计。
type ImportResult struct {
	Upstreams       int `json:"upstreams"`
	Routes          int `json:"routes"`
	RateLimitRules  int `json:"rate_limit_rules"`
	Credentials     int `json:"credentials"`
	Plugins         int `json:"plugins"`
	HealthChecks    int `json:"health_checks"`
	CircuitBreakers int `json:"circuit_breakers"`
	Failed          int `json:"failed"`
}

// ImportSnapshot 按依赖顺序导入配置快照（上游 → 限流 → 凭证 → 插件 → 健康检查 → 路由）。
func (s *Service) ImportSnapshot(snap *GatewaySnapshot) (*ImportResult, error) {
	res := &ImportResult{}
	now := time.Now()

	for _, u := range snap.Upstreams {
		if u == nil {
			continue
		}
		if err := u.Validate(); err != nil {
			res.Failed++
			continue
		}
		u.CreatedAt = now
		u.UpdatedAt = now
		if err := s.store.CreateUpstream(u); err != nil {
			res.Failed++
			continue
		}
		res.Upstreams++
	}

	for _, r := range snap.RateLimitRules {
		if r == nil {
			continue
		}
		if err := r.Validate(); err != nil {
			res.Failed++
			continue
		}
		r.CreatedAt = now
		r.UpdatedAt = now
		if err := s.store.CreateRateLimitRule(r); err != nil {
			res.Failed++
			continue
		}
		res.RateLimitRules++
	}

	for _, c := range snap.Credentials {
		if c == nil {
			continue
		}
		if err := c.Validate(); err != nil {
			res.Failed++
			continue
		}
		c.CreatedAt = now
		c.UpdatedAt = now
		if err := s.store.CreateCredential(c); err != nil {
			res.Failed++
			continue
		}
		res.Credentials++
	}

	for _, p := range snap.Plugins {
		if p == nil {
			continue
		}
		if err := p.Validate(); err != nil {
			res.Failed++
			continue
		}
		p.CreatedAt = now
		p.UpdatedAt = now
		if err := s.store.CreatePlugin(p); err != nil {
			res.Failed++
			continue
		}
		res.Plugins++
	}

	for _, h := range snap.HealthChecks {
		if h == nil {
			continue
		}
		if err := h.Validate(); err != nil {
			res.Failed++
			continue
		}
		h.CreatedAt = now
		h.UpdatedAt = now
		if err := s.store.CreateHealthCheck(h); err != nil {
			res.Failed++
			continue
		}
		res.HealthChecks++
	}

	for _, cb := range snap.CircuitBreakers {
		if cb == nil {
			continue
		}
		if err := cb.Validate(); err != nil {
			res.Failed++
			continue
		}
		cb.CreatedAt = now
		cb.UpdatedAt = now
		cb.LastStateChange = now
		if err := s.store.CreateCircuitBreaker(cb); err != nil {
			res.Failed++
			continue
		}
		res.CircuitBreakers++
	}

	for _, r := range snap.Routes {
		if r == nil {
			continue
		}
		if err := r.Validate(); err != nil {
			res.Failed++
			continue
		}
		if _, err := s.store.GetUpstream(r.UpstreamID); err != nil {
			res.Failed++
			continue
		}
		if r.RateLimitID != "" {
			if _, err := s.store.GetRateLimitRule(r.RateLimitID); err != nil {
				res.Failed++
				continue
			}
		}
		r.CreatedAt = now
		r.UpdatedAt = now
		if err := s.store.CreateRoute(r); err != nil {
			res.Failed++
			continue
		}
		res.Routes++
	}

	return res, nil
}
