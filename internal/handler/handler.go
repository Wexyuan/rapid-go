package handler

import (
	"github.com/Wexyuan/rapid-go/pkg/infra/config"
	"github.com/Wexyuan/rapid-go/pkg/infra/logger"
)

// Handler 基础处理器结构体，用于统一管理依赖并嵌入其它处理器
type Handler struct {
	config *config.Config
	logger *logger.Logger
}

// NewHandler 创建基础处理器实例
func NewHandler(
	config *config.Config,
	logger *logger.Logger,
) *Handler {
	return &Handler{
		config: config,
		logger: logger,
	}
}
