// Package service 实现业务逻辑层。
package service

import (
	"apigw/internal/config"
	"apigw/internal/store"
	"apigw/pkg/logger"
)

// Service 聚合业务能力，持有数据访问、限流器与配置。
type Service struct {
	store store.Store
	log   *logger.Logger
	cfg   *config.Config
	rl    *rateLimiter
}

// New 构造服务实例。
func New(st store.Store, log *logger.Logger, cfg *config.Config) *Service {
	return &Service{
		store: st,
		log:   log,
		cfg:   cfg,
		rl:    newRateLimiter(),
	}
}
