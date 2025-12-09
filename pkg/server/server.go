package server

import "context"

// Server 服务接口，定义服务的基本生命周期方法
type Server interface {
	// Start 启动服务器
	Start(ctx context.Context) error
	// Stop 停止服务器
	Stop(ctx context.Context) error
}
