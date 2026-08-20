package service

import (
	"testing"
	"time"

	"apigw/internal/model"
)

func TestGatewayEndToEndWithCircuitBreaker(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "e2e-svc")
	mustRoute(t, s, "/api/e2e", model.MethodGet, u.ID, false)
	cb, _ := s.CreateCircuitBreaker("e2e-cb", u.ID, 2, 2, 60000)

	// 初始正常放行
	res, _ := s.Proxy(ProxyRequest{Method: "GET", Path: "/api/e2e"})
	if res.StatusCode != 200 {
		t.Fatalf("初始应放行: %+v", res)
	}

	// 连续失败 2 次打开熔断
	_, _ = s.RecordCircuitResultByID(cb.ID, false)
	_, _ = s.RecordCircuitResultByID(cb.ID, false)
	res, _ = s.Proxy(ProxyRequest{Method: "GET", Path: "/api/e2e"})
	if res.StatusCode != 503 {
		t.Fatalf("熔断打开应 503: %+v", res)
	}
}

func TestGatewayHealthCheckUpstreamIntegration(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "hc-int")
	mustRoute(t, s, "/api/hc", model.MethodGet, u.ID, false)
	h, _ := s.CreateHealthCheck(u.ID, "/health", 1000, 500, 2)

	// 连续失败 2 次触发上游不健康
	_, _ = s.RunHealthCheck(h.ID, false)
	_, _ = s.RunHealthCheck(h.ID, false)
	got, _ := s.GetUpstream(u.ID)
	if got.Status != model.UpstreamUnhealthy {
		t.Fatalf("上游应不健康, got %s", got.Status)
	}
	// 不健康但未禁用仍可放行
	res, _ := s.Proxy(ProxyRequest{Method: "GET", Path: "/api/hc"})
	if res.StatusCode != 200 {
		t.Fatalf("不健康上游仍应放行: %+v", res)
	}
}

func TestGatewayNoRateLimitWhenRuleDisabled(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "rl-dis")
	rl := mustRateLimit(t, s, "rl-dis-rule", 1)
	if _, err := s.SetRateLimitStatus(rl.ID, model.RateLimitDisabled); err != nil {
		t.Fatalf("SetRateLimitStatus: %v", err)
	}
	if _, err := s.CreateRoute("/api/rldis", model.MethodGet, u.ID, rl.ID, false, true, 0, ""); err != nil {
		t.Fatalf("CreateRoute: %v", err)
	}
	// 停用限流后多次请求均应放行
	for i := 0; i < 3; i++ {
		res, _ := s.Proxy(ProxyRequest{Method: "GET", Path: "/api/rldis"})
		if res.StatusCode != 200 {
			t.Fatalf("停用限流后第 %d 次应放行: %+v", i+1, res)
		}
	}
}

func TestRouteFKValidation(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "fk-svc")
	// 引用了不存在的限流策略
	if _, err := s.CreateRoute("/api/fk", model.MethodGet, u.ID, "no-such-rl", false, true, 0, ""); err == nil {
		t.Fatalf("引用不存在的限流策略应报错")
	}
	// 引用了不存在的上游
	if _, err := s.CreateRoute("/api/fk2", model.MethodGet, "no-such-up", "", false, true, 0, ""); err == nil {
		t.Fatalf("引用不存在的上游应报错")
	}
}

func TestImportValidationSkipsInvalid(t *testing.T) {
	s := newTestService()
	snap := &GatewaySnapshot{
		Upstreams: []*model.Upstream{
			{ID: "u1", Name: "valid", Target: "http://a", Weight: 1, TimeoutMs: 1, Status: model.UpstreamHealthy},
			{ID: "u2", Name: "", Target: "http://b", Weight: 1, TimeoutMs: 1}, // 非法
		},
	}
	res, err := s.ImportSnapshot(snap)
	if err != nil {
		t.Fatalf("ImportSnapshot: %v", err)
	}
	if res.Upstreams != 1 || res.Failed != 1 {
		t.Fatalf("应 1 成功 1 失败: %+v", res)
	}
}

func TestListRoutesEmptyPage(t *testing.T) {
	s := newTestService()
	// 空列表分页应返回空结果
	items, total, err := s.ListRoutes(model.RouteFilter{}, 1, 10)
	if err != nil {
		t.Fatalf("ListRoutes: %v", err)
	}
	if total != 0 || len(items) != 0 {
		t.Fatalf("空列表应返回 0 条")
	}
	// 超出范围的页码
	u := mustUpstream(t, s, "page-svc")
	if _, err := s.CreateRoute("/api/p", model.MethodGet, u.ID, "", false, true, 0, ""); err != nil {
		t.Fatalf("CreateRoute: %v", err)
	}
	items, total, _ = s.ListRoutes(model.RouteFilter{}, 5, 10)
	if total != 1 || len(items) != 0 {
		t.Fatalf("超出范围页码应返回空: total=%d len=%d", total, len(items))
	}
}

func TestCredentialGeneratedAPIKey(t *testing.T) {
	s := newTestService()
	c, err := s.CreateCredential("auto-key", "", "admin", time.Time{})
	if err != nil {
		t.Fatalf("CreateCredential: %v", err)
	}
	if c.APIKey == "" {
		t.Fatalf("未指定 APIKey 应自动生成")
	}
}

func TestAccessLogsAreAppended(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "append-svc")
	mustRoute(t, s, "/api/append", model.MethodGet, u.ID, false)
	for i := 0; i < 10; i++ {
		if _, err := s.Proxy(ProxyRequest{Method: "GET", Path: "/api/append"}); err != nil {
			t.Fatalf("Proxy: %v", err)
		}
	}
	_, total, _ := s.ListAccessLogs(model.AccessLogFilter{}, 1, 100)
	if total != 10 {
		t.Fatalf("应记录 10 条日志, got %d", total)
	}
}
