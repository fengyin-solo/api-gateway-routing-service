package service

import (
	"sort"
	"time"

	"apigw/internal/model"
	"apigw/pkg/idgen"
)

// CreatePlugin 创建插件。
func (s *Service) CreatePlugin(name, typ, config string, enabled bool, priority int) (*model.Plugin, error) {
	p := &model.Plugin{
		Name:     name,
		Type:     typ,
		Config:   config,
		Enabled:  enabled,
		Priority: priority,
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	p.ID = idgen.Hex()
	now := time.Now()
	p.CreatedAt = now
	p.UpdatedAt = now
	if err := s.store.CreatePlugin(p); err != nil {
		return nil, err
	}
	return p, nil
}

// GetPlugin 查询单个插件。
func (s *Service) GetPlugin(id string) (*model.Plugin, error) {
	return s.store.GetPlugin(id)
}

// ListPlugins 分页筛选查询插件列表，按优先级降序。
func (s *Service) ListPlugins(filter model.PluginFilter, page, size int) ([]*model.Plugin, int, error) {
	all := s.store.ListPlugins()
	matched := make([]*model.Plugin, 0, len(all))
	for _, p := range all {
		if filter.Match(p) {
			matched = append(matched, p)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].Priority > matched[j].Priority
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Plugin{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdatePlugin 更新插件。
func (s *Service) UpdatePlugin(id, config string, enabled *bool, priority *int) (*model.Plugin, error) {
	p, err := s.store.GetPlugin(id)
	if err != nil {
		return nil, err
	}
	if config != "" {
		p.Config = config
	}
	if enabled != nil {
		p.Enabled = *enabled
	}
	if priority != nil {
		p.Priority = *priority
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	p.UpdatedAt = time.Now()
	if err := s.store.UpdatePlugin(p); err != nil {
		return nil, err
	}
	return p, nil
}

// DeletePlugin 删除插件。
func (s *Service) DeletePlugin(id string) error {
	return s.store.DeletePlugin(id)
}
