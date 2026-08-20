package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"apigw/internal/app"
	"apigw/internal/config"
	"apigw/pkg/logger"
)

const adminToken = "test-token"

func newTestHTTPServer() *httptest.Server {
	cfg := &config.Config{MaxPageSize: 100, AdminToken: adminToken, DefaultTimeout: 3000}
	log := logger.NewLevel(logger.LevelError)
	a, err := app.New(cfg, log)
	if err != nil {
		panic(err)
	}
	return httptest.NewServer(a.Routes())
}

func doJSON(t *testing.T, client *http.Client, method, url string, admin bool, body interface{}) (int, map[string]interface{}) {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("编码请求体失败: %v", err)
		}
	}
	req, err := http.NewRequest(method, url, &buf)
	if err != nil {
		t.Fatalf("构造请求失败: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if admin {
		req.Header.Set("X-Admin-Token", adminToken)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("请求失败: %v", err)
	}
	defer resp.Body.Close()
	var m map[string]interface{}
	if resp.StatusCode != http.StatusNoContent {
		if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
			t.Fatalf("解析响应失败: %v", err)
		}
	}
	return resp.StatusCode, m
}

func dataMap(t *testing.T, m map[string]interface{}) map[string]interface{} {
	t.Helper()
	d, ok := m["data"].(map[string]interface{})
	if !ok {
		t.Fatalf("data 字段不是对象: %v", m)
	}
	return d
}

func TestAdminAuthRequired(t *testing.T) {
	srv := newTestHTTPServer()
	defer srv.Close()
	client := srv.Client()

	code, _ := doJSON(t, client, http.MethodGet, srv.URL+"/api/routes", false, nil)
	if code != http.StatusUnauthorized {
		t.Fatalf("缺少管理令牌应返回 401, got %d", code)
	}
	code, _ = doJSON(t, client, http.MethodGet, srv.URL+"/api/routes", true, nil)
	if code != http.StatusOK {
		t.Fatalf("带管理令牌应返回 200, got %d", code)
	}
}

func TestGatewayProxyIsPublic(t *testing.T) {
	srv := newTestHTTPServer()
	defer srv.Close()
	client := srv.Client()

	// 代理端点无需管理令牌，直接返回 404（未配置路由）
	code, _ := doJSON(t, client, http.MethodPost, srv.URL+"/api/gateway/request", false, map[string]interface{}{
		"method": "GET", "path": "/api/nothing",
	})
	if code != http.StatusNotFound {
		t.Fatalf("未匹配路由应返回 404, got %d", code)
	}
}

func TestFullGatewayFlow(t *testing.T) {
	srv := newTestHTTPServer()
	defer srv.Close()
	client := srv.Client()

	// 创建上游
	_, um := doJSON(t, client, http.MethodPost, srv.URL+"/api/upstreams", true, map[string]interface{}{
		"name": "svc-a", "target": "http://10.0.0.1:8080", "weight": 10, "timeout_ms": 3000, "retries": 2,
	})
	uID := dataMap(t, um)["id"].(string)

	// 创建凭证
	_, cm := doJSON(t, client, http.MethodPost, srv.URL+"/api/credentials", true, map[string]interface{}{
		"name": "client-a", "api_key": "client-key-1",
	})
	_ = dataMap(t, cm)

	// 创建需鉴权路由
	_, rm := doJSON(t, client, http.MethodPost, srv.URL+"/api/routes", true, map[string]interface{}{
		"path": "/api/users", "method": "GET", "upstream_id": uID, "auth_required": true, "enabled": true, "priority": 1,
	})
	rID := dataMap(t, rm)["id"].(string)

	// 无 APIKey 代理 -> 401
	code, _ := doJSON(t, client, http.MethodPost, srv.URL+"/api/gateway/request", false, map[string]interface{}{
		"method": "GET", "path": "/api/users",
	})
	if code != http.StatusUnauthorized {
		t.Fatalf("缺少 APIKey 应返回 401, got %d", code)
	}

	// 有效 APIKey -> 200
	code, resm := doJSON(t, client, http.MethodPost, srv.URL+"/api/gateway/request", false, map[string]interface{}{
		"method": "GET", "path": "/api/users", "api_key": "client-key-1",
	})
	if code != http.StatusOK {
		t.Fatalf("有效凭证应放行, got %d: %v", code, resm)
	}
	allowed := dataMap(t, resm)
	if allowed["allowed"].(bool) != true {
		t.Fatalf("应允许访问: %v", allowed)
	}

	// 查询访问日志
	code, _ = doJSON(t, client, http.MethodGet, srv.URL+"/api/access-logs?route_id="+rID, true, nil)
	if code != http.StatusOK {
		t.Fatalf("查询访问日志应返回 200, got %d", code)
	}
}

