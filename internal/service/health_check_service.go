package service

import (
	"sort"
	"time"

	"apigw/internal/model"
	"apigw/pkg/idgen"
)

// CreateHealthCheck 创建上游健康检查任务。
func (s *Service) CreateHealthCheck(upstreamID, path string, intervalMs, timeoutMs, threshold int) (*model.HealthCheck, error) {
	if _, err := s.store.GetUpstream(upstreamID); err != nil {
		return nil, err
	}
	h := &model.HealthCheck{
		UpstreamID: upstreamID,
		Path:       path,
		IntervalMs: intervalMs,
		TimeoutMs:  timeoutMs,
		Threshold:  threshold,
		Status:     model.HealthCheckEnabled,
		LastResult: model.CheckResultUnknown,
	}
	if err := h.Validate(); err != nil {
		return nil, err
	}
	h.ID = idgen.Hex()
	now := time.Now()
	h.CreatedAt = now
	h.UpdatedAt = now
	if err := s.store.CreateHealthCheck(h); err != nil {
		return nil, err
	}
	return h, nil
}

// GetHealthCheck 查询单个健康检查。
func (s *Service) GetHealthCheck(id string) (*model.HealthCheck, error) {
	return s.store.GetHealthCheck(id)
}

// ListHealthChecks 分页筛选查询健康检查列表。
func (s *Service) ListHealthChecks(filter model.HealthCheckFilter, page, size int) ([]*model.HealthCheck, int, error) {
	all := s.store.ListHealthChecks()
	matched := make([]*model.HealthCheck, 0, len(all))
	for _, h := range all {
		if filter.Match(h) {
			matched = append(matched, h)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.HealthCheck{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// DeleteHealthCheck 删除健康检查。
func (s *Service) DeleteHealthCheck(id string) error {
	return s.store.DeleteHealthCheck(id)
}

// RunHealthCheck 模拟执行一次健康检查，按连续失败阈值联动上游状态。
func (s *Service) RunHealthCheck(id string, up bool) (*model.HealthCheck, error) {
	h, err := s.store.GetHealthCheck(id)
	if err != nil {
		return nil, err
	}
	if h.Status != model.HealthCheckEnabled {
		return nil, model.NewValidationError("status", "健康检查已停用")
	}
	now := time.Now()
	h.LastCheckAt = now
	if up {
		h.LastResult = model.CheckResultUp
		h.ConsecutiveFailures = 0
	} else {
		h.LastResult = model.CheckResultDown
		h.ConsecutiveFailures++
	}
	h.UpdatedAt = now
	if err := s.store.UpdateHealthCheck(h); err != nil {
		return nil, err
	}

	// 连续失败达到阈值，联动将上游标记为不健康
	u, err := s.store.GetUpstream(h.UpstreamID)
	if err != nil {
		return nil, err
	}
	if h.ConsecutiveFailures >= h.Threshold && u.Status == model.UpstreamHealthy {
		if _, err := s.SetUpstreamStatus(u.ID, model.UpstreamUnhealthy); err != nil {
			return nil, err
		}
	}
	return h, nil
}
