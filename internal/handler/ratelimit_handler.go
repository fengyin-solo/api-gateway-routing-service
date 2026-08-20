package handler

import (
	"net/http"

	"apigw/internal/model"
	"apigw/pkg/httpx"
)

func (s *Server) registerRateLimitRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/rate-limits", s.createRateLimit)
	mux.HandleFunc("GET /api/rate-limits", s.listRateLimits)
	mux.HandleFunc("GET /api/rate-limits/{id}", s.getRateLimit)
	mux.HandleFunc("DELETE /api/rate-limits/{id}", s.deleteRateLimit)
	mux.HandleFunc("POST /api/rate-limits/{id}/status", s.setRateLimitStatus)
}

type createRateLimitRequest struct {
	Name      string `json:"name"`
	Algorithm string `json:"algorithm"`
	Limit     int    `json:"limit"`
	Burst     int    `json:"burst"`
	WindowMs  int    `json:"window_ms"`
}

func (s *Server) createRateLimit(w http.ResponseWriter, r *http.Request) {
	var req createRateLimitRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	rule, err := s.svc.CreateRateLimitRule(req.Name, req.Algorithm, req.Limit, req.Burst, req.WindowMs)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, rule)
}

func (s *Server) listRateLimits(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.RateLimitFilter{
		Status:    r.URL.Query().Get("status"),
		Algorithm: r.URL.Query().Get("algorithm"),
	}
	items, total, err := s.svc.ListRateLimitRules(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getRateLimit(w http.ResponseWriter, r *http.Request) {
	rule, err := s.svc.GetRateLimitRule(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, rule)
}

type setRateLimitStatusRequest struct {
	Status string `json:"status"`
}

func (s *Server) setRateLimitStatus(w http.ResponseWriter, r *http.Request) {
	var req setRateLimitStatusRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	rule, err := s.svc.SetRateLimitStatus(r.PathValue("id"), req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, rule)
}

func (s *Server) deleteRateLimit(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteRateLimitRule(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
