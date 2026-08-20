package store

import "apigw/internal/model"

func (s *MemoryStore) CreateHealthCheck(h *model.HealthCheck) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.healthCheck {
		if exist.UpstreamID == h.UpstreamID {
			return ErrConflict
		}
	}
	s.healthCheck[h.ID] = h
	return nil
}

func (s *MemoryStore) GetHealthCheck(id string) (*model.HealthCheck, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	h, ok := s.healthCheck[id]
	if !ok {
		return nil, ErrNotFound
	}
	// 返回独立快照，避免调用方改动存储中的对象。
	cp := *h
	return &cp, nil
}

func (s *MemoryStore) GetHealthCheckByUpstream(upstreamID string) (*model.HealthCheck, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, h := range s.healthCheck {
		if h.UpstreamID == upstreamID {
			// 返回独立快照，避免调用方改动存储中的对象。
			cp := *h
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListHealthChecks() []*model.HealthCheck {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.HealthCheck, 0, len(s.healthCheck))
	for _, h := range s.healthCheck {
		// 列表同样返回快照，切断与存储的引用共享。
		cp := *h
		list = append(list, &cp)
	}
	return list
}

func (s *MemoryStore) UpdateHealthCheck(h *model.HealthCheck) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.healthCheck[h.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.healthCheck {
		if exist.ID != h.ID && exist.UpstreamID == h.UpstreamID {
			return ErrConflict
		}
	}
	s.healthCheck[h.ID] = h
	return nil
}

func (s *MemoryStore) DeleteHealthCheck(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.healthCheck[id]; !ok {
		return ErrNotFound
	}
	delete(s.healthCheck, id)
	return nil
}
