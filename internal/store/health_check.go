package store

import "apigw/internal/model"

// cloneHealthCheck 返回健康检查的深拷贝。
// MemoryStore 内部持有健康检查对象，对外必须返回副本，
// 避免管理页展示加工（如改写 Path）污染到的对象，
// 进而影响健康检查执行链路与上游联动判定。
// HealthCheck 全部字段为值类型，浅拷贝即为深拷贝。
func cloneHealthCheck(h *model.HealthCheck) *model.HealthCheck {
	if h == nil {
		return nil
	}
	c := *h
	return &c
}

func (s *MemoryStore) CreateHealthCheck(h *model.HealthCheck) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.healthCheck {
		if exist.UpstreamID == h.UpstreamID {
			return ErrConflict
		}
	}
	s.healthCheck[h.ID] = cloneHealthCheck(h)
	return nil
}

func (s *MemoryStore) GetHealthCheck(id string) (*model.HealthCheck, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	h, ok := s.healthCheck[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneHealthCheck(h), nil
}

func (s *MemoryStore) GetHealthCheckByUpstream(upstreamID string) (*model.HealthCheck, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, h := range s.healthCheck {
		if h.UpstreamID == upstreamID {
			return cloneHealthCheck(h), nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListHealthChecks() []*model.HealthCheck {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.HealthCheck, 0, len(s.healthCheck))
	for _, h := range s.healthCheck {
		list = append(list, cloneHealthCheck(h))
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
	s.healthCheck[h.ID] = cloneHealthCheck(h)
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
