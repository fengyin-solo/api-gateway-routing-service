package handler

import (
	"net/http"

	"apigw/pkg/httpx"
)

func (s *Server) registerStatsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/stats/route-hits", s.routeHitStats)
	mux.HandleFunc("GET /api/stats/upstreams", s.upstreamHealthStats)
	mux.HandleFunc("GET /api/stats/access-logs", s.accessLogSummary)
	mux.HandleFunc("GET /api/stats/latency", s.latencyStats)
	mux.HandleFunc("GET /api/stats/top-paths", s.topPaths)
}

func (s *Server) routeHitStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.RouteHitStats()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}

func (s *Server) upstreamHealthStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.UpstreamHealthStats()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}

func (s *Server) accessLogSummary(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.AccessLogSummary()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}

func (s *Server) latencyStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.LatencyStats()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}

func (s *Server) topPaths(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.TopPaths(10)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}
