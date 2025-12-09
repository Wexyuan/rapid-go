package handler

import (
	"net/http"

	"github.com/Wexyuan/rapid-go/internal/common/ecode"
	"github.com/Wexyuan/rapid-go/internal/common/response"
	"github.com/Wexyuan/rapid-go/internal/dto"
	"github.com/Wexyuan/rapid-go/internal/service"
	"github.com/gin-gonic/gin"
)

// AuthHandler 认证处理器
type AuthHandler struct {
	*Handler
	authService service.AuthService
}

// NewAuthHandler 创建认证处理器实例
func NewAuthHandler(
	handler *Handler,
	authService service.AuthService,
) *AuthHandler {
	return &AuthHandler{
		Handler:     handler,
		authService: authService,
	}
}

// Register 用户注册
func (h *AuthHandler) Register(ctx *gin.Context) {
	// 参数校验
	var req dto.RegisterReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		h.logger.Sugar().Warnf("[handler] register request validate failed: %v", err)
		response.HandleError(ctx, http.StatusBadRequest, ecode.ErrParams, nil)
		return
	}

	// 业务处理
	errCode := h.authService.Register(ctx, &req)

	// 错误处理
	if errCode != nil {
		response.HandleError(ctx, http.StatusInternalServerError, errCode, nil)
		return
	}

	// 成功处理
	response.HandleSuccess(ctx, nil)
}

// Login 用户登录
func (h *AuthHandler) Login(ctx *gin.Context) {
	// 参数校验
	var req dto.LoginReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		h.logger.Sugar().Warnf("[handler] login request validate failed: %v", err)
		response.HandleError(ctx, http.StatusBadRequest, ecode.ErrParams, nil)
		return
	}

	// 业务处理
	resp, errCode := h.authService.Login(ctx, &req)

	// 错误处理
	if errCode != nil {
		response.HandleError(ctx, http.StatusInternalServerError, errCode, nil)
		return
	}

	// 成功处理
	response.HandleSuccess(ctx, resp)
}

// RefreshToken 刷新token
func (h *AuthHandler) RefreshToken(ctx *gin.Context) {
	// 从context中获取用户ID（由Auth中间件设置）
	userID, exists := ctx.Get("userID")
	if !exists {
		response.HandleError(ctx, http.StatusBadRequest, ecode.ErrParams, nil)
		return
	}

	userIDUint, ok := userID.(uint)
	if !ok {
		response.HandleError(ctx, http.StatusBadRequest, ecode.ErrParams, nil)
		return
	}

	// 从请求头获取refresh token
	refreshToken := ctx.GetHeader("X-Refresh-Token")
	if refreshToken == "" {
		h.logger.Sugar().Warnf("[handler] refresh token header is missing")
		response.HandleError(ctx, http.StatusBadRequest, ecode.ErrParams, nil)
		return
	}

	// 业务处理
	resp, errCode := h.authService.RefreshToken(ctx, userIDUint, refreshToken)

	// 错误处理
	if errCode != nil {
		response.HandleError(ctx, http.StatusInternalServerError, errCode, nil)
		return
	}

	// 成功处理
	response.HandleSuccess(ctx, resp)
}

// Logout 用户退出
func (h *AuthHandler) Logout(ctx *gin.Context) {
	// 从context中获取用户ID（由Auth中间件设置）
	userID, exists := ctx.Get("userID")
	if !exists {
		response.HandleError(ctx, http.StatusBadRequest, ecode.ErrParams, nil)
		return
	}

	userIDUint, ok := userID.(uint)
	if !ok {
		response.HandleError(ctx, http.StatusBadRequest, ecode.ErrParams, nil)
		return
	}

	// 业务处理
	errCode := h.authService.Logout(ctx, userIDUint)

	// 错误处理
	if errCode != nil {
		response.HandleError(ctx, http.StatusInternalServerError, errCode, nil)
		return
	}

	// 成功处理
	response.HandleSuccess(ctx, nil)
}

// GetUser 获取当前用户信息
func (h *AuthHandler) GetUser(ctx *gin.Context) {
	// 从context中获取用户ID（由Auth中间件设置）
	userID, exists := ctx.Get("userID")
	if !exists {
		response.HandleError(ctx, http.StatusBadRequest, ecode.ErrParams, nil)
		return
	}

	userIDUint, ok := userID.(uint)
	if !ok {
		response.HandleError(ctx, http.StatusBadRequest, ecode.ErrParams, nil)
		return
	}

	// 业务处理
	resp, errCode := h.authService.GetUser(ctx, userIDUint)

	// 错误处理
	if errCode != nil {
		response.HandleError(ctx, http.StatusInternalServerError, errCode, nil)
		return
	}

	// 成功处理
	response.HandleSuccess(ctx, resp)
}

// UpdateUser 更新当前用户信息
func (h *AuthHandler) UpdateUser(ctx *gin.Context) {
	// 从context中获取用户ID（由Auth中间件设置）
	userID, exists := ctx.Get("userID")
	if !exists {
		response.HandleError(ctx, http.StatusBadRequest, ecode.ErrParams, nil)
		return
	}

	userIDUint, ok := userID.(uint)
	if !ok {
		response.HandleError(ctx, http.StatusBadRequest, ecode.ErrParams, nil)
		return
	}

	// 参数校验
	var req dto.UpdateUserReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		h.logger.Sugar().Warnf("[handler] update user request validate failed: %v", err)
		response.HandleError(ctx, http.StatusBadRequest, ecode.ErrParams, nil)
		return
	}

	// 业务处理
	resp, errCode := h.authService.UpdateUser(ctx, userIDUint, &req)

	// 错误处理
	if errCode != nil {
		response.HandleError(ctx, http.StatusInternalServerError, errCode, nil)
		return
	}

	// 成功处理
	response.HandleSuccess(ctx, resp)
}
