package service

import (
	"testing"
	"time"

	"apigw/internal/model"
)

func TestUpstreamByNameLookup(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "lookup-svc")
	got, err := s.store.GetUpstreamByName("lookup-svc")
	if err != nil || got.ID != u.ID {
		t.Fatalf("GetUpstreamByName: got=%v err=%v", got, err)
	}
	if _, err := s.store.GetUpstreamByName("missing"); err == nil {
		t.Fatalf("缺失名称应报错")
	}
}

func TestImportExportRoundTrip(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "rt-svc")
	rl := mustRateLimit(t, s, "rt-rl", 10)
	_, _ = s.CreateRoute("/api/rt", model.MethodGet, u.ID, rl.ID, true, true, 5, "round trip")
	_, _ = s.CreateHealthCheck(u.ID, "/health", 1000, 500, 2)
	_, _ = s.CreateCircuitBreaker("rt-cb", u.ID, 3, 2, 60000)
	_, _ = s.CreatePlugin("rt-plugin", model.PluginLogging, "{}", true, 1)

	snap, _ := s.ExportSnapshot()
	s2 := newTestService()
	res, err := s2.ImportSnapshot(snap)
	if err != nil {
		t.Fatalf("ImportSnapshot: %v", err)
	}
	if res.Upstreams != 1 || res.Routes != 1 || res.RateLimitRules != 1 || res.HealthChecks != 1 || res.CircuitBreakers != 1 || res.Plugins != 1 {
		t.Fatalf("往返导入统计不正确: %+v", res)
	}
}

func TestRouteDisabledNotMatched(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "svc-dis")
	r := mustRoute(t, s, "/api/dis", model.MethodGet, u.ID, false)
	// 禁用
	if _, err := s.UpdateRoute(r.ID, "", "", "", nil, boolPtr(false), nil); err != nil {
		t.Fatalf("UpdateRoute: %v", err)
	}
	if s.matchRoute(model.MethodGet, "/api/dis") != nil {
		t.Fatalf("禁用路由不应被匹配")
	}
}

func boolPtr(b bool) *bool { return &b }

func TestRouteMethodAnyMatchesAll(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "svc-any")
	if _, err := s.CreateRoute("/api/any", model.MethodAny, u.ID, "", false, true, 0, ""); err != nil {
		t.Fatalf("CreateRoute: %v", err)
	}
	for _, m := range []string{"GET", "POST", "PUT", "DELETE"} {
		if s.matchRoute(m, "/api/any") == nil {
			t.Fatalf("ANY 路由应匹配 %s", m)
		}
	}
}

func TestCredentialRolesRoundTrip(t *testing.T) {
	s := newTestService()
	c, err := s.CreateCredential("role-user", "role-key", "admin,reader", time.Time{})
	if err != nil {
		t.Fatalf("CreateCredential: %v", err)
	}
	if c.Roles != "admin,reader" {
		t.Fatalf("角色应保存, got %s", c.Roles)
	}
}

func TestUpstreamStatusFullTransitions(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "svc-full")
	// healthy -> unhealthy
	if _, err := s.SetUpstreamStatus(u.ID, model.UpstreamUnhealthy); err != nil {
		t.Fatalf("healthy->unhealthy: %v", err)
	}
	// unhealthy -> healthy
	if _, err := s.SetUpstreamStatus(u.ID, model.UpstreamHealthy); err != nil {
		t.Fatalf("unhealthy->healthy: %v", err)
	}
	// healthy -> disabled
	if _, err := s.SetUpstreamStatus(u.ID, model.UpstreamDisabled); err != nil {
		t.Fatalf("healthy->disabled: %v", err)
	}
	// disabled -> healthy
	if _, err := s.SetUpstreamStatus(u.ID, model.UpstreamHealthy); err != nil {
		t.Fatalf("disabled->healthy: %v", err)
	}
}

func TestCredentialFullTransitions(t *testing.T) {
	s := newTestService()
	c := mustCredential(t, s, "full-key")
	if _, err := s.RevokeCredential(c.ID); err != nil {
		t.Fatalf("RevokeCredential: %v", err)
	}
	if _, err := s.ActivateCredential(c.ID); err != nil {
		t.Fatalf("ActivateCredential: %v", err)
	}
	if _, err := s.RevokeCredential(c.ID); err != nil {
		t.Fatalf("再次 RevokeCredential: %v", err)
	}
	// 已吊销再次吊销应报错
	if _, err := s.RevokeCredential(c.ID); err == nil {
		t.Fatalf("已吊销再次吊销应报错")
	}
}

func TestProxyDeniedReasonLogged(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "svc-reason")
	mustRoute(t, s, "/api/reason", model.MethodGet, u.ID, true)
	_, _ = s.Proxy(ProxyRequest{Method: "GET", Path: "/api/reason"})
	logs, _, _ := s.ListAccessLogs(model.AccessLogFilter{}, 1, 10)
	if len(logs) != 1 || logs[0].Reason == "" {
		t.Fatalf("拒绝原因应被记录: %+v", logs)
	}
}
