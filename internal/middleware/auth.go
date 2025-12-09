package middleware

import (
	"net/http"
	"strings"

	"github.com/Wexyuan/rapid-go/internal/common/ecode"
	"github.com/Wexyuan/rapid-go/internal/common/response"
	"github.com/Wexyuan/rapid-go/internal/model"
	"github.com/Wexyuan/rapid-go/pkg/util/jwt"
	"github.com/gin-gonic/gin"
)

// AuthMiddleware 认证中间件
type AuthMiddleware struct {
	jwt *jwt.JWT
}

// NewAuthMiddleware 创建认证中间件实例
func NewAuthMiddleware(jwt *jwt.JWT) *AuthMiddleware {
	return &AuthMiddleware{
		jwt: jwt,
	}
}

// AuthRequired 需要认证
func (m *AuthMiddleware) AuthRequired() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// 获取Authorization header
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			response.HandleError(ctx, http.StatusUnauthorized, ecode.ErrTokenInvalid, nil)
			ctx.Abort()
			return
		}

		// 解析Bearer token
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.HandleError(ctx, http.StatusUnauthorized, ecode.ErrTokenInvalid, nil)
			ctx.Abort()
			return
		}

		tokenString := parts[1]

		// 验证token
		claims, err := m.jwt.ValidateAccessToken(tokenString)
		if err != nil {
			if strings.Contains(err.Error(), "expired") {
				response.HandleError(ctx, http.StatusUnauthorized, ecode.ErrTokenExpired, nil)
			} else {
				response.HandleError(ctx, http.StatusUnauthorized, ecode.ErrTokenInvalid, nil)
			}
			ctx.Abort()
			return
		}

		// 将用户信息存储到context中
		ctx.Set("userID", claims.UserID)
		ctx.Set("email", claims.Email)
		ctx.Set("role", claims.Role)

		ctx.Next()
	}
}

// RoleRequired 需要特定角色
func (m *AuthMiddleware) RoleRequired(roles ...model.UserRoleEnum) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// 先执行auth验证
		m.AuthRequired()(ctx)
		if ctx.IsAborted() {
			return
		}

		// 获取用户角色
		role, exists := ctx.Get("role")
		if !exists {
			response.HandleError(ctx, http.StatusUnauthorized, ecode.ErrTokenInvalid, nil)
			ctx.Abort()
			return
		}

		userRole, ok := role.(int)
		if !ok {
			response.HandleError(ctx, http.StatusUnauthorized, ecode.ErrTokenInvalid, nil)
			ctx.Abort()
			return
		}

		userRoleEnum := model.UserRoleEnum(userRole)

		// 检查用户角色是否在允许的角色列表中
		for _, requiredRole := range roles {
			if userRoleEnum.HasPermission(requiredRole) {
				ctx.Next()
				return
			}
		}

		response.HandleError(ctx, http.StatusForbidden, ecode.ErrTokenInvalid, nil)
		ctx.Abort()
	}
}
