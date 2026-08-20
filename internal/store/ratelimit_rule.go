package store

import "apigw/internal/model"

// cloneRateLimitRule 返回限流策略的深拷贝。
// MemoryStore 内部持有限流策略对象，对外必须返回副本，
// 避免管理页展示加工篡改到的对象被业务转发链路读到。
// RateLimitRule 全部字段为值类型，浅拷贝即为深拷贝。
func cloneRateLimitRule(r *model.RateLimitRule) *model.RateLimitRule {
	if r == nil {
		return nil
	}
	c := *r
	return &c
}

func (s *MemoryStore) CreateRateLimitRule(r *model.RateLimitRule) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.rateLimits {
		if exist.Name == r.Name {
			return ErrConflict
		}
	}
	s.rateLimits[r.ID] = cloneRateLimitRule(r)
	return nil
}

func (s *MemoryStore) GetRateLimitRule(id string) (*model.RateLimitRule, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.rateLimits[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneRateLimitRule(r), nil
}

func (s *MemoryStore) ListRateLimitRules() []*model.RateLimitRule {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.RateLimitRule, 0, len(s.rateLimits))
	for _, r := range s.rateLimits {
		list = append(list, cloneRateLimitRule(r))
	}
	return list
}

func (s *MemoryStore) UpdateRateLimitRule(r *model.RateLimitRule) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.rateLimits[r.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.rateLimits {
		if exist.ID != r.ID && exist.Name == r.Name {
			return ErrConflict
		}
	}
	s.rateLimits[r.ID] = cloneRateLimitRule(r)
	return nil
}

func (s *MemoryStore) DeleteRateLimitRule(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.rateLimits[id]; !ok {
		return ErrNotFound
	}
	delete(s.rateLimits, id)
	return nil
}
