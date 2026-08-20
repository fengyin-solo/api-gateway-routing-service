package service

import (
	"testing"

	"apigw/internal/model"
)

func TestListUpstreamsPagination(t *testing.T) {
	s := newTestService()
	for i := 0; i < 5; i++ {
		name := "svc-" + string(rune('a'+i))
		if _, err := s.CreateUpstream(name, "http://10.0.0.1:8080", 10, 3000, 1); err != nil {
			t.Fatalf("CreateUpstream: %v", err)
		}
	}
	items, total, _ := s.ListUpstreams(model.UpstreamFilter{}, 1, 2)
	if total != 5 || len(items) != 2 {
		t.Fatalf("分页错误: total=%d len=%d", total, len(items))
	}
	_, total, _ = s.ListUpstreams(model.UpstreamFilter{Status: model.UpstreamDisabled}, 1, 100)
	if total != 0 {
		t.Fatalf("停用筛选应 0 条, got %d", total)
	}
}

func TestListRateLimitsPagination(t *testing.T) {
	s := newTestService()
	for i := 0; i < 4; i++ {
		name := "rl-" + string(rune('a'+i))
		if _, err := s.CreateRateLimitRule(name, model.AlgorithmTokenBucket, 10, 10, 1000); err != nil {
			t.Fatalf("CreateRateLimitRule: %v", err)
		}
	}
	_, total, _ := s.ListRateLimitRules(model.RateLimitFilter{}, 1, 2)
	if total != 4 {
		t.Fatalf("总数应 4, got %d", total)
	}
	_, total, _ = s.ListRateLimitRules(model.RateLimitFilter{Algorithm: model.AlgorithmSlidingWindow}, 1, 100)
	if total != 0 {
		t.Fatalf("滑动窗口筛选应 0, got %d", total)
	}
}

func TestListPluginsPagination(t *testing.T) {
	s := newTestService()
	for i := 0; i < 3; i++ {
		name := "plugin-" + string(rune('a'+i))
		if _, err := s.CreatePlugin(name, model.PluginLogging, "{}", true, i); err != nil {
			t.Fatalf("CreatePlugin: %v", err)
		}
	}
	_, total, _ := s.ListPlugins(model.PluginFilter{}, 1, 2)
	if total != 3 {
		t.Fatalf("总数应 3, got %d", total)
	}
}

func TestListHealthChecksPagination(t *testing.T) {
	s := newTestService()
	for i := 0; i < 3; i++ {
		u := mustUpstream(t, s, "svc-"+string(rune('a'+i)))
		if _, err := s.CreateHealthCheck(u.ID, "/health", 1000, 500, 2); err != nil {
			t.Fatalf("CreateHealthCheck: %v", err)
		}
	}
	_, total, _ := s.ListHealthChecks(model.HealthCheckFilter{}, 1, 2)
	if total != 3 {
		t.Fatalf("总数应 3, got %d", total)
	}
}

func TestListCircuitBreakersPagination(t *testing.T) {
	s := newTestService()
	for i := 0; i < 3; i++ {
		u := mustUpstream(t, s, "svc-cb-"+string(rune('a'+i)))
		if _, err := s.CreateCircuitBreaker("cb-"+string(rune('a'+i)), u.ID, 2, 2, 1000); err != nil {
			t.Fatalf("CreateCircuitBreaker: %v", err)
		}
	}
	_, total, _ := s.ListCircuitBreakers(model.CircuitBreakerFilter{}, 1, 2)
	if total != 3 {
		t.Fatalf("总数应 3, got %d", total)
	}
}

func TestListAccessLogsPagination(t *testing.T) {
	s := newTestService()
	u := mustUpstream(t, s, "svc-a")
	mustRoute(t, s, "/api/users", model.MethodGet, u.ID, false)
	for i := 0; i < 5; i++ {
		if _, err := s.Proxy(ProxyRequest{Method: "GET", Path: "/api/users"}); err != nil {
			t.Fatalf("Proxy: %v", err)
		}
	}
	items, total, _ := s.ListAccessLogs(model.AccessLogFilter{}, 1, 2)
	if total != 5 || len(items) != 2 {
		t.Fatalf("分页错误: total=%d len=%d", total, len(items))
	}
	_, total, _ = s.ListAccessLogs(model.AccessLogFilter{Decision: model.DecisionDenied}, 1, 100)
	if total != 0 {
		t.Fatalf("拒绝筛选应 0, got %d", total)
	}
}
