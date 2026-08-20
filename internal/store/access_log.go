package store

import "apigw/internal/model"

// cloneAccessLog 返回访问日志的深拷贝。
// MemoryStore 内部持有访问日志对象，对外必须返回副本，
// 避免管理页展示加工篡改到的对象被后续读取链路读到。
// AccessLog 全部字段为值类型，浅拷贝即为深拷贝。
func cloneAccessLog(l *model.AccessLog) *model.AccessLog {
	if l == nil {
		return nil
	}
	c := *l
	return &c
}

func (s *MemoryStore) CreateAccessLog(l *model.AccessLog) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.accessLogs[l.ID] = cloneAccessLog(l)
	return nil
}

func (s *MemoryStore) GetAccessLog(id string) (*model.AccessLog, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	l, ok := s.accessLogs[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneAccessLog(l), nil
}

func (s *MemoryStore) ListAccessLogs() []*model.AccessLog {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.AccessLog, 0, len(s.accessLogs))
	for _, l := range s.accessLogs {
		list = append(list, cloneAccessLog(l))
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
