package model

import "gorm.io/gorm"

// User 用户模型，对应数据库中的users表
type User struct {
	gorm.Model
	Email    string         `json:"email" gorm:"type:varchar(255);not null;uniqueIndex:idx_email;comment:登录邮箱(唯一)"`
	Password string         `json:"-" gorm:"type:varchar(255);not null;comment:登录密码(bcrypt加密)"`
	NickName string         `json:"nickname" gorm:"type:varchar(50);comment:用户昵称"`
	Avatar   string         `json:"avatar" gorm:"type:varchar(255);comment:用户头像"`
	Status   UserStatusEnum `json:"status" gorm:"type:tinyint;not null;default:1;comment:用户状态(1:正常,2:禁用)"`
	Role     UserRoleEnum   `json:"role" gorm:"type:tinyint;not null;default:1;comment:用户角色(1:普通用户,100:管理员)"`
}

// TableName 自定义数据库表名
func (User) TableName() string {
	return "users"
}

// UserStatusEnum 用户状态枚举
type UserStatusEnum int

const (
	UserStatusNormal   UserStatusEnum = 1 // 正常
	UserStatusDisabled UserStatusEnum = 2 // 禁用
)

func (e UserStatusEnum) String() string {
	switch e {
	case UserStatusNormal:
		return "正常"
	case UserStatusDisabled:
		return "禁用"
	default:
		return "未知用户状态"
	}
}

// UserRoleEnum 用户角色枚举
type UserRoleEnum int

const (
	UserRoleUser  UserRoleEnum = 1   // 普通用户
	UserRoleAdmin UserRoleEnum = 100 // 管理员
)

func (e UserRoleEnum) String() string {
	switch e {
	case UserRoleUser:
		return "普通用户"
	case UserRoleAdmin:
		return "管理员"
	default:
		return "未知用户角色"
	}
}

// HasPermission 检查用户角色是否有足够的权限
func (e UserRoleEnum) HasPermission(requiredRole UserRoleEnum) bool {
	return e >= requiredRole
}
