package store

import (
	"testing"
	"time"

	"apigw/internal/model"
)

func newTestRoute(id, path string) *model.Route {
	now := time.Now()
	return &model.Route{ID: id, Path: path, Method: model.MethodGet, UpstreamID: "u1", Enabled: true, CreatedAt: now, UpdatedAt: now}
}

func newTestUpstream(id, name string) *model.Upstream {
	now := time.Now()
	return &model.Upstream{ID: id, Name: name, Target: "http://10.0.0.1:8080", Weight: 10, TimeoutMs: 3000, Status: model.UpstreamHealthy, CreatedAt: now, UpdatedAt: now}
}

func newTestRateLimit(id, name string) *model.RateLimitRule {
	now := time.Now()
	return &model.RateLimitRule{ID: id, Name: name, Algorithm: model.AlgorithmTokenBucket, Limit: 10, WindowMs: 1000, Status: model.RateLimitEnabled, CreatedAt: now, UpdatedAt: now}
}

func newTestCredential(id, key string) *model.Credential {
	now := time.Now()
	return &model.Credential{ID: id, Name: "c" + id, APIKey: key, Status: model.CredentialActive, CreatedAt: now, UpdatedAt: now}
}

func newTestAccessLog(id string) *model.AccessLog {
	return &model.AccessLog{ID: id, Method: "GET", Path: "/a", StatusCode: 200, Decision: model.DecisionAllowed, CreatedAt: time.Now()}
}

func newTestPlugin(id, name string) *model.Plugin {
	now := time.Now()
	return &model.Plugin{ID: id, Name: name, Type: model.PluginAuth, Enabled: true, CreatedAt: now, UpdatedAt: now}
}

func newTestHealthCheck(id, upstreamID string) *model.HealthCheck {
	now := time.Now()
	return &model.HealthCheck{ID: id, UpstreamID: upstreamID, Path: "/health", IntervalMs: 1000, TimeoutMs: 500, Threshold: 3, Status: model.HealthCheckEnabled, LastResult: model.CheckResultUnknown, CreatedAt: now, UpdatedAt: now}
}

func newTestCircuitBreaker(id, upstreamID string) *model.CircuitBreaker {
	now := time.Now()
	return &model.CircuitBreaker{ID: id, Name: "cb" + id, UpstreamID: upstreamID, FailureThreshold: 3, SuccessThreshold: 2, OpenTimeoutMs: 1000, State: model.CircuitClosed, LastStateChange: now, CreatedAt: now, UpdatedAt: now}
}

func TestRouteCRUD(t *testing.T) {
	s := NewMemoryStore()
	if err := s.CreateRoute(newTestRoute("r1", "/api/users")); err != nil {
		t.Fatalf("CreateRoute: %v", err)
	}
	if _, err := s.GetRoute("missing"); err != ErrNotFound {
		t.Fatalf("缺失路由应返回 ErrNotFound, got %v", err)
	}
	r, _ := s.GetRoute("r1")
	r.Enabled = false
	if err := s.UpdateRoute(r); err != nil {
		t.Fatalf("UpdateRoute: %v", err)
	}
	if len(s.ListRoutes()) != 1 {
		t.Fatalf("ListRoutes 应返回 1 条")
	}
	if err := s.DeleteRoute("r1"); err != nil {
		t.Fatalf("DeleteRoute: %v", err)
	}
	if err := s.DeleteRoute("r1"); err != ErrNotFound {
		t.Fatalf("重复删除应返回 ErrNotFound, got %v", err)
	}
}

func TestUpstreamCRUD(t *testing.T) {
	s := NewMemoryStore()
	if err := s.CreateUpstream(newTestUpstream("u1", "svc-a")); err != nil {
		t.Fatalf("CreateUpstream: %v", err)
	}
	if err := s.CreateUpstream(newTestUpstream("u2", "svc-a")); err != ErrConflict {
		t.Fatalf("重名应返回 ErrConflict, got %v", err)
	}
	if _, err := s.GetUpstreamByName("svc-a"); err != nil {
		t.Fatalf("GetUpstreamByName: %v", err)
	}
	if _, err := s.GetUpstream("missing"); err != ErrNotFound {
		t.Fatalf("缺失上游应返回 ErrNotFound, got %v", err)
	}
	u, _ := s.GetUpstream("u1")
	u.Status = model.UpstreamDisabled
	if err := s.UpdateUpstream(u); err != nil {
		t.Fatalf("UpdateUpstream: %v", err)
	}
	if err := s.DeleteUpstream("u1"); err != nil {
		t.Fatalf("DeleteUpstream: %v", err)
	}
}

