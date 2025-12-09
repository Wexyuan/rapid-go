package http

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/Wexyuan/rapid-go/pkg/infra/config"
	"github.com/Wexyuan/rapid-go/pkg/infra/engine"
	"github.com/Wexyuan/rapid-go/pkg/infra/logger"
)

// Server HTTP服务结构体，实现Server接口
type Server struct {
	config     *config.Config
	logger     *logger.Logger
	engine     *engine.Engine
	httpServer *http.Server
}

// NewServer 创建新的HTTP服务实例
func NewServer(config *config.Config, logger *logger.Logger, engine *engine.Engine) *Server {
	return &Server{
		config: config,
		logger: logger,
		engine: engine,
	}
}

// Start 启动HTTP服务
func (s *Server) Start(ctx context.Context) error {
	// 获取服务监听地址和端口
	host := s.config.Conf.Server.Host
	port := s.config.Conf.Server.Port
	addr := fmt.Sprintf("%s:%s", host, port)

	// 配置HTTP服务参数
	s.httpServer = &http.Server{
		Addr:         addr,                                                           // 监听地址
		Handler:      s.engine.Engine,                                                // 请求处理器
		ReadTimeout:  time.Duration(s.config.Conf.Server.ReadTimeout) * time.Second,  // 读取超时
		WriteTimeout: time.Duration(s.config.Conf.Server.WriteTimeout) * time.Second, // 写入超时
		IdleTimeout:  time.Duration(s.config.Conf.Server.IdleTimeout) * time.Second,  // 空闲超时
	}

	s.logger.Sugar().Infof("Starting HTTP Server at %s", addr)

	// 启动服务，忽略服务关闭错误
	if err := s.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		s.logger.Sugar().Errorf("HTTP Server start failed: %v", err)
		return err
	}

	return nil
}

// Stop 停止HTTP服务
func (s *Server) Stop(ctx context.Context) error {
	s.logger.Sugar().Info("HTTP Server shutting down...")

	// 创建带超时的上下文用于优雅关闭
	shutdownCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// 执行优雅关闭
	if err := s.httpServer.Shutdown(shutdownCtx); err != nil {
		s.logger.Sugar().Errorf("HTTP Server shutdown failed: %v", err)
		return err
	}

	s.logger.Sugar().Info("HTTP Server exited gracefully")

	return nil
}
