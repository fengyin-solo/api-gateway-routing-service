package store

import (
	"sync"

	"apigw/internal/model"
)

// MemoryStore 基于内存的 Store 实现。
type MemoryStore struct {
	mu              sync.RWMutex
	routes          map[string]*model.Route
	upstreams       map[string]*model.Upstream
	rateLimits      map[string]*model.RateLimitRule
	credentials     map[string]*model.Credential
	accessLogs      map[string]*model.AccessLog
	plugins         map[string]*model.Plugin
	healthCheck     map[string]*model.HealthCheck
	circuitBreakers map[string]*model.CircuitBreaker
}

// NewMemoryStore 创建一个空的内存存储。
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		routes:          make(map[string]*model.Route),
		upstreams:       make(map[string]*model.Upstream),
		rateLimits:      make(map[string]*model.RateLimitRule),
		credentials:     make(map[string]*model.Credential),
		accessLogs:      make(map[string]*model.AccessLog),
		plugins:         make(map[string]*model.Plugin),
		healthCheck:     make(map[string]*model.HealthCheck),
		circuitBreakers: make(map[string]*model.CircuitBreaker),
	}
}

var _ Store = (*MemoryStore)(nil)