func TestRateLimitCRUD(t *testing.T) {
	s := NewMemoryStore()
	if err := s.CreateRateLimitRule(newTestRateLimit("rl1", "limit-1")); err != nil {
		t.Fatalf("CreateRateLimitRule: %v", err)
	}
	if err := s.CreateRateLimitRule(newTestRateLimit("rl2", "limit-1")); err != ErrConflict {
		t.Fatalf("重名应返回 ErrConflict, got %v", err)
	}
	if _, err := s.GetRateLimitRule("missing"); err != ErrNotFound {
		t.Fatalf("缺失限流应返回 ErrNotFound, got %v", err)
	}
	r, _ := s.GetRateLimitRule("rl1")
	r.Status = model.RateLimitDisabled
	if err := s.UpdateRateLimitRule(r); err != nil {
		t.Fatalf("UpdateRateLimitRule: %v", err)
	}
	if err := s.DeleteRateLimitRule("rl1"); err != nil {
		t.Fatalf("DeleteRateLimitRule: %v", err)
	}
}

func TestCredentialCRUD(t *testing.T) {
	s := NewMemoryStore()
	if err := s.CreateCredential(newTestCredential("c1", "key-1")); err != nil {
		t.Fatalf("CreateCredential: %v", err)
	}
	if err := s.CreateCredential(newTestCredential("c2", "key-1")); err != ErrConflict {
		t.Fatalf("重复 APIKey 应返回 ErrConflict, got %v", err)
	}
	if _, err := s.GetCredentialByAPIKey("key-1"); err != nil {
		t.Fatalf("GetCredentialByAPIKey: %v", err)
	}
	if _, err := s.GetCredential("missing"); err != ErrNotFound {
		t.Fatalf("缺失凭证应返回 ErrNotFound, got %v", err)
	}
	c, _ := s.GetCredential("c1")
	c.Status = model.CredentialRevoked
	if err := s.UpdateCredential(c); err != nil {
		t.Fatalf("UpdateCredential: %v", err)
	}
	if err := s.DeleteCredential("c1"); err != nil {
		t.Fatalf("DeleteCredential: %v", err)
	}
}

func TestAccessLogCRUD(t *testing.T) {
	s := NewMemoryStore()
	if err := s.CreateAccessLog(newTestAccessLog("l1")); err != nil {
		t.Fatalf("CreateAccessLog: %v", err)
	}
	if _, err := s.GetAccessLog("missing"); err != ErrNotFound {
		t.Fatalf("缺失日志应返回 ErrNotFound, got %v", err)
	}
	if len(s.ListAccessLogs()) != 1 {
		t.Fatalf("ListAccessLogs 应返回 1 条")
	}
	if err := s.DeleteAccessLog("l1"); err != nil {
		t.Fatalf("DeleteAccessLog: %v", err)
	}
}

func TestPluginCRUD(t *testing.T) {
	s := NewMemoryStore()
	if err := s.CreatePlugin(newTestPlugin("p1", "auth-plugin")); err != nil {
		t.Fatalf("CreatePlugin: %v", err)
	}
	if err := s.CreatePlugin(newTestPlugin("p2", "auth-plugin")); err != ErrConflict {
		t.Fatalf("重名应返回 ErrConflict, got %v", err)
	}
	if _, err := s.GetPlugin("missing"); err != ErrNotFound {
		t.Fatalf("缺失插件应返回 ErrNotFound, got %v", err)
	}
	p, _ := s.GetPlugin("p1")
	p.Enabled = false
	if err := s.UpdatePlugin(p); err != nil {
		t.Fatalf("UpdatePlugin: %v", err)
	}
	if err := s.DeletePlugin("p1"); err != nil {
		t.Fatalf("DeletePlugin: %v", err)
	}
}

