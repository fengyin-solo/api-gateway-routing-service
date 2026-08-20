package service

import (
	"testing"
	"time"

	"apigw/internal/config"
	"apigw/internal/model"
	"apigw/internal/store"
	"apigw/pkg/logger"
)

func newTestService() *Service {
	cfg := &config.Config{MaxPageSize: 100, AdminToken: "test-token", DefaultTimeout: 3000}
	log := logger.NewLevel(logger.LevelError)
	return New(store.NewMemoryStore(), log, cfg)
}

func mustUpstream(t *testing.T, s *Service, name string) *model.Upstream {
	t.Helper()
	u, err := s.CreateUpstream(name, "http://10.0.0.1:8080", 10, 3000, 2)
	if err != nil {
		t.Fatalf("CreateUpstream: %v", err)
	}
	return u
}

func mustRoute(t *testing.T, s *Service, path, method, upstreamID string, authRequired bool) *model.Route {
	t.Helper()
	r, err := s.CreateRoute(path, method, upstreamID, "", authRequired, true, 0, "")
	if err != nil {
		t.Fatalf("CreateRoute: %v", err)
	}
	return r
}

func mustCredential(t *testing.T, s *Service, apiKey string) *model.Credential {
	t.Helper()
	c, err := s.CreateCredential("cred", apiKey, "admin", time.Time{})
	if err != nil {
		t.Fatalf("CreateCredential: %v", err)
	}
	return c
}

func mustRateLimit(t *testing.T, s *Service, name string, limit int) *model.RateLimitRule {
	t.Helper()
	r, err := s.CreateRateLimitRule(name, model.AlgorithmTokenBucket, limit, limit, 60000)
	if err != nil {
		t.Fatalf("CreateRateLimitRule: %v", err)
	}
	return r
}

func TestProxyNoRoute(t *testing.T) {
	s := newTestService()
	res, err := s.Proxy(ProxyRequest{Method: "GET", Path: "/unknown"})
	if err != nil {
		t.Fatalf("Proxy: %v", err)
	}
	if res.Allowed || res.StatusCode != 404 {
		t.Fatalf("未匹配路由应返回 404: %+v", res)
	}
}

func TestProxySuccess(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "svc-a")
	mustRoute(t, s, "/api/users", model.MethodGet, u.ID, false)

	res, err := s.Proxy(ProxyRequest{Method: "GET", Path: "/api/users", ClientIP: "1.2.3.4"})
	if err != nil {
		t.Fatalf("Proxy: %v", err)
	}
	if !res.Allowed || res.StatusCode != 200 || res.UpstreamID != u.ID {
		t.Fatalf("代理结果不正确: %+v", res)
	}
	logs, _, _ := s.ListAccessLogs(model.AccessLogFilter{}, 1, 10)
	if len(logs) != 1 || logs[0].Decision != model.DecisionAllowed {
		t.Fatalf("应记录 1 条允许日志, got %+v", logs)
	}
}

func TestProxyAuthRequired(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "svc-a")
	mustRoute(t, s, "/api/secure", model.MethodGet, u.ID, true)
	c := mustCredential(t, s, "secret-key")

	// 缺少 APIKey
	res, _ := s.Proxy(ProxyRequest{Method: "GET", Path: "/api/secure"})
	if res.StatusCode != 401 {
		t.Fatalf("缺少 APIKey 应返回 401: %+v", res)
	}
	// 无效 APIKey
	res, _ = s.Proxy(ProxyRequest{Method: "GET", Path: "/api/secure", APIKey: "bad"})
	if res.StatusCode != 401 {
		t.Fatalf("无效 APIKey 应返回 401: %+v", res)
	}
	// 有效 APIKey
	res, _ = s.Proxy(ProxyRequest{Method: "GET", Path: "/api/secure", APIKey: c.APIKey})
	if res.StatusCode != 200 {
		t.Fatalf("有效 APIKey 应放行: %+v", res)
	}
}

func TestProxyRevokedCredential(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "svc-a")
	mustRoute(t, s, "/api/secure", model.MethodGet, u.ID, true)
	c := mustCredential(t, s, "key-to-revoke")
	if _, err := s.RevokeCredential(c.ID); err != nil {
		t.Fatalf("RevokeCredential: %v", err)
	}
	res, _ := s.Proxy(ProxyRequest{Method: "GET", Path: "/api/secure", APIKey: c.APIKey})
	if res.StatusCode != 401 {
		t.Fatalf("已吊销凭证应返回 401: %+v", res)
	}
}

func TestProxyExpiredCredential(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "svc-a")
	mustRoute(t, s, "/api/secure", model.MethodGet, u.ID, true)
	c, err := s.CreateCredential("expired", "expired-key", "", time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatalf("CreateCredential: %v", err)
	}
	res, _ := s.Proxy(ProxyRequest{Method: "GET", Path: "/api/secure", APIKey: c.APIKey})
	if res.StatusCode != 401 {
		t.Fatalf("过期凭证应返回 401: %+v", res)
	}
}

