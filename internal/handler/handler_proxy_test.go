package handler_test

import (
	"net/http"
	"testing"
)

func TestProxyWildcardAndPriority(t *testing.T) {
	srv := newTestHTTPServer()
	defer srv.Close()
	client := srv.Client()

	_, um := doJSON(t, client, http.MethodPost, srv.URL+"/api/upstreams", true, map[string]interface{}{
		"name": "svc-p1", "target": "http://10.1.1.1:8080", "weight": 10, "timeout_ms": 3000, "retries": 1,
	})
	u1 := dataMap(t, um)["id"].(string)
	_, um2 := doJSON(t, client, http.MethodPost, srv.URL+"/api/upstreams", true, map[string]interface{}{
		"name": "svc-p2", "target": "http://10.1.1.2:8080", "weight": 10, "timeout_ms": 3000, "retries": 1,
	})
	u2 := dataMap(t, um2)["id"].(string)

	// 通配低优先级
	_, _ = doJSON(t, client, http.MethodPost, srv.URL+"/api/routes", true, map[string]interface{}{
		"path": "/api/*", "method": "ANY", "upstream_id": u1, "enabled": true, "priority": 0,
	})
	// 精确高优先级
	_, _ = doJSON(t, client, http.MethodPost, srv.URL+"/api/routes", true, map[string]interface{}{
		"path": "/api/special", "method": "ANY", "upstream_id": u2, "enabled": true, "priority": 10,
	})

	// 精确命中高优先级
	_, resm := doJSON(t, client, http.MethodPost, srv.URL+"/api/gateway/request", false, map[string]interface{}{
		"method": "GET", "path": "/api/special",
	})
	if dataMap(t, resm)["upstream_id"].(string) != u2 {
		t.Fatalf("高优先级路由应命中 svc-p2: %v", resm)
	}

	// 通配兜底
	_, resm = doJSON(t, client, http.MethodPost, srv.URL+"/api/gateway/request", false, map[string]interface{}{
		"method": "GET", "path": "/api/other",
	})
	if dataMap(t, resm)["upstream_id"].(string) != u1 {
		t.Fatalf("通配路由应命中 svc-p1: %v", resm)
	}
}

func TestProxyDisabledRouteSkipped(t *testing.T) {
	srv := newTestHTTPServer()
	defer srv.Close()
	client := srv.Client()

	_, um := doJSON(t, client, http.MethodPost, srv.URL+"/api/upstreams", true, map[string]interface{}{
		"name": "svc-d1", "target": "http://10.2.1.1:8080", "weight": 10, "timeout_ms": 3000, "retries": 1,
	})
	uID := dataMap(t, um)["id"].(string)

	// 禁用路由
	_, _ = doJSON(t, client, http.MethodPost, srv.URL+"/api/routes", true, map[string]interface{}{
		"path": "/api/disabled", "method": "GET", "upstream_id": uID, "enabled": false,
	})
	code, _ := doJSON(t, client, http.MethodPost, srv.URL+"/api/gateway/request", false, map[string]interface{}{
		"method": "GET", "path": "/api/disabled",
	})
	if code != http.StatusNotFound {
		t.Fatalf("禁用路由不应命中, 应 404, got %d", code)
	}
}

func TestProxyAuthAndRateLimitCombined(t *testing.T) {
	srv := newTestHTTPServer()
	defer srv.Close()
	client := srv.Client()

	_, um := doJSON(t, client, http.MethodPost, srv.URL+"/api/upstreams", true, map[string]interface{}{
		"name": "svc-ar", "target": "http://10.3.1.1:8080", "weight": 10, "timeout_ms": 3000, "retries": 1,
	})
	uID := dataMap(t, um)["id"].(string)
	_, lm := doJSON(t, client, http.MethodPost, srv.URL+"/api/rate-limits", true, map[string]interface{}{
		"name": "rl-ar", "algorithm": "token_bucket", "limit": 2, "burst": 2, "window_ms": 60000,
	})
	rlID := dataMap(t, lm)["id"].(string)
	_, _ = doJSON(t, client, http.MethodPost, srv.URL+"/api/credentials", true, map[string]interface{}{
		"name": "cred-ar", "api_key": "ak-ar",
	})
	_, _ = doJSON(t, client, http.MethodPost, srv.URL+"/api/routes", true, map[string]interface{}{
		"path": "/api/ar", "method": "GET", "upstream_id": uID, "rate_limit_id": rlID, "auth_required": true, "enabled": true,
	})

	// 无凭证 -> 401
	code, _ := doJSON(t, client, http.MethodPost, srv.URL+"/api/gateway/request", false, map[string]interface{}{
		"method": "GET", "path": "/api/ar",
	})
	if code != http.StatusUnauthorized {
		t.Fatalf("无凭证应 401, got %d", code)
	}

	// 有凭证 -> 200（限流 2 次）
	for i := 0; i < 2; i++ {
		code, _ = doJSON(t, client, http.MethodPost, srv.URL+"/api/gateway/request", false, map[string]interface{}{
			"method": "GET", "path": "/api/ar", "api_key": "ak-ar",
		})
		if code != http.StatusOK {
			t.Fatalf("第 %d 次应 200, got %d", i+1, code)
		}
	}
	// 第三次 -> 429
	code, _ = doJSON(t, client, http.MethodPost, srv.URL+"/api/gateway/request", false, map[string]interface{}{
		"method": "GET", "path": "/api/ar", "api_key": "ak-ar",
	})
	if code != http.StatusTooManyRequests {
		t.Fatalf("第三次应 429, got %d", code)
	}
}

func TestProxyUnhealthyUpstreamStillServes(t *testing.T) {
	srv := newTestHTTPServer()
	defer srv.Close()
	client := srv.Client()

	_, um := doJSON(t, client, http.MethodPost, srv.URL+"/api/upstreams", true, map[string]interface{}{
		"name": "svc-uh", "target": "http://10.4.1.1:8080", "weight": 10, "timeout_ms": 3000, "retries": 1,
	})
	uID := dataMap(t, um)["id"].(string)
	_, _ = doJSON(t, client, http.MethodPost, srv.URL+"/api/routes", true, map[string]interface{}{
		"path": "/api/uh", "method": "GET", "upstream_id": uID, "enabled": true,
	})
	// 标记不健康（但未禁用），仍应放行
	_, _ = doJSON(t, client, http.MethodPost, srv.URL+"/api/upstreams/"+uID+"/status", true, map[string]interface{}{"status": "unhealthy"})
	code, _ := doJSON(t, client, http.MethodPost, srv.URL+"/api/gateway/request", false, map[string]interface{}{
		"method": "GET", "path": "/api/uh",
	})
	if code != http.StatusOK {
		t.Fatalf("不健康但未禁用上游应放行, got %d", code)
	}
}
