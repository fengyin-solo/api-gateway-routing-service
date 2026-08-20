package service

import (
	"testing"
	"time"

	"apigw/internal/model"
)

func TestCircuitBreakerStateMachine(t *testing.T) {
	now := time.Now()
	cb := &model.CircuitBreaker{
		Name: "cb1", UpstreamID: "u1", FailureThreshold: 3, SuccessThreshold: 2,
		OpenTimeoutMs: 100, State: model.CircuitClosed, LastStateChange: now,
	}
	// 闭合态允许放行
	if !cb.AllowRequest() {
		t.Fatalf("闭合态应允许放行")
	}
	// 失败 2 次未达阈值
	cb.RecordFailure(now)
	cb.RecordFailure(now)
	if cb.State != model.CircuitClosed {
		t.Fatalf("未达阈值应仍闭合, got %s", cb.State)
	}
	// 第 3 次失败打开熔断
	cb.RecordFailure(now)
	if cb.State != model.CircuitOpen {
		t.Fatalf("达阈值应打开熔断, got %s", cb.State)
	}
	if cb.AllowRequest() {
		t.Fatalf("打开态不应放行")
	}
	// 未到冷却时间不能半开
	if cb.TryHalfOpen(now) {
		t.Fatalf("未到冷却时间不应半开")
	}
	// 到冷却时间后半开
	later := now.Add(200 * time.Millisecond)
	if !cb.TryHalfOpen(later) {
		t.Fatalf("到冷却时间应半开")
	}
	if cb.State != model.CircuitHalfOpen {
		t.Fatalf("应为半开态, got %s", cb.State)
	}
	// 半开态成功达阈值后闭合
	cb.RecordSuccess(later)
	cb.RecordSuccess(later)
	if cb.State != model.CircuitClosed {
		t.Fatalf("半开成功达阈值应闭合, got %s", cb.State)
	}
}

func TestCircuitBreakerValidate(t *testing.T) {
	valid := &model.CircuitBreaker{Name: "cb", UpstreamID: "u1", FailureThreshold: 3, SuccessThreshold: 2, OpenTimeoutMs: 100, State: ""}
	if err := valid.Validate(); err != nil {
		t.Fatalf("合法熔断器不应报错: %v", err)
	}
	if valid.State != model.CircuitClosed {
		t.Fatalf("空状态应默认 closed, got %s", valid.State)
	}
	cases := []struct {
		name string
		cb   *model.CircuitBreaker
	}{
		{"空名称", &model.CircuitBreaker{Name: "", UpstreamID: "u1", FailureThreshold: 1, SuccessThreshold: 1, OpenTimeoutMs: 1}},
		{"空上游", &model.CircuitBreaker{Name: "cb", UpstreamID: "", FailureThreshold: 1, SuccessThreshold: 1, OpenTimeoutMs: 1}},
		{"零失败阈值", &model.CircuitBreaker{Name: "cb", UpstreamID: "u1", FailureThreshold: 0, SuccessThreshold: 1, OpenTimeoutMs: 1}},
		{"零成功阈值", &model.CircuitBreaker{Name: "cb", UpstreamID: "u1", FailureThreshold: 1, SuccessThreshold: 0, OpenTimeoutMs: 1}},
		{"零冷却", &model.CircuitBreaker{Name: "cb", UpstreamID: "u1", FailureThreshold: 1, SuccessThreshold: 1, OpenTimeoutMs: 0}},
		{"非法状态", &model.CircuitBreaker{Name: "cb", UpstreamID: "u1", FailureThreshold: 1, SuccessThreshold: 1, OpenTimeoutMs: 1, State: "x"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := c.cb.Validate(); err == nil {
				t.Fatalf("应校验失败")
			}
		})
	}
}

