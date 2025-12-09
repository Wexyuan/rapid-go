package service

import (
	"context"

	"github.com/Wexyuan/rapid-go/internal/common/ecode"
	"github.com/Wexyuan/rapid-go/internal/dto"
	"github.com/Wexyuan/rapid-go/internal/model"
	"github.com/Wexyuan/rapid-go/internal/repository"
	"github.com/Wexyuan/rapid-go/pkg/util/jwt"
	"github.com/Wexyuan/rapid-go/pkg/util/password"
)

// AuthService 认证服务接口
type AuthService interface {
	Register(ctx context.Context, req *dto.RegisterReq) *ecode.ErrCode
	Login(ctx context.Context, req *dto.LoginReq) (*dto.LoginResp, *ecode.ErrCode)
	RefreshToken(ctx context.Context, userID uint, refreshToken string) (*dto.RefreshTokenResp, *ecode.ErrCode)
	Logout(ctx context.Context, userID uint) *ecode.ErrCode
	GetUser(ctx context.Context, userID uint) (*dto.GetUserResp, *ecode.ErrCode)
	UpdateUser(ctx context.Context, userID uint, req *dto.UpdateUserReq) (*dto.UpdateUserResp, *ecode.ErrCode)
}

// authService 认证服务实现
type authService struct {
	*Service
	userRepository repository.UserRepository
	jwt            *jwt.JWT
}

// NewAuthService 创建认证服务实例
func NewAuthService(
	service *Service,
	userRepository repository.UserRepository,
	jwt *jwt.JWT,
) AuthService {
	return &authService{
		Service:        service,
		userRepository: userRepository,
		jwt:            jwt,
	}
}

// Register 用户注册
func (s *authService) Register(ctx context.Context, req *dto.RegisterReq) *ecode.ErrCode {
	// 检查邮箱是否已存在
	_, err := s.userRepository.GetUserByEmail(ctx, req.Email)
	if err == nil {
		s.logger.Sugar().Errorf("[service] user already exists: %v", req.Email)
		return ecode.ErrUserExists
	}

	// 加密密码
	hashedPassword, err := password.HashPassword(req.Password)
	if err != nil {
		s.logger.Sugar().Errorf("[service] generate password hash failed: %v", err)
		return ecode.ErrInternal
	}

	// 创建用户
	user := &model.User{
		Email:    req.Email,
		Password: hashedPassword,
		Status:   model.UserStatusNormal,
		Role:     model.UserRoleUser,
	}

	if err := s.userRepository.CreateUser(ctx, user); err != nil {
		s.logger.Sugar().Errorf("[service] create user failed: %v", err)
		return ecode.ErrInternal
	}

	return nil
}

// Login 用户登录
func (s *authService) Login(ctx context.Context, req *dto.LoginReq) (*dto.LoginResp, *ecode.ErrCode) {
	// 获取用户
	user, err := s.userRepository.GetUserByEmail(ctx, req.Email)
	if err != nil {
		s.logger.Sugar().Errorf("[service] get user by email failed: %v", err)
		return nil, ecode.ErrUserNotFound
	}

	// 检查用户状态
	if user.Status == model.UserStatusDisabled {
		s.logger.Sugar().Errorf("[service] user account is disabled: %v", user.Email)
		return nil, ecode.ErrUserDisabled
	}

	// 验证密码
	if !password.CheckPasswordHash(user.Password, req.Password) {
		s.logger.Sugar().Errorf("[service] user password error: %v", user.Email)
		return nil, ecode.ErrUserPassword
	}

	// 生成token
	accessToken, expiresAt, err := s.jwt.GenerateAccessToken(user.ID, user.Email, int(user.Role))
	if err != nil {
		s.logger.Sugar().Errorf("[service] generate access token failed: %v", err)
		return nil, ecode.ErrInternal
	}

	refreshToken, err := s.jwt.GenerateRefreshToken()
	if err != nil {
		s.logger.Sugar().Errorf("[service] generate refresh token failed: %v", err)
		return nil, ecode.ErrInternal
	}

	// 存储refresh token到redis
	if err := s.userRepository.StoreRefreshToken(ctx, user.ID, refreshToken, s.jwt.GetRefreshExpiry()); err != nil {
		s.logger.Sugar().Errorf("[service] store refresh token failed: %v", err)
		return nil, ecode.ErrInternal
	}

	return &dto.LoginResp{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    expiresAt,
	}, nil
}

