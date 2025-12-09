package server

import (
	"github.com/Wexyuan/rapid-go/internal/router"
	"github.com/Wexyuan/rapid-go/pkg/infra/config"
	"github.com/Wexyuan/rapid-go/pkg/infra/logger"
	"github.com/Wexyuan/rapid-go/pkg/server/http"
)

// NewHttpServer 创建HTTP服务实例
func NewHttpServer(
	config *config.Config,
	logger *logger.Logger,
	router *router.Router,
) *http.Server {
	router.InitRoutes()
	server := http.NewServer(config, logger, router.Engine)
	return server
}
