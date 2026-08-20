package model

import "testing"

func TestRouteFilterMatch(t *testing.T) {
	r := &Route{Path: "/api/users", Method: MethodGet, UpstreamID: "u1", Enabled: true, Priority: 1}
	if !(RouteFilter{Method: MethodGet}).Match(r) {
		t.Fatalf("方法筛选应命中")
	}
	if (RouteFilter{Method: MethodPost}).Match(r) {
		t.Fatalf("不匹配方法不应命中")
	}
	if !(RouteFilter{UpstreamID: "u1"}).Match(r) {
		t.Fatalf("上游筛选应命中")
	}
	enabled := true
	if !(RouteFilter{Enabled: &enabled}).Match(r) {
		t.Fatalf("启用筛选应命中")
	}
	disabled := false
	if (RouteFilter{Enabled: &disabled}).Match(r) {
		t.Fatalf("禁用筛选不应命中启用路由")
	}
	if !(RouteFilter{Keyword: "users"}).Match(r) {
		t.Fatalf("关键字应命中路径")
	}
}

func TestUpstreamFilterMatch(t *testing.T) {
	u := &Upstream{Name: "svc-a", Target: "http://10.0.0.1", Status: UpstreamHealthy}
	if !(UpstreamFilter{Status: UpstreamHealthy}).Match(u) {
		t.Fatalf("状态筛选应命中")
	}
	if (UpstreamFilter{Status: UpstreamDisabled}).Match(u) {
		t.Fatalf("不匹配状态不应命中")
	}
	if !(UpstreamFilter{Keyword: "svc"}).Match(u) {
		t.Fatalf("关键字应命中名称")
	}
	if !(UpstreamFilter{Keyword: "10.0.0.1"}).Match(u) {
		t.Fatalf("关键字应命中地址")
	}
}

func TestRateLimitFilterMatch(t *testing.T) {
	r := &RateLimitRule{Name: "rl", Algorithm: AlgorithmTokenBucket, Status: RateLimitEnabled}
	if !(RateLimitFilter{Algorithm: AlgorithmTokenBucket}).Match(r) {
		t.Fatalf("算法筛选应命中")
	}
	if (RateLimitFilter{Algorithm: AlgorithmSlidingWindow}).Match(r) {
		t.Fatalf("不匹配算法不应命中")
	}
	if !(RateLimitFilter{Status: RateLimitEnabled}).Match(r) {
		t.Fatalf("状态筛选应命中")
	}
}

func TestCredentialFilterMatch(t *testing.T) {
	c := &Credential{Name: "client-a", APIKey: "key-123", Status: CredentialActive}
	if !(CredentialFilter{Status: CredentialActive}).Match(c) {
		t.Fatalf("状态筛选应命中")
	}
	if !(CredentialFilter{Keyword: "client"}).Match(c) {
		t.Fatalf("关键字应命中名称")
	}
	if !(CredentialFilter{Keyword: "key-123"}).Match(c) {
		t.Fatalf("关键字应命中 APIKey")
	}
	if (CredentialFilter{Keyword: "zzz"}).Match(c) {
		t.Fatalf("无关关键字不应命中")
	}
}

func TestAccessLogFilterMatch(t *testing.T) {
	l := &AccessLog{RouteID: "r1", Method: "GET", Path: "/api/users", StatusCode: 200, Decision: DecisionAllowed}
	if !(AccessLogFilter{RouteID: "r1"}).Match(l) {
		t.Fatalf("路由筛选应命中")
	}
	if !(AccessLogFilter{Method: "GET"}).Match(l) {
		t.Fatalf("方法筛选应命中")
	}
	if !(AccessLogFilter{StatusCode: 200}).Match(l) {
		t.Fatalf("状态码筛选应命中")
	}
	if (AccessLogFilter{StatusCode: 500}).Match(l) {
		t.Fatalf("不匹配状态码不应命中")
	}
	if !(AccessLogFilter{Decision: DecisionAllowed}).Match(l) {
		t.Fatalf("决策筛选应命中")
	}
	if !(AccessLogFilter{Path: "users"}).Match(l) {
		t.Fatalf("路径包含筛选应命中")
	}
}

func TestPluginFilterMatch(t *testing.T) {
	p := &Plugin{Name: "p1", Type: PluginAuth, Enabled: true}
	if !(PluginFilter{Type: PluginAuth}).Match(p) {
		t.Fatalf("类型筛选应命中")
	}
	enabled := true
	if !(PluginFilter{Enabled: &enabled}).Match(p) {
		t.Fatalf("启用筛选应命中")
	}
	disabled := false
	if (PluginFilter{Enabled: &disabled}).Match(p) {
		t.Fatalf("禁用筛选不应命中启用插件")
	}
}

func TestHealthCheckFilterMatch(t *testing.T) {
	h := &HealthCheck{UpstreamID: "u1", Status: HealthCheckEnabled, LastResult: CheckResultUp}
	if !(HealthCheckFilter{UpstreamID: "u1"}).Match(h) {
		t.Fatalf("上游筛选应命中")
	}
	if !(HealthCheckFilter{Status: HealthCheckEnabled}).Match(h) {
		t.Fatalf("状态筛选应命中")
	}
	if !(HealthCheckFilter{LastResult: CheckResultUp}).Match(h) {
		t.Fatalf("结果筛选应命中")
	}
	if (HealthCheckFilter{LastResult: CheckResultDown}).Match(h) {
		t.Fatalf("不匹配结果不应命中")
	}
}

func TestCircuitBreakerFilterMatch(t *testing.T) {
	c := &CircuitBreaker{UpstreamID: "u1", State: CircuitClosed}
	if !(CircuitBreakerFilter{UpstreamID: "u1"}).Match(c) {
		t.Fatalf("上游筛选应命中")
	}
	if !(CircuitBreakerFilter{State: CircuitClosed}).Match(c) {
		t.Fatalf("状态筛选应命中")
	}
	if (CircuitBreakerFilter{State: CircuitOpen}).Match(c) {
		t.Fatalf("不匹配状态不应命中")
	}
}
