package router

import (
	"time"

	"github.com/Wexyuan/rapid-go/internal/handler"
	"github.com/Wexyuan/rapid-go/internal/middleware"
	"github.com/Wexyuan/rapid-go/pkg/infra/engine"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// Router 路由结构体，管理所有路由
type Router struct {
	*engine.Engine
	authMiddleware *middleware.AuthMiddleware // 认证中间件
	authHandler    *handler.AuthHandler       // 认证处理器
}

// NewRouter 创建新的路由实例
func NewRouter(
	engine *engine.Engine,
	authMiddleware *middleware.AuthMiddleware,
	authHandler *handler.AuthHandler,
) *Router {
	return &Router{
		Engine:         engine,
		authMiddleware: authMiddleware,
		authHandler:    authHandler,
	}
}

// InitRoutes 初始化路由
func (r *Router) InitRoutes() {
	// 设置全局中间件
	r.SetupGlobalMiddleware()
	// 设置默认路由
	r.SetupDefaultRoutes()
	// 设置v1版本路由
	r.SetupV1Routes()
}

// SetupGlobalMiddleware 设置全局中间件
func (r *Router) SetupGlobalMiddleware() {
	// CORS中间件配置
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
}

// SetupDefaultRoutes 设置默认路由
func (r *Router) SetupDefaultRoutes() {
	// 健康检查接口
	r.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"message": "ok",
		})
	})

	// API根路径接口
	r.GET("/", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"message": "Welcome to rapid-go API",
			"version": "1.0.0",
		})
	})
}

// SetupV1Routes 设置v1版本路由
func (r *Router) SetupV1Routes() {
	// 创建v1版本路由组
	v1 := r.Group("/api/v1")
	// 设置auth路由
	r.SetupAuthRoutes(v1)
}
