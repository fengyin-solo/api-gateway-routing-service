package service

import (
	"testing"

	"apigw/internal/model"
)

// TestAdminDisplayPolishingDoesNotPoisonBusinessPath 复现并固化共享状态污染链路：
// 管理页先拿限流/访问日志/健康检查/熔断器对象做"展示加工"（改写阈值、路径、名称），
// 随后业务转发链路 Proxy / CheckCircuit 读到的必须是原始权威值，而非被串改的值。
func TestAdminDisplayPolishingDoesNotPoisonBusinessPath(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "poison-svc")
	rl := mustRateLimit(t, s, "poison-rl", 1) // 限流阈值 1
	if _, err := s.CreateRoute("/api/poison", model.MethodGet, u.ID, rl.ID, false, true, 0, ""); err != nil {
		t.Fatalf("CreateRoute: %v", err)
	}
	hc, err := s.CreateHealthCheck(u.ID, "/health", 1000, 500, 3)
	if err != nil {
		t.Fatalf("CreateHealthCheck: %v", err)
	}
	cb, err := s.CreateCircuitBreaker("poison-cb", u.ID, 2, 1, 60000)
	if err != nil {
		t.Fatalf("CreateCircuitBreaker: %v", err)
	}

	// --- 管理页"展示加工"：拿到对象后篡改用于展示的字段 ---
	if rules, _, err := s.ListRateLimitRules(model.RateLimitFilter{}, 1, 10); err == nil {
		for _, r := range rules {
			r.Limit = 99999 // 串改限流阈值，试图放行任意流量
		}
	}
	if logs, _, err := s.ListAccessLogs(model.AccessLogFilter{}, 1, 10); err == nil {
		for _, l := range logs {
			l.Path = "/tampered" // 串改访问日志路径
		}
	}
	if hcs, _, err := s.ListHealthChecks(model.HealthCheckFilter{}, 1, 10); err == nil {
		for _, h := range hcs {
			h.Path = "/tampered-health" // 串改健康检查路径
		}
	}
	if cbs, _, err := s.ListCircuitBreakers(model.CircuitBreakerFilter{}, 1, 10); err == nil {
		for _, c := range cbs {
			c.Name = "tampered-name"    // 串改熔断器名称
			c.State = model.CircuitOpen // 试图让业务链路误判熔断打开
		}
	}
	// 单条 Get 同样不应污染存储
	if got, err := s.GetRateLimitRule(rl.ID); err == nil {
		got.Limit = 99999
	}
	if got, err := s.GetHealthCheck(hc.ID); err == nil {
		got.Path = "/tampered-health"
	}
	if got, err := s.GetCircuitBreaker(cb.ID); err == nil {
		got.Name = "tampered-name"
		got.State = model.CircuitOpen
	}

	// --- 业务转发链路读到的必须是原始权威值 ---
	// 1) 限流阈值仍为 1：第一次放行，第二次 429。
	res, _ := s.Proxy(ProxyRequest{Method: "GET", Path: "/api/poison"})
	if res.StatusCode != 200 {
		t.Fatalf("展示加工后限流阈值不应被放大, 第一次应放行: %+v", res)
	}
	res, _ = s.Proxy(ProxyRequest{Method: "GET", Path: "/api/poison"})
	if res.StatusCode != 429 || !res.RateLimited {
		t.Fatalf("限流阈值仍应为 1, 第二次应 429: %+v", res)
	}

	// 2) 熔断器仍为 closed、名称未变：业务链路正常放行，不误判熔断。
	gotCB, err := s.CheckCircuit(u.ID)
	if err != nil {
		t.Fatalf("CheckCircuit: %v", err)
	}
	if gotCB != nil && !gotCB.AllowRequest() {
		t.Fatalf("熔断器状态被展示加工串改为 open, 业务链路误判熔断")
	}
	if cb2, err := s.GetCircuitBreaker(cb.ID); err == nil && cb2.Name != "poison-cb" {
		t.Fatalf("熔断器名称被串改, 期望 poison-cb, got %q", cb2.Name)
	}

	// 3) 健康检查路径仍为 /health，未被串改。
	if h2, err := s.GetHealthCheck(hc.ID); err == nil && h2.Path != "/health" {
		t.Fatalf("健康检查路径被串改, 期望 /health, got %q", h2.Path)
	}

	// 4) 访问日志路径未被串改（上述 Proxy 已写入真实路径日志）。
	logs, _, _ := s.ListAccessLogs(model.AccessLogFilter{}, 1, 100)
	for _, l := range logs {
		if l.Path == "/tampered" {
			t.Fatalf("访问日志路径被展示加工污染: %q", l.Path)
		}
		if l.Path != "/api/poison" {
			// 业务侧记录的应是与请求一致的原始路径
			t.Fatalf("访问日志路径异常, 期望 /api/poison, got %q", l.Path)
		}
	}
}

// TestAdminWritebackPresistsIndependently 确认合法的读-改-写回仍能持久化，
// 防止防御性拷贝把正常的启停/状态流转一并阻断，四类配置互不影响。
func TestAdminWritebackPersistsIndependently(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "wb-svc")
	rl := mustRateLimit(t, s, "wb-rl", 10)
	hc, err := s.CreateHealthCheck(u.ID, "/health", 1000, 500, 3)
	if err != nil {
		t.Fatalf("CreateHealthCheck: %v", err)
	}
	cb, err := s.CreateCircuitBreaker("wb-cb", u.ID, 1, 1, 60000)
	if err != nil {
		t.Fatalf("CreateCircuitBreaker: %v", err)
	}

	// 限流：停用后读回应为 disabled
	if _, err := s.SetRateLimitStatus(rl.ID, model.RateLimitDisabled); err != nil {
		t.Fatalf("SetRateLimitStatus: %v", err)
	}
	if r, err := s.GetRateLimitRule(rl.ID); err == nil && r.Status != model.RateLimitDisabled {
		t.Fatalf("限流停用未持久化, got %s", r.Status)
	}

	// 健康检查：连续失败达阈值后联动上游不健康
	for i := 0; i < 3; i++ {
		if _, err := s.RunHealthCheck(hc.ID, false); err != nil {
			t.Fatalf("RunHealthCheck: %v", err)
		}
	}
	if u2, err := s.GetUpstream(u.ID); err == nil && u2.Status != model.UpstreamUnhealthy {
		t.Fatalf("健康检查联动未生效, got %s", u2.Status)
	}

	// 熔断器：一次失败即打开，读回应为 open
	if _, err := s.RecordCircuitResultByID(cb.ID, false); err != nil {
		t.Fatalf("RecordCircuitResultByID: %v", err)
	}
	if c, err := s.GetCircuitBreaker(cb.ID); err == nil && c.State != model.CircuitOpen {
		t.Fatalf("熔断打开未持久化, got %s", c.State)
	}

	// 互不影响：限流已停用，但熔断/健康检查状态独立存在
	if c, err := s.GetCircuitBreaker(cb.ID); err == nil && c.Name != "wb-cb" {
		t.Fatalf("熔断器名称被其它配置污染, got %q", c.Name)
	}
}
