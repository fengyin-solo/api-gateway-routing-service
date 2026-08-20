package service

import (
	"sort"
	"time"

	"apigw/internal/model"
	"apigw/pkg/idgen"
)

// CreateRateLimitRule 创建限流策略。
func (s *Service) CreateRateLimitRule(name, algorithm string, limit, burst, windowMs int) (*model.RateLimitRule, error) {
	r := &model.RateLimitRule{
		Name:      name,
		Algorithm: algorithm,
		Limit:     limit,
		Burst:     burst,
		WindowMs:  windowMs,
		Status:    model.RateLimitEnabled,
	}
	if err := r.Validate(); err != nil {
		return nil, err
	}
	r.ID = idgen.Hex()
	now := time.Now()
	r.CreatedAt = now
	r.UpdatedAt = now
	if err := s.store.CreateRateLimitRule(r); err != nil {
		return nil, err
	}
	return r, nil
}

// GetRateLimitRule 查询单条限流策略。
func (s *Service) GetRateLimitRule(id string) (*model.RateLimitRule, error) {
	return s.store.GetRateLimitRule(id)
}

// ListRateLimitRules 分页筛选查询限流策略列表。
func (s *Service) ListRateLimitRules(filter model.RateLimitFilter, page, size int) ([]*model.RateLimitRule, int, error) {
	all := s.store.ListRateLimitRules()
	matched := make([]*model.RateLimitRule, 0, len(all))
	for _, r := range all {
		if filter.Match(r) {
			matched = append(matched, r)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].Name < matched[j].Name
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.RateLimitRule{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// SetRateLimitStatus 启停限流策略。
func (s *Service) SetRateLimitStatus(id, status string) (*model.RateLimitRule, error) {
	r, err := s.store.GetRateLimitRule(id)
	if err != nil {
		return nil, err
	}
	if status != model.RateLimitEnabled && status != model.RateLimitDisabled {
		return nil, model.NewValidationError("status", "限流策略状态不合法")
	}
	r.Status = status
	r.UpdatedAt = time.Now()
	if err := s.store.UpdateRateLimitRule(r); err != nil {
		return nil, err
	}
	return r, nil
}

// DeleteRateLimitRule 删除限流策略。
func (s *Service) DeleteRateLimitRule(id string) error {
	return s.store.DeleteRateLimitRule(id)
}
