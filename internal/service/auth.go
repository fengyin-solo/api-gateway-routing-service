package service

import (
	"time"

	"apigw/internal/model"
)

// Authenticate 校验 API Key，返回有效凭证。
func (s *Service) Authenticate(apiKey string) (*model.Credential, error) {
	if apiKey == "" {
		return nil, model.NewValidationError("api_key", "缺少 API Key")
	}
	c, err := s.store.GetCredentialByAPIKey(apiKey)
	if err != nil {
		return nil, err
	}
	if c.Status != model.CredentialActive {
		return nil, model.NewValidationError("credential", "凭证已吊销")
	}
	if c.IsExpired(time.Now()) {
		return nil, model.NewValidationError("credential", "凭证已过期")
	}
	return c, nil
}
