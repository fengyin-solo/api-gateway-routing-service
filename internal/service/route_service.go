package service

import (
	"sort"
	"time"

	"apigw/internal/model"
	"apigw/pkg/idgen"
)

// CreateRoute 创建路由，校验上游服务存在且限流策略存在（若指定）。
func (s *Service) CreateRoute(path, method, upstreamID, rateLimitID string, authRequired, enabled bool, priority int, description string) (*model.Route, error) {
	r := &model.Route{
		Path:         path,
		Method:       method,
		UpstreamID:   upstreamID,
		RateLimitID:  rateLimitID,
		AuthRequired: authRequired,
		Enabled:      enabled,
		Priority:     priority,
		Description:  description,
	}
	if err := r.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetUpstream(upstreamID); err != nil {
		return nil, err
	}
	if rateLimitID != "" {
		if _, err := s.store.GetRateLimitRule(rateLimitID); err != nil {
			return nil, err
		}
	}
	r.ID = idgen.Hex()
	now := time.Now()
	r.CreatedAt = now
	r.UpdatedAt = now
	if err := s.store.CreateRoute(r); err != nil {
		return nil, err
	}
	return r, nil
}

// GetRoute 查询单条路由。
func (s *Service) GetRoute(id string) (*model.Route, error) {
	return s.store.GetRoute(id)
}

// ListRoutes 分页筛选查询路由列表，按优先级降序。
func (s *Service) ListRoutes(filter model.RouteFilter, page, size int) ([]*model.Route, int, error) {
	all := s.store.ListRoutes()
	matched := make([]*model.Route, 0, len(all))
	for _, r := range all {
		if filter.Match(r) {
			matched = append(matched, r)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].Priority > matched[j].Priority
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Route{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateRoute 更新路由配置。
func (s *Service) UpdateRoute(id, upstreamID, rateLimitID, description string, authRequired, enabled *bool, priority *int) (*model.Route, error) {
	r, err := s.store.GetRoute(id)
	if err != nil {
		return nil, err
	}
	if upstreamID != "" {
		if _, err := s.store.GetUpstream(upstreamID); err != nil {
			return nil, err
		}
		r.UpstreamID = upstreamID
	}
	if rateLimitID != "" {
		if _, err := s.store.GetRateLimitRule(rateLimitID); err != nil {
			return nil, err
		}
		r.RateLimitID = rateLimitID
	}
	if description != "" {
		r.Description = description
	}
	if authRequired != nil {
		r.AuthRequired = *authRequired
	}
	if enabled != nil {
		r.Enabled = *enabled
	}
	if priority != nil {
		r.Priority = *priority
	}
	if err := r.Validate(); err != nil {
		return nil, err
	}
	r.UpdatedAt = time.Now()
	if err := s.store.UpdateRoute(r); err != nil {
		return nil, err
	}
	return r, nil
}

// DeleteRoute 删除路由。
func (s *Service) DeleteRoute(id string) error {
	return s.store.DeleteRoute(id)
}
