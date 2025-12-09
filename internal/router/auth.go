package router

import (
	"github.com/gin-gonic/gin"
)

// SetupAuthRoutes 设置认证路由
func (r *Router) SetupAuthRoutes(group *gin.RouterGroup) {
	// 创建认证路由组
	auth := group.Group("/auth")
	{
		// 无需认证的路由
		auth.POST("/register", r.authHandler.Register) // 用户注册
		auth.POST("/login", r.authHandler.Login)       // 用户登录

		// 需要认证的路由
		auth.Use(r.authMiddleware.AuthRequired())
		{
			auth.POST("/refresh", r.authHandler.RefreshToken) // 刷新token
			auth.POST("/logout", r.authHandler.Logout)        // 用户退出
			auth.GET("/me", r.authHandler.GetUser)            // 获取当前用户信息
			auth.PUT("/me", r.authHandler.UpdateUser)         // 更新当前用户信息
		}
	}
}
