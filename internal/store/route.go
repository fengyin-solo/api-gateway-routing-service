package store

import "apigw/internal/model"

func (s *MemoryStore) CreateRoute(r *model.Route) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.routes[r.ID] = r
	return nil
}

func (s *MemoryStore) GetRoute(id string) (*model.Route, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.routes[id]
	if !ok {
		return nil, ErrNotFound
	}
	// 返回副本，隔离存储状态，避免调用方修改回写影响后续读取。
	cp := *r
	return &cp, nil
}

func (s *MemoryStore) ListRoutes() []*model.Route {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Route, 0, len(s.routes))
	for _, r := range s.routes {
		cp := *r
		list = append(list, &cp)
	}
	return list
}

func (s *MemoryStore) UpdateRoute(r *model.Route) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.routes[r.ID]; !ok {
		return ErrNotFound
	}
	s.routes[r.ID] = r
	return nil
}

func (s *MemoryStore) DeleteRoute(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.routes[id]; !ok {
		return ErrNotFound
	}
	delete(s.routes, id)
	return nil
}
