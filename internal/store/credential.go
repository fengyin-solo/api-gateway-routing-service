package store

import "apigw/internal/model"

func (s *MemoryStore) CreateCredential(c *model.Credential) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.credentials {
		if exist.APIKey == c.APIKey {
			return ErrConflict
		}
	}
	s.credentials[c.ID] = c
	return nil
}

func (s *MemoryStore) GetCredential(id string) (*model.Credential, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.credentials[id]
	if !ok {
		return nil, ErrNotFound
	}
	// 返回副本，隔离存储状态，避免调用方修改回写影响后续读取。
	cp := *c
	return &cp, nil
}

func (s *MemoryStore) GetCredentialByAPIKey(apiKey string) (*model.Credential, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, c := range s.credentials {
		if c.APIKey == apiKey {
			cp := *c
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListCredentials() []*model.Credential {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Credential, 0, len(s.credentials))
	for _, c := range s.credentials {
		cp := *c
		list = append(list, &cp)
	}
	return list
}

func (s *MemoryStore) UpdateCredential(c *model.Credential) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.credentials[c.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.credentials {
		if exist.ID != c.ID && exist.APIKey == c.APIKey {
			return ErrConflict
		}
	}
	s.credentials[c.ID] = c
	return nil
}

func (s *MemoryStore) DeleteCredential(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.credentials[id]; !ok {
		return ErrNotFound
	}
	delete(s.credentials, id)
	return nil
}
