package handler_test

import (
	"net/http"
	"testing"
)

func TestUpstreamCRUDIntegration(t *testing.T) {
	srv := newTestHTTPServer()
	defer srv.Close()
	client := srv.Client()

	// 创建
	code, m := doJSON(t, client, http.MethodPost, srv.URL+"/api/upstreams", true, map[string]interface{}{
		"name": "svc-crud", "target": "http://10.0.1.1:8080", "weight": 10, "timeout_ms": 3000, "retries": 1,
	})
	if code != http.StatusCreated {
		t.Fatalf("创建上游应返回 201, got %d", code)
	}
	id := dataMap(t, m)["id"].(string)

	// 重复创建 -> 409
	code, _ = doJSON(t, client, http.MethodPost, srv.URL+"/api/upstreams", true, map[string]interface{}{
		"name": "svc-crud", "target": "http://10.0.1.2:8080", "weight": 10, "timeout_ms": 3000, "retries": 1,
	})
	if code != http.StatusConflict {
		t.Fatalf("重名应返回 409, got %d", code)
	}

	// 查询
	code, _ = doJSON(t, client, http.MethodGet, srv.URL+"/api/upstreams/"+id, true, nil)
	if code != http.StatusOK {
		t.Fatalf("查询应返回 200, got %d", code)
	}

	// 更新
	code, _ = doJSON(t, client, http.MethodPut, srv.URL+"/api/upstreams/"+id, true, map[string]interface{}{
		"target": "http://10.0.1.3:8080", "weight": 20,
	})
	if code != http.StatusOK {
		t.Fatalf("更新应返回 200, got %d", code)
	}

	// 变更状态
	code, _ = doJSON(t, client, http.MethodPost, srv.URL+"/api/upstreams/"+id+"/status", true, map[string]interface{}{"status": "disabled"})
	if code != http.StatusOK {
		t.Fatalf("变更状态应返回 200, got %d", code)
	}

	// 删除
	code, _ = doJSON(t, client, http.MethodDelete, srv.URL+"/api/upstreams/"+id, true, nil)
	if code != http.StatusNoContent {
		t.Fatalf("删除应返回 204, got %d", code)
	}
}

func TestCredentialCRUDIntegration(t *testing.T) {
	srv := newTestHTTPServer()
	defer srv.Close()
	client := srv.Client()

	code, m := doJSON(t, client, http.MethodPost, srv.URL+"/api/credentials", true, map[string]interface{}{
		"name": "cred-1", "api_key": "ak-1", "roles": "admin",
	})
	if code != http.StatusCreated {
		t.Fatalf("创建凭证应返回 201, got %d", code)
	}
	id := dataMap(t, m)["id"].(string)

	code, _ = doJSON(t, client, http.MethodPost, srv.URL+"/api/credentials/"+id+"/revoke", true, nil)
	if code != http.StatusOK {
		t.Fatalf("吊销应返回 200, got %d", code)
	}
	code, _ = doJSON(t, client, http.MethodPost, srv.URL+"/api/credentials/"+id+"/activate", true, nil)
	if code != http.StatusOK {
		t.Fatalf("启用应返回 200, got %d", code)
	}
	code, _ = doJSON(t, client, http.MethodDelete, srv.URL+"/api/credentials/"+id, true, nil)
	if code != http.StatusNoContent {
		t.Fatalf("删除应返回 204, got %d", code)
	}
}

func TestRateLimitCRUDIntegration(t *testing.T) {
	srv := newTestHTTPServer()
	defer srv.Close()
	client := srv.Client()

	code, m := doJSON(t, client, http.MethodPost, srv.URL+"/api/rate-limits", true, map[string]interface{}{
		"name": "rl-1", "algorithm": "sliding_window", "limit": 10, "burst": 20, "window_ms": 1000,
	})
	if code != http.StatusCreated {
		t.Fatalf("创建限流应返回 201, got %d", code)
	}
	id := dataMap(t, m)["id"].(string)

	code, _ = doJSON(t, client, http.MethodPost, srv.URL+"/api/rate-limits/"+id+"/status", true, map[string]interface{}{"status": "disabled"})
	if code != http.StatusOK {
		t.Fatalf("停用应返回 200, got %d", code)
	}
	code, _ = doJSON(t, client, http.MethodDelete, srv.URL+"/api/rate-limits/"+id, true, nil)
	if code != http.StatusNoContent {
		t.Fatalf("删除应返回 204, got %d", code)
	}
}

