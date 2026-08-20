package store

import "apigw/internal/model"

func (s *MemoryStore) CreateRateLimitRule(r *model.RateLimitRule) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.rateLimits {
		if exist.Name == r.Name {
			return ErrConflict
		}
	}
	s.rateLimits[r.ID] = r
	return nil
}

func (s *MemoryStore) GetRateLimitRule(id string) (*model.RateLimitRule, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.rateLimits[id]
	if !ok {
		return nil, ErrNotFound
	}
	return r, nil
}

func (s *MemoryStore) ListRateLimitRules() []*model.RateLimitRule {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.RateLimitRule, 0, len(s.rateLimits))
	for _, r := range s.rateLimits {
		list = append(list, r)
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
	s.rateLimits[r.ID] = r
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
