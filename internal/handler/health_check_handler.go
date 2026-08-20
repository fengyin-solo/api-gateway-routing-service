package handler

import (
	"net/http"

	"apigw/internal/model"
	"apigw/pkg/httpx"
)

func (s *Server) registerHealthCheckRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/health-checks", s.createHealthCheck)
	mux.HandleFunc("GET /api/health-checks", s.listHealthChecks)
	mux.HandleFunc("GET /api/health-checks/{id}", s.getHealthCheck)
	mux.HandleFunc("DELETE /api/health-checks/{id}", s.deleteHealthCheck)
	mux.HandleFunc("POST /api/health-checks/{id}/run", s.runHealthCheck)
}

type createHealthCheckRequest struct {
	UpstreamID string `json:"upstream_id"`
	Path       string `json:"path"`
	IntervalMs int    `json:"interval_ms"`
	TimeoutMs  int    `json:"timeout_ms"`
	Threshold  int    `json:"threshold"`
}

func (s *Server) createHealthCheck(w http.ResponseWriter, r *http.Request) {
	var req createHealthCheckRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	h, err := s.svc.CreateHealthCheck(req.UpstreamID, req.Path, req.IntervalMs, req.TimeoutMs, req.Threshold)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, h)
}

func (s *Server) listHealthChecks(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.HealthCheckFilter{
		UpstreamID: r.URL.Query().Get("upstream_id"),
		Status:     r.URL.Query().Get("status"),
		LastResult: r.URL.Query().Get("last_result"),
	}
	items, total, err := s.svc.ListHealthChecks(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getHealthCheck(w http.ResponseWriter, r *http.Request) {
	h, err := s.svc.GetHealthCheck(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, h)
}

func (s *Server) deleteHealthCheck(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteHealthCheck(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type runHealthCheckRequest struct {
	Up bool `json:"up"`
}

func (s *Server) runHealthCheck(w http.ResponseWriter, r *http.Request) {
	var req runHealthCheckRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	h, err := s.svc.RunHealthCheck(r.PathValue("id"), req.Up)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, h)
}
