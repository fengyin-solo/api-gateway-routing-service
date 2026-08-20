package handler

import (
	"net/http"
	"strconv"

	"apigw/internal/model"
	"apigw/pkg/httpx"
)

func (s *Server) registerPluginRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/plugins", s.createPlugin)
	mux.HandleFunc("GET /api/plugins", s.listPlugins)
	mux.HandleFunc("GET /api/plugins/{id}", s.getPlugin)
	mux.HandleFunc("PUT /api/plugins/{id}", s.updatePlugin)
	mux.HandleFunc("DELETE /api/plugins/{id}", s.deletePlugin)
}

type createPluginRequest struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Config   string `json:"config"`
	Enabled  bool   `json:"enabled"`
	Priority int    `json:"priority"`
}

func (s *Server) createPlugin(w http.ResponseWriter, r *http.Request) {
	var req createPluginRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.CreatePlugin(req.Name, req.Type, req.Config, req.Enabled, req.Priority)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, p)
}

func (s *Server) listPlugins(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.PluginFilter{Type: r.URL.Query().Get("type")}
	if v := r.URL.Query().Get("enabled"); v != "" {
		b, err := strconv.ParseBool(v)
		if err == nil {
			filter.Enabled = &b
		}
	}
	items, total, err := s.svc.ListPlugins(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getPlugin(w http.ResponseWriter, r *http.Request) {
	p, err := s.svc.GetPlugin(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

type updatePluginRequest struct {
	Config   string `json:"config"`
	Enabled  *bool  `json:"enabled"`
	Priority *int   `json:"priority"`
}

func (s *Server) updatePlugin(w http.ResponseWriter, r *http.Request) {
	var req updatePluginRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.UpdatePlugin(r.PathValue("id"), req.Config, req.Enabled, req.Priority)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) deletePlugin(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeletePlugin(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
