package model

import (
	"testing"
	"time"
)

func TestRouteValidate(t *testing.T) {
	valid := &Route{Path: "/api/users", Method: "GET", UpstreamID: "u1", Enabled: true, Priority: 0}
	if err := valid.Validate(); err != nil {
		t.Fatalf("合法路由不应报错: %v", err)
	}
	cases := []struct {
		name string
		r    *Route
	}{
		{"空路径", &Route{Path: "", Method: "GET", UpstreamID: "u1"}},
		{"路径无斜杠", &Route{Path: "users", Method: "GET", UpstreamID: "u1"}},
		{"非法方法", &Route{Path: "/a", Method: "PATCH", UpstreamID: "u1"}},
		{"空上游", &Route{Path: "/a", Method: "GET", UpstreamID: ""}},
		{"负优先级", &Route{Path: "/a", Method: "GET", UpstreamID: "u1", Priority: -1}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := c.r.Validate(); err == nil {
				t.Fatalf("应校验失败")
			}
		})
	}
}

func TestRouteMatch(t *testing.T) {
	r := &Route{Path: "/api/users/*", Method: MethodAny}
	if !r.Match(MethodGet, "/api/users/list") {
		t.Fatalf("通配符应匹配子路径")
	}
	if r.Match(MethodGet, "/api/orders") {
		t.Fatalf("不相关路径不应匹配")
	}
	exact := &Route{Path: "/health", Method: MethodGet}
	if !exact.Match(MethodGet, "/health") {
		t.Fatalf("精确匹配应命中")
	}
	if exact.Match(MethodPost, "/health") {
		t.Fatalf("方法不匹配不应命中")
	}
}

func TestUpstreamValidate(t *testing.T) {
	valid := &Upstream{Name: "svc-a", Target: "http://10.0.0.1:8080", Weight: 10, TimeoutMs: 3000, Status: ""}
	if err := valid.Validate(); err != nil {
		t.Fatalf("合法上游不应报错: %v", err)
	}
	if valid.Status != UpstreamHealthy {
		t.Fatalf("空状态应默认 healthy, got %s", valid.Status)
	}
	cases := []struct {
		name string
		u    *Upstream
	}{
		{"空名称", &Upstream{Name: "", Target: "http://a", Weight: 1, TimeoutMs: 1}},
		{"非法地址", &Upstream{Name: "a", Target: "ftp://a", Weight: 1, TimeoutMs: 1}},
		{"零权重", &Upstream{Name: "a", Target: "http://a", Weight: 0, TimeoutMs: 1}},
		{"零超时", &Upstream{Name: "a", Target: "http://a", Weight: 1, TimeoutMs: 0}},
		{"负重试", &Upstream{Name: "a", Target: "http://a", Weight: 1, TimeoutMs: 1, Retries: -1}},
		{"非法状态", &Upstream{Name: "a", Target: "http://a", Weight: 1, TimeoutMs: 1, Status: "x"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := c.u.Validate(); err == nil {
				t.Fatalf("应校验失败")
			}
		})
	}
}

func TestUpstreamTransition(t *testing.T) {
	if !CanTransitionUpstream(UpstreamHealthy, UpstreamUnhealthy) {
		t.Fatalf("healthy 应能流转到 unhealthy")
	}
	if !CanTransitionUpstream(UpstreamUnhealthy, UpstreamHealthy) {
		t.Fatalf("unhealthy 应能恢复为 healthy")
	}
	if !CanTransitionUpstream(UpstreamDisabled, UpstreamHealthy) {
		t.Fatalf("disabled 应能恢复为 healthy")
	}
}

func TestRateLimitValidate(t *testing.T) {
	valid := &RateLimitRule{Name: "r1", Algorithm: "", Limit: 10, WindowMs: 1000, Status: ""}
	if err := valid.Validate(); err != nil {
		t.Fatalf("合法限流不应报错: %v", err)
	}
	if valid.Algorithm != AlgorithmTokenBucket {
		t.Fatalf("空算法应默认 token_bucket, got %s", valid.Algorithm)
	}
	cases := []struct {
		name string
		r    *RateLimitRule
	}{
		{"空名称", &RateLimitRule{Name: "", Algorithm: "token_bucket", Limit: 1, WindowMs: 1}},
		{"非法算法", &RateLimitRule{Name: "a", Algorithm: "x", Limit: 1, WindowMs: 1}},
		{"零限流", &RateLimitRule{Name: "a", Algorithm: "token_bucket", Limit: 0, WindowMs: 1}},
		{"零窗口", &RateLimitRule{Name: "a", Algorithm: "token_bucket", Limit: 1, WindowMs: 0}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := c.r.Validate(); err == nil {
				t.Fatalf("应校验失败")
			}
		})
	}
}

