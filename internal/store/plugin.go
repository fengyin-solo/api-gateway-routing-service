package store

import "apigw/internal/model"

func (s *MemoryStore) CreatePlugin(p *model.Plugin) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.plugins {
		if exist.Name == p.Name {
			return ErrConflict
		}
	}
	s.plugins[p.ID] = p
	return nil
}

func (s *MemoryStore) GetPlugin(id string) (*model.Plugin, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.plugins[id]
	if !ok {
		return nil, ErrNotFound
	}
	// 返回副本，隔离存储状态，避免调用方修改回写影响后续读取。
	cp := *p
	return &cp, nil
}

func (s *MemoryStore) ListPlugins() []*model.Plugin {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Plugin, 0, len(s.plugins))
	for _, p := range s.plugins {
		cp := *p
		list = append(list, &cp)
	}
	return list
}

func (s *MemoryStore) UpdatePlugin(p *model.Plugin) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.plugins[p.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.plugins {
		if exist.ID != p.ID && exist.Name == p.Name {
			return ErrConflict
		}
	}
	s.plugins[p.ID] = p
	return nil
}

func (s *MemoryStore) DeletePlugin(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.plugins[id]; !ok {
		return ErrNotFound
	}
	delete(s.plugins, id)
	return nil
}
