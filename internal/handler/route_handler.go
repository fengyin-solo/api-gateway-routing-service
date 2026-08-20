package handler

import (
	"net/http"
	"strconv"

	"apigw/internal/model"
	"apigw/pkg/httpx"
)

func (s *Server) registerRouteRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/routes", s.createRoute)
	mux.HandleFunc("GET /api/routes", s.listRoutes)
	mux.HandleFunc("GET /api/routes/{id}", s.getRoute)
	mux.HandleFunc("PUT /api/routes/{id}", s.updateRoute)
	mux.HandleFunc("DELETE /api/routes/{id}", s.deleteRoute)
}

type createRouteRequest struct {
	Path         string `json:"path"`
	Method       string `json:"method"`
	UpstreamID   string `json:"upstream_id"`
	RateLimitID  string `json:"rate_limit_id"`
	AuthRequired bool   `json:"auth_required"`
	Enabled      bool   `json:"enabled"`
	Priority     int    `json:"priority"`
	Description  string `json:"description"`
}

func (s *Server) createRoute(w http.ResponseWriter, r *http.Request) {
	var req createRouteRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	route, err := s.svc.CreateRoute(req.Path, req.Method, req.UpstreamID, req.RateLimitID, req.AuthRequired, req.Enabled, req.Priority, req.Description)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, route)
}

func (s *Server) listRoutes(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.RouteFilter{
		Method:     r.URL.Query().Get("method"),
		UpstreamID: r.URL.Query().Get("upstream_id"),
		Keyword:    r.URL.Query().Get("keyword"),
	}
	if v := r.URL.Query().Get("enabled"); v != "" {
		b, err := strconv.ParseBool(v)
		if err == nil {
			filter.Enabled = &b
		}
	}
	items, total, err := s.svc.ListRoutes(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getRoute(w http.ResponseWriter, r *http.Request) {
	route, err := s.svc.GetRoute(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, route)
}

type updateRouteRequest struct {
	UpstreamID   string `json:"upstream_id"`
	RateLimitID  string `json:"rate_limit_id"`
	Description  string `json:"description"`
	AuthRequired *bool  `json:"auth_required"`
	Enabled      *bool  `json:"enabled"`
	Priority     *int   `json:"priority"`
}

func (s *Server) updateRoute(w http.ResponseWriter, r *http.Request) {
	var req updateRouteRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	route, err := s.svc.UpdateRoute(r.PathValue("id"), req.UpstreamID, req.RateLimitID, req.Description, req.AuthRequired, req.Enabled, req.Priority)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, route)
}

func (s *Server) deleteRoute(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteRoute(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
