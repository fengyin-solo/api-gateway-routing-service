package store

import "apigw/internal/model"

// cloneCircuitBreaker 返回熔断器的深拷贝。
// MemoryStore 内部持有熔断器对象，对外必须返回副本，
// 避免管理页展示加工（如改写 Name、计数）污染到的对象，
// 被业务转发链路 CheckCircuit 读到导致误判熔断状态。
// CircuitBreaker 全部字段为值类型，浅拷贝即为深拷贝。
func cloneCircuitBreaker(c *model.CircuitBreaker) *model.CircuitBreaker {
	if c == nil {
		return nil
	}
	cp := *c
	return &cp
}

func (s *MemoryStore) CreateCircuitBreaker(c *model.CircuitBreaker) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.circuitBreakers {
		if exist.UpstreamID == c.UpstreamID {
			return ErrConflict
		}
	}
	s.circuitBreakers[c.ID] = cloneCircuitBreaker(c)
	return nil
}

func (s *MemoryStore) GetCircuitBreaker(id string) (*model.CircuitBreaker, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.circuitBreakers[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneCircuitBreaker(c), nil
}

func (s *MemoryStore) GetCircuitBreakerByUpstream(upstreamID string) (*model.CircuitBreaker, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, c := range s.circuitBreakers {
		if c.UpstreamID == upstreamID {
			return cloneCircuitBreaker(c), nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListCircuitBreakers() []*model.CircuitBreaker {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.CircuitBreaker, 0, len(s.circuitBreakers))
	for _, c := range s.circuitBreakers {
		list = append(list, cloneCircuitBreaker(c))
	}
	return list
}

func (s *MemoryStore) UpdateCircuitBreaker(c *model.CircuitBreaker) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.circuitBreakers[c.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.circuitBreakers {
		if exist.ID != c.ID && exist.UpstreamID == c.UpstreamID {
			return ErrConflict
		}
	}
	s.circuitBreakers[c.ID] = cloneCircuitBreaker(c)
	return nil
}

func (s *MemoryStore) DeleteCircuitBreaker(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.circuitBreakers[id]; !ok {
		return ErrNotFound
	}
	delete(s.circuitBreakers, id)
	return nil
}
