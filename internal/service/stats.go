package service

import (
	"sort"

	"apigw/internal/model"
)

// RouteHitStat 单路由命中统计。
type RouteHitStat struct {
	RouteID string `json:"route_id"`
	Path    string `json:"path"`
	Method  string `json:"method"`
	Hits    int    `json:"hits"`
	Denied  int    `json:"denied"`
}

// RouteHitStats 统计各路由的访问命中与拒绝次数。
func (s *Service) RouteHitStats() ([]*RouteHitStat, error) {
	agg := make(map[string]*RouteHitStat)
	for _, l := range s.store.ListAccessLogs() {
		if l.RouteID == "" {
			continue
		}
		st, ok := agg[l.RouteID]
		if !ok {
			st = &RouteHitStat{RouteID: l.RouteID}
			if r, err := s.store.GetRoute(l.RouteID); err == nil {
				st.Path = r.Path
				st.Method = r.Method
			}
			agg[l.RouteID] = st
		}
		if l.Decision == model.DecisionDenied {
			st.Denied++
		} else {
			st.Hits++
		}
	}
	list := make([]*RouteHitStat, 0, len(agg))
	for _, st := range agg {
		list = append(list, st)
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].Hits+list[i].Denied > list[j].Hits+list[j].Denied
	})
	return list, nil
}

// UpstreamHealthStat 单上游健康统计。
type UpstreamHealthStat struct {
	UpstreamID string `json:"upstream_id"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	LastResult string `json:"last_result"`
	Failures   int    `json:"failures"`
}

// UpstreamHealthStats 汇总各上游状态与健康检查结果。
func (s *Service) UpstreamHealthStats() ([]*UpstreamHealthStat, error) {
	list := make([]*UpstreamHealthStat, 0)
	for _, u := range s.store.ListUpstreams() {
		st := &UpstreamHealthStat{UpstreamID: u.ID, Name: u.Name, Status: u.Status}
		if hc, err := s.store.GetHealthCheckByUpstream(u.ID); err == nil {
			st.LastResult = hc.LastResult
			st.Failures = hc.ConsecutiveFailures
		}
		list = append(list, st)
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].Name < list[j].Name
	})
	return list, nil
}

// AccessLogSummary 访问日志汇总。
type AccessLogSummary struct {
	Total       int   `json:"total"`
	Allowed     int   `json:"allowed"`
	Denied      int   `json:"denied"`
	RateLimited int   `json:"rate_limited"`
	AvgDuration int64 `json:"avg_duration_ms"`
}

// AccessLogSummary 汇总访问日志数量与平均耗时。
func (s *Service) AccessLogSummary() (*AccessLogSummary, error) {
	sum := &AccessLogSummary{}
	var totalDur int64
	for _, l := range s.store.ListAccessLogs() {
		sum.Total++
		totalDur += l.DurationMs
		if l.Decision == model.DecisionDenied {
			sum.Denied++
			if l.StatusCode == 429 {
				sum.RateLimited++
			}
		} else {
			sum.Allowed++
		}
	}
	if sum.Total > 0 {
		sum.AvgDuration = totalDur / int64(sum.Total)
	}
	return sum, nil
}

// LatencyStat 访问延迟统计。
type LatencyStat struct {
	Count int   `json:"count"`
	Min   int64 `json:"min_ms"`
	Max   int64 `json:"max_ms"`
	Avg   int64 `json:"avg_ms"`
	P50   int64 `json:"p50_ms"`
	P90   int64 `json:"p90_ms"`
	P99   int64 `json:"p99_ms"`
}

// LatencyStats 统计访问日志的延迟分布。
func (s *Service) LatencyStats() (*LatencyStat, error) {
	logs := s.store.ListAccessLogs()
	if len(logs) == 0 {
		return &LatencyStat{}, nil
	}
	durations := make([]int64, 0, len(logs))
	var total int64
	var mn, mx int64 = -1, 0
	for _, l := range logs {
		durations = append(durations, l.DurationMs)
		total += l.DurationMs
		if mn == -1 || l.DurationMs < mn {
			mn = l.DurationMs
		}
		if l.DurationMs > mx {
			mx = l.DurationMs
		}
	}
	sort.Slice(durations, func(i, j int) bool { return durations[i] < durations[j] })
	percentile := func(p float64) int64 {
		idx := int(float64(len(durations)-1) * p)
		return durations[idx]
	}
	return &LatencyStat{
		Count: len(durations),
		Min:   mn,
		Max:   mx,
		Avg:   total / int64(len(durations)),
		P50:   percentile(0.50),
		P90:   percentile(0.90),
		P99:   percentile(0.99),
	}, nil
}

// TopPath 高频访问路径统计。
type TopPath struct {
	Path  string `json:"path"`
	Count int    `json:"count"`
}

// TopPaths 统计访问次数最高的 N 条路径。
func (s *Service) TopPaths(n int) ([]*TopPath, error) {
	if n <= 0 {
		n = 10
	}
	counter := make(map[string]int)
	for _, l := range s.store.ListAccessLogs() {
		counter[l.Path]++
	}
	list := make([]*TopPath, 0, len(counter))
	for p, c := range counter {
		list = append(list, &TopPath{Path: p, Count: c})
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].Count > list[j].Count
	})
	if len(list) > n {
		list = list[:n]
	}
	return list, nil
}
