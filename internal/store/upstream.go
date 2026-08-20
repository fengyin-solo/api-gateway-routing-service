package store

import "apigw/internal/model"

func (s *MemoryStore) CreateUpstream(u *model.Upstream) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.upstreams {
		if exist.Name == u.Name {
			return ErrConflict
		}
	}
	s.upstreams[u.ID] = u
	return nil
}

func (s *MemoryStore) GetUpstream(id string) (*model.Upstream, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.upstreams[id]
	if !ok {
		return nil, ErrNotFound
	}
	// 返回副本，隔离存储状态，避免调用方修改回写影响后续读取。
	cp := *u
	return &cp, nil
}

func (s *MemoryStore) GetUpstreamByName(name string) (*model.Upstream, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, u := range s.upstreams {
		if u.Name == name {
			cp := *u
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListUpstreams() []*model.Upstream {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Upstream, 0, len(s.upstreams))
	for _, u := range s.upstreams {
		cp := *u
		list = append(list, &cp)
	}
	return list
}

func (s *MemoryStore) UpdateUpstream(u *model.Upstream) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.upstreams[u.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.upstreams {
		if exist.ID != u.ID && exist.Name == u.Name {
			return ErrConflict
		}
	}
	s.upstreams[u.ID] = u
	return nil
}

func (s *MemoryStore) DeleteUpstream(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.upstreams[id]; !ok {
		return ErrNotFound
	}
	delete(s.upstreams, id)
	return nil
}
