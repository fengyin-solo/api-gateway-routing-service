package service

import (
	"time"

	"apigw/internal/model"
	"apigw/pkg/idgen"
)

// ProxyRequest 网关转发请求。
type ProxyRequest struct {
	Method   string `json:"method"`
	Path     string `json:"path"`
	APIKey   string `json:"api_key,omitempty"`
	ClientIP string `json:"client_ip,omitempty"`
}

// ProxyResult 网关决策结果。
type ProxyResult struct {
	Allowed        bool   `json:"allowed"`
	StatusCode     int    `json:"status_code"`
	Reason         string `json:"reason,omitempty"`
	RouteID        string `json:"route_id,omitempty"`
	UpstreamID     string `json:"upstream_id,omitempty"`
	UpstreamTarget string `json:"upstream_target,omitempty"`
	CredentialID   string `json:"credential_id,omitempty"`
	DurationMs     int64  `json:"duration_ms"`
	RateLimited    bool   `json:"rate_limited"`
}

// Proxy 执行网关转发决策链路：路由匹配 → 鉴权 → 限流 → 上游解析。
func (s *Service) Proxy(req ProxyRequest) (*ProxyResult, error) {
	start := time.Now()

	route := s.matchRoute(req.Method, req.Path)
	if route == nil {
		s.logAccess(nil, "", req, 404, model.DecisionDenied, "未匹配到路由", start)
		return &ProxyResult{Allowed: false, StatusCode: 404, Reason: "未匹配到路由", DurationMs: time.Since(start).Milliseconds()}, nil
	}

	credentialID := ""
	if route.AuthRequired {
		cred, err := s.Authenticate(req.APIKey)
		if err != nil {
			s.logAccess(route, "", req, 401, model.DecisionDenied, err.Error(), start)
			return &ProxyResult{Allowed: false, StatusCode: 401, Reason: err.Error(), RouteID: route.ID, DurationMs: time.Since(start).Milliseconds()}, nil
		}
		credentialID = cred.ID
	}

	if route.RateLimitID != "" {
		rule, err := s.store.GetRateLimitRule(route.RateLimitID)
		if err == nil && rule.Status == model.RateLimitEnabled {
			key := route.RateLimitID + "/" + credentialID
			if !s.rl.Allow(key, rule) {
				s.logAccess(route, credentialID, req, 429, model.DecisionDenied, "触发限流", start)
				return &ProxyResult{Allowed: false, StatusCode: 429, Reason: "触发限流", RouteID: route.ID, CredentialID: credentialID, RateLimited: true, DurationMs: time.Since(start).Milliseconds()}, nil
			}
		}
	}

	up, err := s.store.GetUpstream(route.UpstreamID)
	if err != nil {
		s.logAccess(route, credentialID, req, 502, model.DecisionDenied, "上游服务不存在", start)
		return &ProxyResult{Allowed: false, StatusCode: 502, Reason: "上游服务不存在", RouteID: route.ID, CredentialID: credentialID, DurationMs: time.Since(start).Milliseconds()}, nil
	}
	if up.Status == model.UpstreamDisabled {
		s.logAccess(route, credentialID, req, 503, model.DecisionDenied, "上游服务已禁用", start)
		return &ProxyResult{Allowed: false, StatusCode: 503, Reason: "上游服务已禁用", RouteID: route.ID, UpstreamID: up.ID, CredentialID: credentialID, DurationMs: time.Since(start).Milliseconds()}, nil
	}

	// 熔断检查：上游熔断器打开时拒绝转发
	cb, err := s.CheckCircuit(up.ID)
	if err != nil {
		return nil, err
	}
	if cb != nil && !cb.AllowRequest() {
		s.logAccess(route, credentialID, req, 503, model.DecisionDenied, "上游熔断中", start)
		return &ProxyResult{Allowed: false, StatusCode: 503, Reason: "上游熔断中", RouteID: route.ID, UpstreamID: up.ID, CredentialID: credentialID, DurationMs: time.Since(start).Milliseconds()}, nil
	}

	s.logAccess(route, credentialID, req, 200, model.DecisionAllowed, "", start)
	return &ProxyResult{
		Allowed:        true,
		StatusCode:     200,
		RouteID:        route.ID,
		UpstreamID:     up.ID,
		UpstreamTarget: up.Target,
		CredentialID:   credentialID,
		DurationMs:     time.Since(start).Milliseconds(),
	}, nil
}

// matchRoute 在所有启用的路由中按优先级匹配最优路由。
func (s *Service) matchRoute(method, path string) *model.Route {
	var best *model.Route
	for _, r := range s.store.ListRoutes() {
		if !r.Enabled {
			continue
		}
		if !r.Match(method, path) {
			continue
		}
		if best == nil || r.Priority > best.Priority {
			best = r
		}
	}
	return best
}

// PreviewRoute 路由预览：返回匹配到的路由而不产生访问日志。
func (s *Service) PreviewRoute(method, path string) *model.Route {
	return s.matchRoute(method, path)
}

// logAccess 记录访问日志，失败仅记日志不阻断主流程。
func (s *Service) logAccess(route *model.Route, credentialID string, req ProxyRequest, statusCode int, decision, reason string, start time.Time) {
	l := &model.AccessLog{
		ID:         idgen.Hex(),
		Method:     req.Method,
		Path:       req.Path,
		StatusCode: statusCode,
		DurationMs: time.Since(start).Milliseconds(),
		ClientIP:   req.ClientIP,
		Decision:   decision,
		Reason:     reason,
		CreatedAt:  time.Now(),
	}
	if route != nil {
		l.RouteID = route.ID
	}
	if credentialID != "" {
		l.CredentialID = credentialID
	}
	if err := s.store.CreateAccessLog(l); err != nil {
		s.log.Errorf("记录访问日志失败: %v", err)
	}
}
