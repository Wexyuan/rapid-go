package engine

import "github.com/gin-gonic/gin"

// Engine HTTP引擎结构体
type Engine struct {
	*gin.Engine // Gin引擎实例
}

// NewEngine 创建新的HTTP引擎实例
func NewEngine() (*Engine, error) {
	// 创建默认的Gin引擎，包含Logger和Recovery中间件
	engine := gin.Default()

	return &Engine{
		Engine: engine,
	}, nil
}