func TestGatewayRateLimitFlow(t *testing.T) {
	srv := newTestHTTPServer()
	defer srv.Close()
	client := srv.Client()

	_, um := doJSON(t, client, http.MethodPost, srv.URL+"/api/upstreams", true, map[string]interface{}{
		"name": "svc-b", "target": "http://10.0.0.2:8080", "weight": 10, "timeout_ms": 3000, "retries": 1,
	})
	uID := dataMap(t, um)["id"].(string)
	_, lm := doJSON(t, client, http.MethodPost, srv.URL+"/api/rate-limits", true, map[string]interface{}{
		"name": "limit-1", "algorithm": "token_bucket", "limit": 1, "burst": 1, "window_ms": 60000,
	})
	rlID := dataMap(t, lm)["id"].(string)
	_, _ = doJSON(t, client, http.MethodPost, srv.URL+"/api/routes", true, map[string]interface{}{
		"path": "/api/limited", "method": "GET", "upstream_id": uID, "rate_limit_id": rlID, "enabled": true,
	})

	req := map[string]interface{}{"method": "GET", "path": "/api/limited"}
	code, _ := doJSON(t, client, http.MethodPost, srv.URL+"/api/gateway/request", false, req)
	if code != http.StatusOK {
		t.Fatalf("第一次应放行, got %d", code)
	}
	code, _ = doJSON(t, client, http.MethodPost, srv.URL+"/api/gateway/request", false, req)
	if code != http.StatusTooManyRequests {
		t.Fatalf("第二次应限流 429, got %d", code)
	}
}

func TestImportExportEndpoints(t *testing.T) {
	srv := newTestHTTPServer()
	defer srv.Close()
	client := srv.Client()

	_, um := doJSON(t, client, http.MethodPost, srv.URL+"/api/upstreams", true, map[string]interface{}{
		"name": "svc-c", "target": "http://10.0.0.3:8080", "weight": 10, "timeout_ms": 3000, "retries": 1,
	})
	_ = dataMap(t, um)

	// 导出
	code, em := doJSON(t, client, http.MethodGet, srv.URL+"/api/gateway/export", true, nil)
	if code != http.StatusOK {
		t.Fatalf("导出应返回 200, got %d", code)
	}
	snap := dataMap(t, em)

	// 导入到同一实例（应冲突计入 failed）
	code, _ = doJSON(t, client, http.MethodPost, srv.URL+"/api/gateway/import", true, snap)
	if code != http.StatusOK {
		t.Fatalf("导入应返回 200, got %d", code)
	}
}

func TestHealthCheckFlow(t *testing.T) {
	srv := newTestHTTPServer()
	defer srv.Close()
	client := srv.Client()

	_, um := doJSON(t, client, http.MethodPost, srv.URL+"/api/upstreams", true, map[string]interface{}{
		"name": "svc-d", "target": "http://10.0.0.4:8080", "weight": 10, "timeout_ms": 3000, "retries": 1,
	})
	uID := dataMap(t, um)["id"].(string)
	_, hm := doJSON(t, client, http.MethodPost, srv.URL+"/api/health-checks", true, map[string]interface{}{
		"upstream_id": uID, "path": "/health", "interval_ms": 1000, "timeout_ms": 500, "threshold": 2,
	})
	hID := dataMap(t, hm)["id"].(string)

	// 连续失败 2 次
	for i := 0; i < 2; i++ {
		code, _ := doJSON(t, client, http.MethodPost, srv.URL+"/api/health-checks/"+hID+"/run", true, map[string]interface{}{"up": false})
		if code != http.StatusOK {
			t.Fatalf("执行健康检查应返回 200, got %d", code)
		}
	}
	// 上游应变不健康
	_, resm := doJSON(t, client, http.MethodGet, srv.URL+"/api/upstreams/"+uID, true, nil)
	up := dataMap(t, resm)
	if up["status"].(string) != "unhealthy" {
		t.Fatalf("上游应不健康, got %v", up["status"])
	}
}

