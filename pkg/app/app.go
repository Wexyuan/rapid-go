package app

import (
	"context"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/Wexyuan/rapid-go/pkg/server"
)

// App 应用程序结构体，管理应用生命周期
type App struct {
	name        string          // 应用程序名称
	servers     []server.Server // 服务列表
	beforeStart []func() error  // 启动前执行的钩子函数
	afterStop   []func() error  // 停止后执行的钩子函数
	mu          sync.RWMutex    // 读写锁，保护并发访问
}

// Option 应用程序配置选项函数类型
type Option func(a *App)

// NewApp 创建新的应用程序实例
func NewApp(opts ...Option) *App {
	a := &App{
		beforeStart: make([]func() error, 0),
		afterStop:   make([]func() error, 0),
	}
	for _, opt := range opts {
		opt(a)
	}
	return a
}

// WithServer 配置应用程序的服务列表
func WithServer(servers ...server.Server) Option {
	return func(a *App) {
		a.servers = servers
	}
}

// WithName 配置应用程序的名称
func WithName(name string) Option {
	return func(a *App) {
		a.name = name
	}
}

// BeforeStart 添加启动前钩子函数
func (a *App) BeforeStart(fn func() error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.beforeStart = append(a.beforeStart, fn)
}

// AfterStop 添加停止后钩子函数
func (a *App) AfterStop(fn func() error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.afterStop = append(a.afterStop, fn)
}

// Run 启动应用程序
func (a *App) Run(ctx context.Context) error {
	var cancel context.CancelFunc
	ctx, cancel = context.WithCancel(ctx)
	defer cancel()

	// 执行启动前钩子
	if err := a.executeBeforeStart(); err != nil {
		return err
	}

	// 启动服务
	if err := a.startServers(ctx); err != nil {
		return err
	}

	// 等待信号
	a.waitForSignals(ctx)

	// 停止服务
	if err := a.stopServers(ctx); err != nil {
		return err
	}

	// 执行停止后钩子
	if err := a.executeAfterStop(); err != nil {
		return err
	}

	return nil
}

// executeBeforeStart 执行启动前钩子
func (a *App) executeBeforeStart() error {
	a.mu.RLock()
	defer a.mu.RUnlock()

	for i, fn := range a.beforeStart {
		if err := fn(); err != nil {
			log.Printf("BeforeStart hook %d failed: %v", i, err)
			return err
		}
	}
	return nil
}

// executeAfterStop 执行停止后钩子
func (a *App) executeAfterStop() error {
	a.mu.RLock()
	defer a.mu.RUnlock()

	for i, fn := range a.afterStop {
		if err := fn(); err != nil {
			log.Printf("AfterStop hook %d failed: %v", i, err)
			return err
		}
	}
	return nil
}

// startServers 启动所有服务
func (a *App) startServers(ctx context.Context) error {
	var wg sync.WaitGroup
	errChan := make(chan error, len(a.servers))

	for _, srv := range a.servers {
		wg.Add(1)
		go func(srv server.Server) {
			defer wg.Done()
			if err := srv.Start(ctx); err != nil {
				errChan <- err
			}
		}(srv)
	}

	// 等待所有服务启动或出现错误
	go func() {
		wg.Wait()
		close(errChan)
	}()

	// 检查是否有启动错误
	for err := range errChan {
		if err != nil {
			log.Printf("Server start error: %v", err)
			return err
		}
	}

	return nil
}

// waitForSignals 等待终止信号
func (a *App) waitForSignals(ctx context.Context) {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-signals:
		log.Printf("Received signal: %v", sig)
	case <-ctx.Done():
		log.Println("Context canceled")
	}
}

// stopServers 停止所有服务
func (a *App) stopServers(ctx context.Context) error {
	// 创建带超时的上下文用于优雅关闭
	shutdownCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	var wg sync.WaitGroup
	errChan := make(chan error, len(a.servers))

	for _, srv := range a.servers {
		wg.Add(1)
		go func(srv server.Server) {
			defer wg.Done()
			if err := srv.Stop(shutdownCtx); err != nil {
				errChan <- err
			}
		}(srv)
	}

	// 等待所有服务停止或超时
	go func() {
		wg.Wait()
		close(errChan)
	}()

	// 收集所有停止错误
	var errors []error
	for err := range errChan {
		if err != nil {
			log.Printf("Server stop error: %v", err)
			errors = append(errors, err)
		}
	}

	if len(errors) > 0 {
		return errors[0] // 返回第一个错误
	}

	return nil
}
