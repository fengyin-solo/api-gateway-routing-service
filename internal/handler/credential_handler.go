package handler

import (
	"net/http"
	"time"

	"apigw/internal/model"
	"apigw/pkg/httpx"
)

func (s *Server) registerCredentialRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/credentials", s.createCredential)
	mux.HandleFunc("GET /api/credentials", s.listCredentials)
	mux.HandleFunc("GET /api/credentials/{id}", s.getCredential)
	mux.HandleFunc("DELETE /api/credentials/{id}", s.deleteCredential)
	mux.HandleFunc("POST /api/credentials/{id}/revoke", s.revokeCredential)
	mux.HandleFunc("POST /api/credentials/{id}/activate", s.activateCredential)
}

type createCredentialRequest struct {
	Name      string `json:"name"`
	APIKey    string `json:"api_key"`
	Roles     string `json:"roles"`
	ExpiresAt string `json:"expires_at"`
}

func (s *Server) createCredential(w http.ResponseWriter, r *http.Request) {
	var req createCredentialRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	var expiresAt time.Time
	if req.ExpiresAt != "" {
		t, err := time.Parse(time.RFC3339, req.ExpiresAt)
		if err != nil {
			httpx.BadRequest(w, "过期时间格式应为 RFC3339")
			return
		}
		expiresAt = t
	}
	c, err := s.svc.CreateCredential(req.Name, req.APIKey, req.Roles, expiresAt)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) listCredentials(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.CredentialFilter{
		Status:  r.URL.Query().Get("status"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListCredentials(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getCredential(w http.ResponseWriter, r *http.Request) {
	c, err := s.svc.GetCredential(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) deleteCredential(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteCredential(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) revokeCredential(w http.ResponseWriter, r *http.Request) {
	c, err := s.svc.RevokeCredential(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) activateCredential(w http.ResponseWriter, r *http.Request) {
	c, err := s.svc.ActivateCredential(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}
