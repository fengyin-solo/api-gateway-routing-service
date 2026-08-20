package handler

import (
	"net/http"
	"strconv"
	"time"

	"apigw/internal/model"
	"apigw/pkg/httpx"
)

func (s *Server) registerAccessLogRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/access-logs", s.listAccessLogs)
	mux.HandleFunc("GET /api/access-logs/{id}", s.getAccessLog)
	mux.HandleFunc("DELETE /api/access-logs/{id}", s.deleteAccessLog)
	mux.HandleFunc("POST /api/access-logs/cleanup", s.cleanupAccessLogs)
}

func (s *Server) listAccessLogs(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.AccessLogFilter{
		RouteID:  r.URL.Query().Get("route_id"),
		Method:   r.URL.Query().Get("method"),
		Decision: r.URL.Query().Get("decision"),
		Path:     r.URL.Query().Get("path"),
	}
	if v := r.URL.Query().Get("status_code"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			filter.StatusCode = n
		}
	}
	items, total, err := s.svc.ListAccessLogs(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getAccessLog(w http.ResponseWriter, r *http.Request) {
	l, err := s.svc.GetAccessLog(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, l)
}

func (s *Server) deleteAccessLog(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteAccessLog(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type cleanupAccessLogsRequest struct {
	Before string `json:"before"`
}

func (s *Server) cleanupAccessLogs(w http.ResponseWriter, r *http.Request) {
	var req cleanupAccessLogsRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	before, err := time.Parse(time.RFC3339, req.Before)
	if err != nil {
		httpx.BadRequest(w, "时间格式应为 RFC3339")
		return
	}
	res, err := s.svc.CleanupAccessLogs(before)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, res)
}