func TestPluginCRUDIntegration(t *testing.T) {
	srv := newTestHTTPServer()
	defer srv.Close()
	client := srv.Client()

	code, m := doJSON(t, client, http.MethodPost, srv.URL+"/api/plugins", true, map[string]interface{}{
		"name": "plugin-1", "type": "transform", "config": `{"a":1}`, "enabled": true, "priority": 5,
	})
	if code != http.StatusCreated {
		t.Fatalf("创建插件应返回 201, got %d", code)
	}
	id := dataMap(t, m)["id"].(string)

	code, _ = doJSON(t, client, http.MethodPut, srv.URL+"/api/plugins/"+id, true, map[string]interface{}{
		"config": `{"a":2}`, "enabled": false,
	})
	if code != http.StatusOK {
		t.Fatalf("更新插件应返回 200, got %d", code)
	}
	code, _ = doJSON(t, client, http.MethodDelete, srv.URL+"/api/plugins/"+id, true, nil)
	if code != http.StatusNoContent {
		t.Fatalf("删除插件应返回 204, got %d", code)
	}
}

func TestRouteCRUDIntegration(t *testing.T) {
	srv := newTestHTTPServer()
	defer srv.Close()
	client := srv.Client()

	_, um := doJSON(t, client, http.MethodPost, srv.URL+"/api/upstreams", true, map[string]interface{}{
		"name": "svc-route", "target": "http://10.0.2.1:8080", "weight": 10, "timeout_ms": 3000, "retries": 1,
	})
	uID := dataMap(t, um)["id"].(string)

	code, m := doJSON(t, client, http.MethodPost, srv.URL+"/api/routes", true, map[string]interface{}{
		"path": "/api/crud", "method": "GET", "upstream_id": uID, "enabled": true, "priority": 3,
	})
	if code != http.StatusCreated {
		t.Fatalf("创建路由应返回 201, got %d", code)
	}
	id := dataMap(t, m)["id"].(string)

	// 外键校验：引用不存在的上游
	code, _ = doJSON(t, client, http.MethodPost, srv.URL+"/api/routes", true, map[string]interface{}{
		"path": "/api/bad", "method": "GET", "upstream_id": "no-such", "enabled": true,
	})
	if code != http.StatusNotFound {
		t.Fatalf("外键缺失应返回 404, got %d", code)
	}

	code, _ = doJSON(t, client, http.MethodPut, srv.URL+"/api/routes/"+id, true, map[string]interface{}{
		"enabled": false, "priority": 9,
	})
	if code != http.StatusOK {
		t.Fatalf("更新路由应返回 200, got %d", code)
	}
	code, _ = doJSON(t, client, http.MethodDelete, srv.URL+"/api/routes/"+id, true, nil)
	if code != http.StatusNoContent {
		t.Fatalf("删除路由应返回 204, got %d", code)
	}
}

func TestHealthCheckAndCircuitBreakerIntegration(t *testing.T) {
	srv := newTestHTTPServer()
	defer srv.Close()
	client := srv.Client()

	_, um := doJSON(t, client, http.MethodPost, srv.URL+"/api/upstreams", true, map[string]interface{}{
		"name": "svc-hc", "target": "http://10.0.3.1:8080", "weight": 10, "timeout_ms": 3000, "retries": 1,
	})
	uID := dataMap(t, um)["id"].(string)

	code, hm := doJSON(t, client, http.MethodPost, srv.URL+"/api/health-checks", true, map[string]interface{}{
		"upstream_id": uID, "path": "/health", "interval_ms": 1000, "timeout_ms": 500, "threshold": 2,
	})
	if code != http.StatusCreated {
		t.Fatalf("创建健康检查应返回 201, got %d", code)
	}
	hID := dataMap(t, hm)["id"].(string)

	code, _ = doJSON(t, client, http.MethodPost, srv.URL+"/api/health-checks/"+hID+"/run", true, map[string]interface{}{"up": true})
	if code != http.StatusOK {
		t.Fatalf("执行健康检查应返回 200, got %d", code)
	}

	code, cm := doJSON(t, client, http.MethodPost, srv.URL+"/api/circuit-breakers", true, map[string]interface{}{
		"name": "cb-hc", "upstream_id": uID, "failure_threshold": 2, "success_threshold": 2, "open_timeout_ms": 60000,
	})
	if code != http.StatusCreated {
		t.Fatalf("创建熔断器应返回 201, got %d", code)
	}
	cbID := dataMap(t, cm)["id"].(string)

	code, _ = doJSON(t, client, http.MethodGet, srv.URL+"/api/circuit-breakers?upstream_id="+uID, true, nil)
	if code != http.StatusOK {
		t.Fatalf("按上游查询熔断器应返回 200, got %d", code)
	}
	_ = cbID
}

func TestRequestIDHeader(t *testing.T) {
	srv := newTestHTTPServer()
	defer srv.Close()
	client := srv.Client()

	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/routes", nil)
	req.Header.Set("X-Admin-Token", adminToken)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("请求失败: %v", err)
	}
	defer resp.Body.Close()
	if resp.Header.Get("X-Request-ID") == "" {
		t.Fatalf("应返回 X-Request-ID 响应头")
	}
}