func TestProxyRateLimit(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "svc-a")
	rl := mustRateLimit(t, s, "limit-1", 1)
	r, err := s.CreateRoute("/api/limited", model.MethodGet, u.ID, rl.ID, false, true, 0, "")
	if err != nil {
		t.Fatalf("CreateRoute: %v", err)
	}
	_ = r
	// 第一次放行
	res, _ := s.Proxy(ProxyRequest{Method: "GET", Path: "/api/limited"})
	if res.StatusCode != 200 {
		t.Fatalf("第一次应放行: %+v", res)
	}
	// 第二次限流
	res, _ = s.Proxy(ProxyRequest{Method: "GET", Path: "/api/limited"})
	if res.StatusCode != 429 || !res.RateLimited {
		t.Fatalf("第二次应限流: %+v", res)
	}
}

func TestProxyDisabledUpstream(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "svc-a")
	mustRoute(t, s, "/api/x", model.MethodGet, u.ID, false)
	if _, err := s.SetUpstreamStatus(u.ID, model.UpstreamDisabled); err != nil {
		t.Fatalf("SetUpstreamStatus: %v", err)
	}
	res, _ := s.Proxy(ProxyRequest{Method: "GET", Path: "/api/x"})
	if res.StatusCode != 503 {
		t.Fatalf("禁用上游应返回 503: %+v", res)
	}
}

func TestProxyRoutePriority(t *testing.T) {
	s := newTestService()
	u1 := mustUpstream(t, s, "svc-a")
	u2 := mustUpstream(t, s, "svc-b")
	// 通配低优先级
	if _, err := s.CreateRoute("/api/*", model.MethodAny, u1.ID, "", false, true, 0, ""); err != nil {
		t.Fatalf("CreateRoute: %v", err)
	}
	// 精确高优先级
	if _, err := s.CreateRoute("/api/special", model.MethodAny, u2.ID, "", false, true, 10, ""); err != nil {
		t.Fatalf("CreateRoute: %v", err)
	}
	res, _ := s.Proxy(ProxyRequest{Method: "GET", Path: "/api/special"})
	if res.UpstreamID != u2.ID {
		t.Fatalf("高优先级精确路由应命中 svc-b, got %s", res.UpstreamID)
	}
	res, _ = s.Proxy(ProxyRequest{Method: "GET", Path: "/api/other"})
	if res.UpstreamID != u1.ID {
		t.Fatalf("通配路由应命中 svc-a, got %s", res.UpstreamID)
	}
}

func TestAuthenticate(t *testing.T) {
	s := newTestService()
	c := mustCredential(t, s, "key-1")
	got, err := s.Authenticate("key-1")
	if err != nil || got.ID != c.ID {
		t.Fatalf("Authenticate: got=%v err=%v", got, err)
	}
	if _, err := s.Authenticate(""); err == nil {
		t.Fatalf("空 APIKey 应报错")
	}
	if _, err := s.Authenticate("missing"); err != store.ErrNotFound {
		t.Fatalf("缺失凭证应返回 ErrNotFound, got %v", err)
	}
}

func TestRateLimiterTokenBucket(t *testing.T) {
	rl := newRateLimiter()
	rule := &model.RateLimitRule{Algorithm: model.AlgorithmTokenBucket, Limit: 2, Burst: 2, WindowMs: 60000, Status: model.RateLimitEnabled}
	if !rl.Allow("k", rule) || !rl.Allow("k", rule) {
		t.Fatalf("前两次应放行")
	}
	if rl.Allow("k", rule) {
		t.Fatalf("第三次应拒绝")
	}
}

func TestRateLimiterSlidingWindow(t *testing.T) {
	rl := newRateLimiter()
	rule := &model.RateLimitRule{Algorithm: model.AlgorithmSlidingWindow, Limit: 3, WindowMs: 60000, Status: model.RateLimitEnabled}
	for i := 0; i < 3; i++ {
		if !rl.Allow("k", rule) {
			t.Fatalf("第 %d 次应放行", i+1)
		}
	}
	if rl.Allow("k", rule) {
		t.Fatalf("超过窗口应拒绝")
	}
}

func TestRateLimiterDisabled(t *testing.T) {
	rl := newRateLimiter()
	rule := &model.RateLimitRule{Algorithm: model.AlgorithmTokenBucket, Limit: 0, Status: model.RateLimitDisabled}
	if !rl.Allow("k", rule) {
		t.Fatalf("停用规则应放行")
	}
	if !rl.Allow("k", nil) {
		t.Fatalf("nil 规则应放行")
	}
}

func TestHealthCheckFlow(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "svc-a")
	h, err := s.CreateHealthCheck(u.ID, "/health", 1000, 500, 3)
	if err != nil {
		t.Fatalf("CreateHealthCheck: %v", err)
	}
	// 连续失败 2 次未达阈值
	for i := 0; i < 2; i++ {
		if _, err := s.RunHealthCheck(h.ID, false); err != nil {
			t.Fatalf("RunHealthCheck: %v", err)
		}
	}
	after, _ := s.GetUpstream(u.ID)
	if after.Status != model.UpstreamHealthy {
		t.Fatalf("未达阈值上游应仍健康, got %s", after.Status)
	}
	// 第 3 次失败达阈值
	h, _ = s.RunHealthCheck(h.ID, false)
	if h.ConsecutiveFailures != 3 {
		t.Fatalf("连续失败应为 3, got %d", h.ConsecutiveFailures)
	}
	after, _ = s.GetUpstream(u.ID)
	if after.Status != model.UpstreamUnhealthy {
		t.Fatalf("达阈值上游应变为不健康, got %s", after.Status)
	}
}
