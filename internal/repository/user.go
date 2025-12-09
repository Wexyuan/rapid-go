package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/Wexyuan/rapid-go/internal/model"
)

// UserRepository 用户仓库接口
type UserRepository interface {
	CreateUser(ctx context.Context, user *model.User) error
	UpdateUser(ctx context.Context, user *model.User) error
	GetUserByID(ctx context.Context, id uint) (*model.User, error)
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)

	StoreRefreshToken(ctx context.Context, userID uint, refreshToken string, expiry time.Duration) error
	ValidateRefreshToken(ctx context.Context, userID uint, refreshToken string) (bool, error)
	DeleteRefreshToken(ctx context.Context, userID uint) error
}

// userRepository 用户仓库实现
type userRepository struct {
	*Repository
}

// NewUserRepository 创建用户仓库实例
func NewUserRepository(
	repository *Repository,
) UserRepository {
	return &userRepository{
		Repository: repository,
	}
}

// CreateUser 创建用户
func (r *userRepository) CreateUser(ctx context.Context, user *model.User) error {
	return r.DB(ctx).Create(user).Error
}

// UpdateUser 更新用户信息
func (r *userRepository) UpdateUser(ctx context.Context, user *model.User) error {
	return r.DB(ctx).Save(user).Error
}

// GetUserByID 根据ID获取用户
func (r *userRepository) GetUserByID(ctx context.Context, id uint) (*model.User, error) {
	var user model.User
	if err := r.DB(ctx).Where("id = ?", id).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByEmail 根据Email获取用户
func (r *userRepository) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	if err := r.DB(ctx).Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// StoreRefreshToken 存储刷新令牌
func (r *userRepository) StoreRefreshToken(ctx context.Context, userID uint, refreshToken string, expiry time.Duration) error {
	refreshKey := fmt.Sprintf("refresh_token:%d", userID)
	return r.rdb.Set(ctx, refreshKey, refreshToken, expiry).Err()
}

// ValidateRefreshToken 验证刷新令牌
func (r *userRepository) ValidateRefreshToken(ctx context.Context, userID uint, refreshToken string) (bool, error) {
	refreshKey := fmt.Sprintf("refresh_token:%d", userID)
	storedToken, err := r.rdb.Get(ctx, refreshKey).Result()
	if err != nil {
		return false, err
	}

	return storedToken == refreshToken, nil
}

// DeleteRefreshToken 删除刷新令牌
func (r *userRepository) DeleteRefreshToken(ctx context.Context, userID uint) error {
	refreshKey := fmt.Sprintf("refresh_token:%d", userID)
	return r.rdb.Del(ctx, refreshKey).Err()
}