// RefreshToken 刷新令牌
func (s *authService) RefreshToken(ctx context.Context, userID uint, refreshToken string) (*dto.RefreshTokenResp, *ecode.ErrCode) {
	// 验证refresh token
	valid, err := s.userRepository.ValidateRefreshToken(ctx, userID, refreshToken)
	if err != nil {
		s.logger.Sugar().Errorf("[service] validate refresh token failed: %v", err)
		return nil, ecode.ErrInternal
	}

	if !valid {
		s.logger.Sugar().Errorf("[service] refresh token invalid: %v", refreshToken)
		return nil, ecode.ErrTokenInvalid
	}

	// 获取用户
	user, err := s.userRepository.GetUserByID(ctx, userID)
	if err != nil {
		s.logger.Sugar().Errorf("[service] get user by id failed: %v", err)
		return nil, ecode.ErrUserNotFound
	}

	// 检查用户状态
	if user.Status == model.UserStatusDisabled {
		s.logger.Sugar().Errorf("[service] user account is disabled: %v", user.Email)
		return nil, ecode.ErrUserDisabled
	}

	// 生成新的token
	accessToken, expiresAt, err := s.jwt.GenerateAccessToken(user.ID, user.Email, int(user.Role))
	if err != nil {
		s.logger.Sugar().Errorf("[service] generate access token failed: %v", err)
		return nil, ecode.ErrInternal
	}

	newRefreshToken, err := s.jwt.GenerateRefreshToken()
	if err != nil {
		s.logger.Sugar().Errorf("[service] generate refresh token failed: %v", err)
		return nil, ecode.ErrInternal
	}

	// 更新redis中的refresh token
	if err := s.userRepository.StoreRefreshToken(ctx, user.ID, newRefreshToken, s.jwt.GetRefreshExpiry()); err != nil {
		s.logger.Sugar().Errorf("[service] update refresh token failed: %v", err)
		return nil, ecode.ErrInternal
	}

	return &dto.RefreshTokenResp{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		ExpiresAt:    expiresAt,
	}, nil
}

// Logout 用户登出
func (s *authService) Logout(ctx context.Context, userID uint) *ecode.ErrCode {
	// 删除redis中的refresh token
	if err := s.userRepository.DeleteRefreshToken(ctx, userID); err != nil {
		s.logger.Sugar().Errorf("[service] delete refresh token failed: %v", err)
		return ecode.ErrInternal
	}

	return nil
}

// GetUser 获取用户信息
func (s *authService) GetUser(ctx context.Context, userID uint) (*dto.GetUserResp, *ecode.ErrCode) {
	// 获取用户
	user, err := s.userRepository.GetUserByID(ctx, userID)
	if err != nil {
		s.logger.Sugar().Errorf("[service] get user by id failed: %v", err)
		return nil, ecode.ErrUserNotFound
	}

	// 检查用户状态
	if user.Status == model.UserStatusDisabled {
		s.logger.Sugar().Errorf("[service] user account is disabled: %v", user.Email)
		return nil, ecode.ErrUserDisabled
	}

	return &dto.GetUserResp{
		ID:        int(user.ID),
		Email:     user.Email,
		Nickname:  user.NickName,
		Avatar:    user.Avatar,
		Role:      int(user.Role),
		CreatedAt: user.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: user.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

// UpdateUser 更新用户信息
func (s *authService) UpdateUser(ctx context.Context, userID uint, req *dto.UpdateUserReq) (*dto.UpdateUserResp, *ecode.ErrCode) {
	// 获取现有用户
	user, err := s.userRepository.GetUserByID(ctx, userID)
	if err != nil {
		s.logger.Sugar().Errorf("[service] get user by id failed: %v", err)
		return nil, ecode.ErrUserNotFound
	}

	// 检查用户状态
	if user.Status == model.UserStatusDisabled {
		s.logger.Sugar().Errorf("[service] user account is disabled: %v", user.Email)
		return nil, ecode.ErrUserDisabled
	}

	// 更新字段
	if req.Avatar != nil {
		user.Avatar = *req.Avatar
	}
	if req.Nickname != nil {
		user.NickName = *req.Nickname
	}

	if err := s.userRepository.UpdateUser(ctx, user); err != nil {
		s.logger.Sugar().Errorf("[service] update user failed: %v", err)
		return nil, ecode.ErrInternal
	}

	return &dto.UpdateUserResp{
		ID:        int(user.ID),
		Email:     user.Email,
		Nickname:  user.NickName,
		Avatar:    user.Avatar,
		Role:      int(user.Role),
		CreatedAt: user.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: user.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}
