package handler

import (
	"net/http"

	"apigw/internal/model"
	"apigw/pkg/httpx"
)

func (s *Server) registerCircuitBreakerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/circuit-breakers", s.createCircuitBreaker)
	mux.HandleFunc("GET /api/circuit-breakers", s.listCircuitBreakers)
	mux.HandleFunc("GET /api/circuit-breakers/{id}", s.getCircuitBreaker)
	mux.HandleFunc("DELETE /api/circuit-breakers/{id}", s.deleteCircuitBreaker)
	mux.HandleFunc("POST /api/circuit-breakers/{id}/record", s.recordCircuitResult)
}

type createCircuitBreakerRequest struct {
	Name             string `json:"name"`
	UpstreamID       string `json:"upstream_id"`
	FailureThreshold int    `json:"failure_threshold"`
	SuccessThreshold int    `json:"success_threshold"`
	OpenTimeoutMs    int    `json:"open_timeout_ms"`
}

func (s *Server) createCircuitBreaker(w http.ResponseWriter, r *http.Request) {
	var req createCircuitBreakerRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.CreateCircuitBreaker(req.Name, req.UpstreamID, req.FailureThreshold, req.SuccessThreshold, req.OpenTimeoutMs)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) listCircuitBreakers(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.CircuitBreakerFilter{
		UpstreamID: r.URL.Query().Get("upstream_id"),
		State:      r.URL.Query().Get("state"),
	}
	items, total, err := s.svc.ListCircuitBreakers(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getCircuitBreaker(w http.ResponseWriter, r *http.Request) {
	c, err := s.svc.GetCircuitBreaker(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) deleteCircuitBreaker(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteCircuitBreaker(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type recordCircuitResultRequest struct {
	OK bool `json:"ok"`
}

func (s *Server) recordCircuitResult(w http.ResponseWriter, r *http.Request) {
	var req recordCircuitResultRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.RecordCircuitResultByID(r.PathValue("id"), req.OK)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}