func TestHealthCheckCRUD(t *testing.T) {
	s := NewMemoryStore()
	if err := s.CreateHealthCheck(newTestHealthCheck("h1", "u1")); err != nil {
		t.Fatalf("CreateHealthCheck: %v", err)
	}
	if err := s.CreateHealthCheck(newTestHealthCheck("h2", "u1")); err != ErrConflict {
		t.Fatalf("同一上游重复检查应返回 ErrConflict, got %v", err)
	}
	if _, err := s.GetHealthCheckByUpstream("u1"); err != nil {
		t.Fatalf("GetHealthCheckByUpstream: %v", err)
	}
	if _, err := s.GetHealthCheck("missing"); err != ErrNotFound {
		t.Fatalf("缺失检查应返回 ErrNotFound, got %v", err)
	}
	h, _ := s.GetHealthCheck("h1")
	h.LastResult = model.CheckResultUp
	if err := s.UpdateHealthCheck(h); err != nil {
		t.Fatalf("UpdateHealthCheck: %v", err)
	}
	if err := s.DeleteHealthCheck("h1"); err != nil {
		t.Fatalf("DeleteHealthCheck: %v", err)
	}
}

func TestCircuitBreakerCRUD(t *testing.T) {
	s := NewMemoryStore()
	if err := s.CreateCircuitBreaker(newTestCircuitBreaker("cb1", "u1")); err != nil {
		t.Fatalf("CreateCircuitBreaker: %v", err)
	}
	if err := s.CreateCircuitBreaker(newTestCircuitBreaker("cb2", "u1")); err != ErrConflict {
		t.Fatalf("同一上游重复熔断器应返回 ErrConflict, got %v", err)
	}
	if _, err := s.GetCircuitBreakerByUpstream("u1"); err != nil {
		t.Fatalf("GetCircuitBreakerByUpstream: %v", err)
	}
	if _, err := s.GetCircuitBreaker("missing"); err != ErrNotFound {
		t.Fatalf("缺失熔断器应返回 ErrNotFound, got %v", err)
	}
	cb, _ := s.GetCircuitBreaker("cb1")
	cb.State = model.CircuitOpen
	if err := s.UpdateCircuitBreaker(cb); err != nil {
		t.Fatalf("UpdateCircuitBreaker: %v", err)
	}
	if len(s.ListCircuitBreakers()) != 1 {
		t.Fatalf("ListCircuitBreakers 应返回 1 条")
	}
	if err := s.DeleteCircuitBreaker("cb1"); err != nil {
		t.Fatalf("DeleteCircuitBreaker: %v", err)
	}
}

func TestDeleteMissing(t *testing.T) {
	s := NewMemoryStore()
	if err := s.DeleteRoute("nope"); err != ErrNotFound {
		t.Fatalf("DeleteRoute 缺失应返回 ErrNotFound")
	}
	if err := s.DeleteUpstream("nope"); err != ErrNotFound {
		t.Fatalf("DeleteUpstream 缺失应返回 ErrNotFound")
	}
	if err := s.DeleteRateLimitRule("nope"); err != ErrNotFound {
		t.Fatalf("DeleteRateLimitRule 缺失应返回 ErrNotFound")
	}
	if err := s.DeleteCredential("nope"); err != ErrNotFound {
		t.Fatalf("DeleteCredential 缺失应返回 ErrNotFound")
	}
	if err := s.DeleteAccessLog("nope"); err != ErrNotFound {
		t.Fatalf("DeleteAccessLog 缺失应返回 ErrNotFound")
	}
	if err := s.DeletePlugin("nope"); err != ErrNotFound {
		t.Fatalf("DeletePlugin 缺失应返回 ErrNotFound")
	}
	if err := s.DeleteHealthCheck("nope"); err != ErrNotFound {
		t.Fatalf("DeleteHealthCheck 缺失应返回 ErrNotFound")
	}
	if err := s.DeleteCircuitBreaker("nope"); err != ErrNotFound {
		t.Fatalf("DeleteCircuitBreaker 缺失应返回 ErrNotFound")
	}
}