func TestCredentialValidateAndExpiry(t *testing.T) {
	valid := &Credential{Name: "c1", APIKey: "key", Status: ""}
	if err := valid.Validate(); err != nil {
		t.Fatalf("合法凭证不应报错: %v", err)
	}
	if valid.Status != CredentialActive {
		t.Fatalf("空状态应默认 active, got %s", valid.Status)
	}
	if err := (&Credential{Name: "", APIKey: "k"}).Validate(); err == nil {
		t.Fatalf("空名称应校验失败")
	}
	if err := (&Credential{Name: "a", APIKey: ""}).Validate(); err == nil {
		t.Fatalf("空 APIKey 应校验失败")
	}

	now := time.Now()
	expired := &Credential{Name: "a", APIKey: "k", ExpiresAt: now.Add(-time.Hour)}
	if !expired.IsExpired(now) {
		t.Fatalf("过期凭证应判定为过期")
	}
	future := &Credential{Name: "a", APIKey: "k", ExpiresAt: now.Add(time.Hour)}
	if future.IsExpired(now) {
		t.Fatalf("未过期凭证不应判定为过期")
	}
	never := &Credential{Name: "a", APIKey: "k"}
	if never.IsExpired(now) {
		t.Fatalf("零值过期时间应永不过期")
	}
}

func TestCredentialTransition(t *testing.T) {
	if !CanTransitionCredential(CredentialActive, CredentialRevoked) {
		t.Fatalf("active 应能吊销")
	}
	if !CanTransitionCredential(CredentialRevoked, CredentialActive) {
		t.Fatalf("revoked 应能重新启用")
	}
}

func TestAccessLogValidate(t *testing.T) {
	valid := &AccessLog{Path: "/a", Decision: "", DurationMs: 0}
	if err := valid.Validate(); err != nil {
		t.Fatalf("合法日志不应报错: %v", err)
	}
	if valid.Decision != DecisionAllowed {
		t.Fatalf("空决策应默认 allowed, got %s", valid.Decision)
	}
	if err := (&AccessLog{Path: "", Decision: "allowed"}).Validate(); err == nil {
		t.Fatalf("空路径应校验失败")
	}
	if err := (&AccessLog{Path: "/a", Decision: "x"}).Validate(); err == nil {
		t.Fatalf("非法决策应校验失败")
	}
}

func TestPluginValidate(t *testing.T) {
	valid := &Plugin{Name: "p1", Type: PluginAuth, Enabled: true, Priority: 0}
	if err := valid.Validate(); err != nil {
		t.Fatalf("合法插件不应报错: %v", err)
	}
	cases := []struct {
		name string
		p    *Plugin
	}{
		{"空名称", &Plugin{Name: "", Type: PluginAuth}},
		{"空类型", &Plugin{Name: "a", Type: ""}},
		{"非法类型", &Plugin{Name: "a", Type: "unknown"}},
		{"负优先级", &Plugin{Name: "a", Type: PluginAuth, Priority: -1}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := c.p.Validate(); err == nil {
				t.Fatalf("应校验失败")
			}
		})
	}
}

func TestHealthCheckValidate(t *testing.T) {
	valid := &HealthCheck{UpstreamID: "u1", Path: "", IntervalMs: 1000, TimeoutMs: 500, Threshold: 3, Status: ""}
	if err := valid.Validate(); err != nil {
		t.Fatalf("合法健康检查不应报错: %v", err)
	}
	if valid.Path != "/health" {
		t.Fatalf("空路径应默认 /health, got %s", valid.Path)
	}
	if valid.Status != HealthCheckEnabled {
		t.Fatalf("空状态应默认 enabled, got %s", valid.Status)
	}
	cases := []struct {
		name string
		h    *HealthCheck
	}{
		{"空上游", &HealthCheck{UpstreamID: "", Path: "/h", IntervalMs: 1, TimeoutMs: 1, Threshold: 1}},
		{"路径无斜杠", &HealthCheck{UpstreamID: "u1", Path: "h", IntervalMs: 1, TimeoutMs: 1, Threshold: 1}},
		{"零间隔", &HealthCheck{UpstreamID: "u1", Path: "/h", IntervalMs: 0, TimeoutMs: 1, Threshold: 1}},
		{"零阈值", &HealthCheck{UpstreamID: "u1", Path: "/h", IntervalMs: 1, TimeoutMs: 1, Threshold: 0}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := c.h.Validate(); err == nil {
				t.Fatalf("应校验失败")
			}
		})
	}
}
