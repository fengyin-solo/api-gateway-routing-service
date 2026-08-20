package store

import "apigw/internal/model"

func (s *MemoryStore) CreateAccessLog(l *model.AccessLog) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.accessLogs[l.ID] = l
	return nil
}

func (s *MemoryStore) GetAccessLog(id string) (*model.AccessLog, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	l, ok := s.accessLogs[id]
	if !ok {
		return nil, ErrNotFound
	}
	// 返回独立快照，避免调用方改动存储中的对象。
	cp := *l
	return &cp, nil
}

func (s *MemoryStore) ListAccessLogs() []*model.AccessLog {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.AccessLog, 0, len(s.accessLogs))
	for _, l := range s.accessLogs {
		// 列表同样返回快照，切断与存储的引用共享。
		cp := *l
		list = append(list, &cp)
	}
	return list
}

func (s *MemoryStore) DeleteAccessLog(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.accessLogs[id]; !ok {
		return ErrNotFound
	}
	delete(s.accessLogs, id)
	return nil
}
