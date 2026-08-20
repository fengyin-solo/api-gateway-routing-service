package service

import (
	"sort"
	"time"

	"apigw/internal/model"
	"apigw/pkg/idgen"
)

// CreateUpstream 创建上游服务。
func (s *Service) CreateUpstream(name, target string, weight, timeoutMs, retries int) (*model.Upstream, error) {
	u := &model.Upstream{
		Name:      name,
		Target:    target,
		Weight:    weight,
		TimeoutMs: timeoutMs,
		Retries:   retries,
		Status:    model.UpstreamHealthy,
	}
	if err := u.Validate(); err != nil {
		return nil, err
	}
	u.ID = idgen.Hex()
	now := time.Now()
	u.CreatedAt = now
	u.UpdatedAt = now
	if err := s.store.CreateUpstream(u); err != nil {
		return nil, err
	}
	return u, nil
}

// GetUpstream 查询单个上游。
func (s *Service) GetUpstream(id string) (*model.Upstream, error) {
	return s.store.GetUpstream(id)
}

// ListUpstreams 分页筛选查询上游列表。
func (s *Service) ListUpstreams(filter model.UpstreamFilter, page, size int) ([]*model.Upstream, int, error) {
	all := s.store.ListUpstreams()
	matched := make([]*model.Upstream, 0, len(all))
	for _, u := range all {
		if filter.Match(u) {
			matched = append(matched, u)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].Name < matched[j].Name
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Upstream{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateUpstream 更新上游配置。
func (s *Service) UpdateUpstream(id, target string, weight, timeoutMs, retries *int) (*model.Upstream, error) {
	u, err := s.store.GetUpstream(id)
	if err != nil {
		return nil, err
	}
	if target != "" {
		u.Target = target
	}
	if weight != nil {
		u.Weight = *weight
	}
	if timeoutMs != nil {
		u.TimeoutMs = *timeoutMs
	}
	if retries != nil {
		u.Retries = *retries
	}
	if err := u.Validate(); err != nil {
		return nil, err
	}
	u.UpdatedAt = time.Now()
	if err := s.store.UpdateUpstream(u); err != nil {
		return nil, err
	}
	return u, nil
}

// SetUpstreamStatus 变更上游状态（启用/禁用/标记健康）。
func (s *Service) SetUpstreamStatus(id, status string) (*model.Upstream, error) {
	u, err := s.store.GetUpstream(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionUpstream(u.Status, status) {
		return nil, model.NewValidationError("status", "上游状态不允许从 "+u.Status+" 流转到 "+status)
	}
	u.Status = status
	u.UpdatedAt = time.Now()
	if err := s.store.UpdateUpstream(u); err != nil {
		return nil, err
	}
	return u, nil
}

// DeleteUpstream 删除上游。
func (s *Service) DeleteUpstream(id string) error {
	return s.store.DeleteUpstream(id)
}