func TestCircuitBreakerServiceFlow(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "svc-a")
	cb, err := s.CreateCircuitBreaker("cb-a", u.ID, 3, 2, 60000)
	if err != nil {
		t.Fatalf("CreateCircuitBreaker: %v", err)
	}
	// 失败 3 次打开
	for i := 0; i < 3; i++ {
		if _, err := s.RecordCircuitResultByID(cb.ID, false); err != nil {
			t.Fatalf("RecordCircuitResultByID: %v", err)
		}
	}
	got, _ := s.GetCircuitBreaker(cb.ID)
	if got.State != model.CircuitOpen {
		t.Fatalf("3 次失败后应打开, got %s", got.State)
	}
}

func TestProxyCircuitBreakerOpen(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "svc-a")
	mustRoute(t, s, "/api/cb", model.MethodGet, u.ID, false)
	cb, _ := s.CreateCircuitBreaker("cb-a", u.ID, 1, 2, 60000)
	// 失败 1 次即打开
	if _, err := s.RecordCircuitResultByID(cb.ID, false); err != nil {
		t.Fatalf("RecordCircuitResultByID: %v", err)
	}
	res, _ := s.Proxy(ProxyRequest{Method: "GET", Path: "/api/cb"})
	if res.StatusCode != 503 || res.Reason != "上游熔断中" {
		t.Fatalf("熔断打开应拒绝 503: %+v", res)
	}
}

func TestValidateConfig(t *testing.T) {
	s := newTestService()
	// 空配置应有效
	report, err := s.ValidateConfig()
	if err != nil {
		t.Fatalf("ValidateConfig: %v", err)
	}
	if !report.Valid {
		t.Fatalf("空配置应有效: %+v", report.Issues)
	}

	// 创建孤立上游 -> 告警（不影响 Valid）
	mustUpstream(t, s, "orphan")
	report, _ = s.ValidateConfig()
	if !report.Valid || report.IssueCount != 1 {
		t.Fatalf("孤立上游应产生 1 条告警且仍 Valid: %+v", report.Issues)
	}
}

func TestLatencyStatsAndTopPaths(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "svc-a")
	mustRoute(t, s, "/api/users", model.MethodGet, u.ID, false)
	for i := 0; i < 5; i++ {
		if _, err := s.Proxy(ProxyRequest{Method: "GET", Path: "/api/users"}); err != nil {
			t.Fatalf("Proxy: %v", err)
		}
	}
	lat, err := s.LatencyStats()
	if err != nil {
		t.Fatalf("LatencyStats: %v", err)
	}
	if lat.Count != 5 {
		t.Fatalf("延迟统计样本数应为 5, got %d", lat.Count)
	}
	top, err := s.TopPaths(10)
	if err != nil {
		t.Fatalf("TopPaths: %v", err)
	}
	if len(top) != 1 || top[0].Path != "/api/users" || top[0].Count != 5 {
		t.Fatalf("TopPaths 不正确: %+v", top)
	}
}

func TestCleanupAccessLogs(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "svc-a")
	mustRoute(t, s, "/api/users", model.MethodGet, u.ID, false)
	for i := 0; i < 3; i++ {
		if _, err := s.Proxy(ProxyRequest{Method: "GET", Path: "/api/users"}); err != nil {
			t.Fatalf("Proxy: %v", err)
		}
	}
	// 清理未来时间之前的日志（即全部）
	res, err := s.CleanupAccessLogs(time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("CleanupAccessLogs: %v", err)
	}
	if res.Deleted != 3 {
		t.Fatalf("应删除 3 条, got %d", res.Deleted)
	}
}

func TestPreviewRoute(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "svc-a")
	mustRoute(t, s, "/api/users", model.MethodGet, u.ID, false)
	r := s.PreviewRoute(model.MethodGet, "/api/users")
	if r == nil {
		t.Fatalf("预览路由应命中")
	}
	if s.PreviewRoute(model.MethodPost, "/api/users") != nil {
		t.Fatalf("方法不匹配预览应返回 nil")
	}
}
