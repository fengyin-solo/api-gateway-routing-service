// Package handler 实现 HTTP 处理器层。
package handler

import (
	"errors"
	"net/http"
	"runtime/debug"
	"time"

	"apigw/internal/config"
	"apigw/internal/model"
	"apigw/internal/service"
	"apigw/internal/store"
	"apigw/pkg/httpx"
	"apigw/pkg/idgen"
	"apigw/pkg/logger"
)

type Server struct {
	svc *service.Service
	log *logger.Logger
	cfg *config.Config
}

func NewServer(svc *service.Service, log *logger.Logger, cfg *config.Config) *Server {
	return &Server{svc: svc, log: log, cfg: cfg}
}

// Routes 组装路由：管理端接口需 admin 令牌，网关代理接口公开。
func (s *Server) Routes() http.Handler {
	root := http.NewServeMux()

	admin := http.NewServeMux()
	s.registerRouteRoutes(admin)
	s.registerUpstreamRoutes(admin)
	s.registerRateLimitRoutes(admin)
	s.registerCredentialRoutes(admin)
	s.registerAccessLogRoutes(admin)
	s.registerPluginRoutes(admin)
	s.registerHealthCheckRoutes(admin)
	s.registerCircuitBreakerRoutes(admin)
	s.registerGatewayAdminRoutes(admin)
	s.registerStatsRoutes(admin)

	public := http.NewServeMux()
	s.registerGatewayProxyRoutes(public)

	root.Handle("/api/gateway/request", public)
	root.Handle("/", s.adminAuthMiddleware(admin))
	return s.requestIDMiddleware(s.loggingMiddleware(s.recoveryMiddleware(root)))
}

// requestIDMiddleware 为每个请求注入唯一请求 ID。
func (s *Server) requestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rid := r.Header.Get("X-Request-ID")
		if rid == "" {
			rid = idgen.Hex()
		}
		w.Header().Set("X-Request-ID", rid)
		next.ServeHTTP(w, r)
	})
}

// adminAuthMiddleware 校验管理令牌。
func (s *Server) adminAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("X-Admin-Token")
		if token == "" {
			token = r.URL.Query().Get("admin_token")
		}
		if s.cfg == nil || s.cfg.AdminToken == "" || token == s.cfg.AdminToken {
			next.ServeHTTP(w, r)
			return
		}
		httpx.Unauthorized(w, "管理令牌无效")
	})
}

func (s *Server) maxPageSize() int {
	if s.cfg != nil && s.cfg.MaxPageSize > 0 {
		return s.cfg.MaxPageSize
	}
	return 100
}

func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		s.log.Infof("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}

func (s *Server) recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				s.log.Errorf("panic: %v\n%s", rec, debug.Stack())
				httpx.InternalError(w, "服务器内部错误")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case model.IsValidationError(err):
		httpx.BadRequest(w, err.Error())
	case errors.Is(err, store.ErrNotFound):
		httpx.NotFound(w, err.Error())
	case errors.Is(err, store.ErrConflict):
		httpx.Conflict(w, err.Error())
	default:
		httpx.InternalError(w, err.Error())
	}
}
