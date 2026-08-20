package service

import (
	"sort"
	"time"

	"apigw/internal/model"
	"apigw/pkg/idgen"
)

// CreateCredential 创建鉴权凭证，未指定 API Key 时自动生成。
func (s *Service) CreateCredential(name, apiKey, roles string, expiresAt time.Time) (*model.Credential, error) {
	if apiKey == "" {
		apiKey = idgen.HexN(16)
	}
	c := &model.Credential{
		Name:      name,
		APIKey:    apiKey,
		Roles:     roles,
		ExpiresAt: expiresAt,
		Status:    model.CredentialActive,
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	c.ID = idgen.Hex()
	now := time.Now()
	c.CreatedAt = now
	c.UpdatedAt = now
	if err := s.store.CreateCredential(c); err != nil {
		return nil, err
	}
	return c, nil
}

// GetCredential 查询单个凭证。
func (s *Service) GetCredential(id string) (*model.Credential, error) {
	return s.store.GetCredential(id)
}

// ListCredentials 分页筛选查询凭证列表。
func (s *Service) ListCredentials(filter model.CredentialFilter, page, size int) ([]*model.Credential, int, error) {
	all := s.store.ListCredentials()
	matched := make([]*model.Credential, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Credential{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// RevokeCredential 吊销凭证。
func (s *Service) RevokeCredential(id string) (*model.Credential, error) {
	c, err := s.store.GetCredential(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionCredential(c.Status, model.CredentialRevoked) {
		return nil, model.NewValidationError("status", "凭证当前状态不允许吊销")
	}
	c.Status = model.CredentialRevoked
	c.UpdatedAt = time.Now()
	if err := s.store.UpdateCredential(c); err != nil {
		return nil, err
	}
	return c, nil
}

// ActivateCredential 重新启用凭证。
func (s *Service) ActivateCredential(id string) (*model.Credential, error) {
	c, err := s.store.GetCredential(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionCredential(c.Status, model.CredentialActive) {
		return nil, model.NewValidationError("status", "凭证当前状态不允许启用")
	}
	c.Status = model.CredentialActive
	c.UpdatedAt = time.Now()
	if err := s.store.UpdateCredential(c); err != nil {
		return nil, err
	}
	return c, nil
}

// DeleteCredential 删除凭证。
func (s *Service) DeleteCredential(id string) error {
	return s.store.DeleteCredential(id)
}
