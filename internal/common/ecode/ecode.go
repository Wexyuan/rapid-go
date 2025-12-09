package ecode

// ErrCode 错误码结构体
type ErrCode struct {
	Code    int    `json:"code"`    // 错误码
	Message string `json:"message"` // 错误消息
}

// NewErrCode 创建新的错误码实例
func NewErrCode(code int, message string) *ErrCode {
	return &ErrCode{
		Code:    code,
		Message: message,
	}
}

// 预定义的错误码
var (
	// 通用错误
	ErrInternal         = NewErrCode(10000, "server internal error") // 服务器内部错误
	ErrParams           = NewErrCode(10001, "invalid params")        // 参数错误
	ErrTokenInvalid     = NewErrCode(10002, "token invalid")         // 令牌无效
	ErrTokenExpired     = NewErrCode(10003, "token expired")         // 令牌过期
	ErrPermissionDenied = NewErrCode(10004, "permission denied")     // 权限不足

	// 用户相关错误
	ErrUserNotFound = NewErrCode(20001, "user not found")           // 用户未找到
	ErrUserExists   = NewErrCode(20002, "user already exists")      // 用户已存在
	ErrUserPassword = NewErrCode(20003, "user password error")      // 用户密码错误
	ErrUserDisabled = NewErrCode(20004, "user account is disabled") // 用户账户已禁用
)
