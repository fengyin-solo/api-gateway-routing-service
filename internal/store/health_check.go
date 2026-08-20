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
	return h, nil
}

func (s *MemoryStore) GetHealthCheckByUpstream(upstreamID string) (*model.HealthCheck, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, h := range s.healthCheck {
		if h.UpstreamID == upstreamID {
			return h, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListHealthChecks() []*model.HealthCheck {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.HealthCheck, 0, len(s.healthCheck))
	for _, h := range s.healthCheck {
		list = append(list, h)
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
