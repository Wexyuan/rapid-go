package service

import (
	"github.com/Wexyuan/rapid-go/internal/repository"
	"github.com/Wexyuan/rapid-go/pkg/infra/config"
	"github.com/Wexyuan/rapid-go/pkg/infra/logger"
)

// Service 基础服务结构体，用于统一管理依赖并嵌入其它服务
type Service struct {
	config     *config.Config
	logger     *logger.Logger
	repository *repository.Repository
}

// NewService 创建基础服务实例
func NewService(
	config *config.Config,
	logger *logger.Logger,
	repository *repository.Repository,
) *Service {
	return &Service{
		config:     config,
		logger:     logger,
		repository: repository,
	}
}
