package handler

import (
	"net/http"

	"apigw/internal/model"
	"apigw/pkg/httpx"
)

func (s *Server) registerUpstreamRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/upstreams", s.createUpstream)
	mux.HandleFunc("GET /api/upstreams", s.listUpstreams)
	mux.HandleFunc("GET /api/upstreams/{id}", s.getUpstream)
	mux.HandleFunc("PUT /api/upstreams/{id}", s.updateUpstream)
	mux.HandleFunc("DELETE /api/upstreams/{id}", s.deleteUpstream)
	mux.HandleFunc("POST /api/upstreams/{id}/status", s.setUpstreamStatus)
}

type createUpstreamRequest struct {
	Name      string `json:"name"`
	Target    string `json:"target"`
	Weight    int    `json:"weight"`
	TimeoutMs int    `json:"timeout_ms"`
	Retries   int    `json:"retries"`
}

func (s *Server) createUpstream(w http.ResponseWriter, r *http.Request) {
	var req createUpstreamRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	u, err := s.svc.CreateUpstream(req.Name, req.Target, req.Weight, req.TimeoutMs, req.Retries)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, u)
}

func (s *Server) listUpstreams(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.UpstreamFilter{
		Status:  r.URL.Query().Get("status"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListUpstreams(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getUpstream(w http.ResponseWriter, r *http.Request) {
	u, err := s.svc.GetUpstream(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, u)
}

type updateUpstreamRequest struct {
	Target    string `json:"target"`
	Weight    *int   `json:"weight"`
	TimeoutMs *int   `json:"timeout_ms"`
	Retries   *int   `json:"retries"`
}

func (s *Server) updateUpstream(w http.ResponseWriter, r *http.Request) {
	var req updateUpstreamRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	u, err := s.svc.UpdateUpstream(r.PathValue("id"), req.Target, req.Weight, req.TimeoutMs, req.Retries)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, u)
}

type setUpstreamStatusRequest struct {
	Status string `json:"status"`
}

func (s *Server) setUpstreamStatus(w http.ResponseWriter, r *http.Request) {
	var req setUpstreamStatusRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	u, err := s.svc.SetUpstreamStatus(r.PathValue("id"), req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, u)
}

func (s *Server) deleteUpstream(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteUpstream(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
