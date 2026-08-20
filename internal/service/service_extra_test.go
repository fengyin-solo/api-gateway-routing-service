package service

import (
	"testing"

	"apigw/internal/model"
)

func TestImportExportSnapshot(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "svc-a")
	rl := mustRateLimit(t, s, "limit-1", 10)
	if _, err := s.CreateRoute("/api/a", model.MethodGet, u.ID, rl.ID, false, true, 0, ""); err != nil {
		t.Fatalf("CreateRoute: %v", err)
	}
	mustCredential(t, s, "key-1")

	snap, err := s.ExportSnapshot()
	if err != nil {
		t.Fatalf("ExportSnapshot: %v", err)
	}
	if len(snap.Upstreams) != 1 || len(snap.Routes) != 1 || len(snap.Credentials) != 1 || len(snap.RateLimitRules) != 1 {
		t.Fatalf("导出快照不完整: %+v", snap)
	}

	// 导入到全新实例
	s2 := newTestService()
	res, err := s2.ImportSnapshot(snap)
	if err != nil {
		t.Fatalf("ImportSnapshot: %v", err)
	}
	if res.Upstreams != 1 || res.Routes != 1 || res.Credentials != 1 || res.RateLimitRules != 1 {
		t.Fatalf("导入统计不正确: %+v", res)
	}
	if len(s2.store.ListRoutes()) != 1 {
		t.Fatalf("导入后应有 1 条路由")
	}
}

func TestImportSnapshotValidatesFK(t *testing.T) {
	s := newTestService()
	// 路由引用了不存在的上游，导入应失败
	snap := &GatewaySnapshot{
		Routes: []*model.Route{
			{ID: "r1", Path: "/a", Method: model.MethodGet, UpstreamID: "no-such-upstream", Enabled: true},
		},
	}
	res, err := s.ImportSnapshot(snap)
	if err != nil {
		t.Fatalf("ImportSnapshot: %v", err)
	}
	if res.Routes != 0 || res.Failed != 1 {
		t.Fatalf("外键校验失败应计入 Failed: %+v", res)
	}
}

func TestRouteHitStats(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "svc-a")
	mustRoute(t, s, "/api/users", model.MethodGet, u.ID, false)
	for i := 0; i < 3; i++ {
		if _, err := s.Proxy(ProxyRequest{Method: "GET", Path: "/api/users"}); err != nil {
			t.Fatalf("Proxy: %v", err)
		}
	}
	stats, err := s.RouteHitStats()
	if err != nil {
		t.Fatalf("RouteHitStats: %v", err)
	}
	if len(stats) != 1 || stats[0].Hits != 3 {
		t.Fatalf("路由命中统计不正确: %+v", stats)
	}
}

func TestAccessLogSummary(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "svc-a")
	mustRoute(t, s, "/api/users", model.MethodGet, u.ID, false)
	// 一次放行 + 一次未匹配
	_, _ = s.Proxy(ProxyRequest{Method: "GET", Path: "/api/users"})
	_, _ = s.Proxy(ProxyRequest{Method: "GET", Path: "/nope"})
	sum, err := s.AccessLogSummary()
	if err != nil {
		t.Fatalf("AccessLogSummary: %v", err)
	}
	if sum.Total != 2 || sum.Allowed != 1 || sum.Denied != 1 {
		t.Fatalf("访问汇总不正确: %+v", sum)
	}
}

func TestUpstreamHealthStats(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "svc-a")
	if _, err := s.CreateHealthCheck(u.ID, "/health", 1000, 500, 2); err != nil {
		t.Fatalf("CreateHealthCheck: %v", err)
	}
	stats, err := s.UpstreamHealthStats()
	if err != nil {
		t.Fatalf("UpstreamHealthStats: %v", err)
	}
	if len(stats) != 1 || stats[0].LastResult != model.CheckResultUnknown {
		t.Fatalf("上游健康统计不正确: %+v", stats)
	}
}

func TestSetUpstreamStatusInvalidTransition(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "svc-a")
	if _, err := s.SetUpstreamStatus(u.ID, model.UpstreamDisabled); err != nil {
		t.Fatalf("healthy -> disabled: %v", err)
	}
	if _, err := s.SetUpstreamStatus(u.ID, model.UpstreamDisabled); err == nil {
		t.Fatalf("disabled -> disabled 应报错")
	}
}

func TestListRoutesFilterAndPagination(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "svc-a")
	for i := 0; i < 6; i++ {
		path := "/api/path" + string(rune('0'+i))
		if _, err := s.CreateRoute(path, model.MethodGet, u.ID, "", false, i%2 == 0, i, ""); err != nil {
			t.Fatalf("CreateRoute: %v", err)
		}
	}
	items, total, _ := s.ListRoutes(model.RouteFilter{}, 1, 3)
	if total != 6 || len(items) != 3 {
		t.Fatalf("分页错误: total=%d len=%d", total, len(items))
	}
	enabled := true
	_, total, _ = s.ListRoutes(model.RouteFilter{Enabled: &enabled}, 1, 100)
	if total != 3 {
		t.Fatalf("启用筛选应 3 条, got %d", total)
	}
}

func TestListCredentialsPagination(t *testing.T) {
	s := newTestService()
	for i := 0; i < 4; i++ {
		mustCredential(t, s, "key-"+string(rune('0'+i)))
	}
	_, total, _ := s.ListCredentials(model.CredentialFilter{}, 1, 2)
	if total != 4 {
		t.Fatalf("凭证总数应 4, got %d", total)
	}
}

func TestDeleteRoute(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "svc-a")
	r := mustRoute(t, s, "/api/x", model.MethodGet, u.ID, false)
	if err := s.DeleteRoute(r.ID); err != nil {
		t.Fatalf("DeleteRoute: %v", err)
	}
	if _, err := s.GetRoute(r.ID); err == nil {
		t.Fatalf("删除后查询应报错")
	}
}

func TestPluginAndRateLimitLifecycle(t *testing.T) {
	s := newTestService()
	p, err := s.CreatePlugin("auth-plugin", model.PluginAuth, `{"header":"X-Key"}`, true, 10)
	if err != nil {
		t.Fatalf("CreatePlugin: %v", err)
	}
	disabled := false
	p, err = s.UpdatePlugin(p.ID, `{"header":"X-Key2"}`, &disabled, nil)
	if err != nil {
		t.Fatalf("UpdatePlugin: %v", err)
	}
	if p.Enabled {
		t.Fatalf("插件应已禁用")
	}

	rl := mustRateLimit(t, s, "rl-x", 5)
	if _, err := s.SetRateLimitStatus(rl.ID, model.RateLimitDisabled); err != nil {
		t.Fatalf("SetRateLimitStatus: %v", err)
	}
	if _, err := s.SetRateLimitStatus(rl.ID, model.RateLimitEnabled); err != nil {
		t.Fatalf("SetRateLimitStatus: %v", err)
	}
	if _, err := s.SetRateLimitStatus(rl.ID, "bad"); err == nil {
		t.Fatalf("非法状态应报错")
	}
}
