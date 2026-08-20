package service

import (
	"sort"

	"apigw/internal/model"
)

// ValidationIssue 配置校验问题。
type ValidationIssue struct {
	Type     string `json:"type"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

// ValidationReport 配置校验报告。
type ValidationReport struct {
	Valid         bool              `json:"valid"`
	IssueCount    int               `json:"issue_count"`
	RouteCount    int               `json:"route_count"`
	UpstreamCount int               `json:"upstream_count"`
	Issues        []ValidationIssue `json:"issues"`
}

// ValidateConfig 校验网关配置的一致性，输出错误与告警。
func (s *Service) ValidateConfig() (*ValidationReport, error) {
	report := &ValidationReport{
		Issues: make([]ValidationIssue, 0),
	}

	upstreams := s.store.ListUpstreams()
	routes := s.store.ListRoutes()
	rateLimits := s.store.ListRateLimitRules()
	healthChecks := s.store.ListHealthChecks()
	circuitBreakers := s.store.ListCircuitBreakers()

	report.UpstreamCount = len(upstreams)
	report.RouteCount = len(routes)

	upstreamIDs := make(map[string]bool, len(upstreams))
	for _, u := range upstreams {
		upstreamIDs[u.ID] = true
	}
	rateLimitIDs := make(map[string]bool, len(rateLimits))
	for _, rl := range rateLimits {
		rateLimitIDs[rl.ID] = true
	}

	referencedUpstreams := make(map[string]bool)
	referencedRateLimits := make(map[string]bool)

	for _, r := range routes {
		referencedUpstreams[r.UpstreamID] = true
		if r.RateLimitID != "" {
			referencedRateLimits[r.RateLimitID] = true
		}
		if !upstreamIDs[r.UpstreamID] {
			report.Issues = append(report.Issues, ValidationIssue{
				Type: "orphan_route", Severity: "error",
				Message: "路由 " + r.Path + " 引用了不存在的上游服务",
			})
		}
		if r.RateLimitID != "" && !rateLimitIDs[r.RateLimitID] {
			report.Issues = append(report.Issues, ValidationIssue{
				Type: "orphan_route", Severity: "error",
				Message: "路由 " + r.Path + " 引用了不存在的限流策略",
			})
		}
	}

	for _, u := range upstreams {
		if !referencedUpstreams[u.ID] {
			report.Issues = append(report.Issues, ValidationIssue{
				Type: "orphan_upstream", Severity: "warning",
				Message: "上游服务 " + u.Name + " 未被任何路由引用",
			})
		}
		if u.Status == model.UpstreamUnhealthy {
			report.Issues = append(report.Issues, ValidationIssue{
				Type: "unhealthy_upstream", Severity: "warning",
				Message: "上游服务 " + u.Name + " 处于不健康状态",
			})
		}
	}

	for _, rl := range rateLimits {
		if !referencedRateLimits[rl.ID] {
			report.Issues = append(report.Issues, ValidationIssue{
				Type: "orphan_ratelimit", Severity: "warning",
				Message: "限流策略 " + rl.Name + " 未被任何路由引用",
			})
		}
	}

	for _, hc := range healthChecks {
		if !upstreamIDs[hc.UpstreamID] {
			report.Issues = append(report.Issues, ValidationIssue{
				Type: "orphan_healthcheck", Severity: "error",
				Message: "健康检查引用了不存在的上游服务",
			})
		}
	}

	for _, cb := range circuitBreakers {
		if !upstreamIDs[cb.UpstreamID] {
			report.Issues = append(report.Issues, ValidationIssue{
				Type: "orphan_circuitbreaker", Severity: "error",
				Message: "熔断器 " + cb.Name + " 引用了不存在的上游服务",
			})
		}
	}

	sort.Slice(report.Issues, func(i, j int) bool {
		if report.Issues[i].Severity != report.Issues[j].Severity {
			return report.Issues[i].Severity == "error"
		}
		return report.Issues[i].Message < report.Issues[j].Message
	})
	report.IssueCount = len(report.Issues)
	report.Valid = true
	for _, issue := range report.Issues {
		if issue.Severity == "error" {
			report.Valid = false
			break
		}
	}
	return report, nil
}