func TestStatsEndpoints(t *testing.T) {
	srv := newTestHTTPServer()
	defer srv.Close()
	client := srv.Client()

	paths := []string{"/api/stats/route-hits", "/api/stats/upstreams", "/api/stats/access-logs", "/api/stats/latency", "/api/stats/top-paths"}
	for _, p := range paths {
		code, _ := doJSON(t, client, http.MethodGet, srv.URL+p, true, nil)
		if code != http.StatusOK {
			t.Fatalf("%s 应返回 200, got %d", p, code)
		}
	}
}

func TestCircuitBreakerFlow(t *testing.T) {
	srv := newTestHTTPServer()
	defer srv.Close()
	client := srv.Client()

	_, um := doJSON(t, client, http.MethodPost, srv.URL+"/api/upstreams", true, map[string]interface{}{
		"name": "svc-cb", "target": "http://10.0.0.9:8080", "weight": 10, "timeout_ms": 3000, "retries": 1,
	})
	uID := dataMap(t, um)["id"].(string)
	_, cm := doJSON(t, client, http.MethodPost, srv.URL+"/api/circuit-breakers", true, map[string]interface{}{
		"name": "cb-1", "upstream_id": uID, "failure_threshold": 1, "success_threshold": 2, "open_timeout_ms": 60000,
	})
	cbID := dataMap(t, cm)["id"].(string)

	// 记录失败打开熔断
	code, _ := doJSON(t, client, http.MethodPost, srv.URL+"/api/circuit-breakers/"+cbID+"/record", true, map[string]interface{}{"ok": false})
	if code != http.StatusOK {
		t.Fatalf("记录熔断结果应返回 200, got %d", code)
	}
	_, gm := doJSON(t, client, http.MethodGet, srv.URL+"/api/circuit-breakers/"+cbID, true, nil)
	cb := dataMap(t, gm)
	if cb["state"].(string) != "open" {
		t.Fatalf("熔断器应打开, got %v", cb["state"])
	}
}

func TestMatchAndValidateEndpoints(t *testing.T) {
	srv := newTestHTTPServer()
	defer srv.Close()
	client := srv.Client()

	_, um := doJSON(t, client, http.MethodPost, srv.URL+"/api/upstreams", true, map[string]interface{}{
		"name": "svc-m", "target": "http://10.0.0.8:8080", "weight": 10, "timeout_ms": 3000, "retries": 1,
	})
	uID := dataMap(t, um)["id"].(string)
	_, _ = doJSON(t, client, http.MethodPost, srv.URL+"/api/routes", true, map[string]interface{}{
		"path": "/api/m", "method": "GET", "upstream_id": uID, "enabled": true,
	})

	code, _ := doJSON(t, client, http.MethodPost, srv.URL+"/api/gateway/match", true, map[string]interface{}{
		"method": "GET", "path": "/api/m",
	})
	if code != http.StatusOK {
		t.Fatalf("路由预览应返回 200, got %d", code)
	}
	code, _ = doJSON(t, client, http.MethodGet, srv.URL+"/api/gateway/validate", true, nil)
	if code != http.StatusOK {
		t.Fatalf("配置校验应返回 200, got %d", code)
	}
}

func TestCleanupAccessLogsEndpoint(t *testing.T) {
	srv := newTestHTTPServer()
	defer srv.Close()
	client := srv.Client()

	_, um := doJSON(t, client, http.MethodPost, srv.URL+"/api/upstreams", true, map[string]interface{}{
		"name": "svc-cl", "target": "http://10.0.0.7:8080", "weight": 10, "timeout_ms": 3000, "retries": 1,
	})
	uID := dataMap(t, um)["id"].(string)
	_, _ = doJSON(t, client, http.MethodPost, srv.URL+"/api/routes", true, map[string]interface{}{
		"path": "/api/cl", "method": "GET", "upstream_id": uID, "enabled": true,
	})
	// 产生日志
	_, _ = doJSON(t, client, http.MethodPost, srv.URL+"/api/gateway/request", false, map[string]interface{}{"method": "GET", "path": "/api/cl"})

	code, _ := doJSON(t, client, http.MethodPost, srv.URL+"/api/access-logs/cleanup", true, map[string]interface{}{
		"before": "2099-01-01T00:00:00Z",
	})
	if code != http.StatusOK {
		t.Fatalf("日志清理应返回 200, got %d", code)
	}
}
