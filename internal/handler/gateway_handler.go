package handler

import (
	"net/http"

	"apigw/internal/service"
	"apigw/pkg/httpx"
)

func (s *Server) registerGatewayProxyRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/gateway/request", s.proxyRequest)
}

func (s *Server) registerGatewayAdminRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/gateway/export", s.exportSnapshot)
	mux.HandleFunc("POST /api/gateway/import", s.importSnapshot)
	mux.HandleFunc("POST /api/gateway/match", s.matchRoute)
	mux.HandleFunc("GET /api/gateway/validate", s.validateConfig)
}

func (s *Server) validateConfig(w http.ResponseWriter, r *http.Request) {
	report, err := s.svc.ValidateConfig()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, report)
}

type matchRouteRequest struct {
	Method string `json:"method"`
	Path   string `json:"path"`
}

func (s *Server) matchRoute(w http.ResponseWriter, r *http.Request) {
	var req matchRouteRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	route := s.svc.PreviewRoute(req.Method, req.Path)
	if route == nil {
		httpx.NotFound(w, "未匹配到路由")
		return
	}
	httpx.OK(w, route)
}

type proxyRequestRequest struct {
	Method   string `json:"method"`
	Path     string `json:"path"`
	APIKey   string `json:"api_key"`
	ClientIP string `json:"client_ip"`
}

func (s *Server) proxyRequest(w http.ResponseWriter, r *http.Request) {
	var req proxyRequestRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	result, err := s.svc.Proxy(service.ProxyRequest{
		Method:   req.Method,
		Path:     req.Path,
		APIKey:   req.APIKey,
		ClientIP: req.ClientIP,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	if result.StatusCode >= 400 {
		httpx.JSON(w, result.StatusCode, result.StatusCode, result.Reason, result)
		return
	}
	httpx.OK(w, result)
}

func (s *Server) exportSnapshot(w http.ResponseWriter, r *http.Request) {
	snap, err := s.svc.ExportSnapshot()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, snap)
}

func (s *Server) importSnapshot(w http.ResponseWriter, r *http.Request) {
	var snap service.GatewaySnapshot
	if err := httpx.Decode(r, &snap); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	res, err := s.svc.ImportSnapshot(&snap)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, res)
}
