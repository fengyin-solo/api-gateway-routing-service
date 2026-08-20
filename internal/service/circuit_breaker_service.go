package service

import (
	"errors"
	"sort"
	"time"

	"apigw/internal/model"
	"apigw/internal/store"
	"apigw/pkg/idgen"
)

// CreateCircuitBreaker 为上游创建熔断器。
func (s *Service) CreateCircuitBreaker(name, upstreamID string, failureThreshold, successThreshold, openTimeoutMs int) (*model.CircuitBreaker, error) {
	if _, err := s.store.GetUpstream(upstreamID); err != nil {
		return nil, err
	}
	c := &model.CircuitBreaker{
		Name:             name,
		UpstreamID:       upstreamID,
		FailureThreshold: failureThreshold,
		SuccessThreshold: successThreshold,
		OpenTimeoutMs:    openTimeoutMs,
		State:            model.CircuitClosed,
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	c.ID = idgen.Hex()
	now := time.Now()
	c.CreatedAt = now
	c.UpdatedAt = now
	c.LastStateChange = now
	if err := s.store.CreateCircuitBreaker(c); err != nil {
		return nil, err
	}
	return c, nil
}

// GetCircuitBreaker 查询单个熔断器。
func (s *Service) GetCircuitBreaker(id string) (*model.CircuitBreaker, error) {
	return s.store.GetCircuitBreaker(id)
}

// ListCircuitBreakers 分页筛选查询熔断器列表。
func (s *Service) ListCircuitBreakers(filter model.CircuitBreakerFilter, page, size int) ([]*model.CircuitBreaker, int, error) {
	all := s.store.ListCircuitBreakers()
	matched := make([]*model.CircuitBreaker, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].Name < matched[j].Name
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.CircuitBreaker{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// DeleteCircuitBreaker 删除熔断器。
func (s *Service) DeleteCircuitBreaker(id string) error {
	return s.store.DeleteCircuitBreaker(id)
}

// RecordCircuitResult 记录上游一次调用结果，驱动熔断状态流转。
func (s *Service) RecordCircuitResult(upstreamID string, ok bool) (*model.CircuitBreaker, error) {
	c, err := s.store.GetCircuitBreakerByUpstream(upstreamID)
	if err != nil {
		return nil, err
	}
	return s.recordCircuit(c, ok)
}

// RecordCircuitResultByID 按熔断器 ID 记录一次调用结果。
func (s *Service) RecordCircuitResultByID(id string, ok bool) (*model.CircuitBreaker, error) {
	c, err := s.store.GetCircuitBreaker(id)
	if err != nil {
		return nil, err
	}
	return s.recordCircuit(c, ok)
}

// recordCircuit 内部统一处理状态流转与持久化。
func (s *Service) recordCircuit(c *model.CircuitBreaker, ok bool) (*model.CircuitBreaker, error) {
	now := time.Now()
	if c.State == model.CircuitOpen {
		c.TryHalfOpen(now)
	}
	if ok {
		c.RecordSuccess(now)
	} else {
		c.RecordFailure(now)
	}
	c.UpdatedAt = now
	if err := s.store.UpdateCircuitBreaker(c); err != nil {
		return nil, err
	}
	return c, nil
}

// CheckCircuit 检查上游熔断器是否打开，未配置时返回 nil。
func (s *Service) CheckCircuit(upstreamID string) (*model.CircuitBreaker, error) {
	c, err := s.store.GetCircuitBreakerByUpstream(upstreamID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return c, nil
}
