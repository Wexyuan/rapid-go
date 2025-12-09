package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/Wexyuan/rapid-go/pkg/infra/config"
	"github.com/Wexyuan/rapid-go/pkg/infra/logger"
)

// Redis 缓存客户端结构体
type Redis struct {
	*redis.Client // Redis客户端实例
}

// NewRedis 创建新的Redis客户端实例
func NewRedis(config *config.Config, logger *logger.Logger) (*Redis, error) {
	// 创建Redis客户端，配置连接参数
	client := redis.NewClient(&redis.Options{
		Addr:         config.Conf.Redis.Addr,                                      // Redis服务器地址
		Password:     config.Conf.Redis.Password,                                  // Redis密码
		DB:           config.Conf.Redis.DB,                                        // Redis数据库编号
		PoolSize:     config.Conf.Redis.PoolSize,                                  // 连接池大小
		ReadTimeout:  time.Duration(config.Conf.Redis.ReadTimeout) * time.Second,  // 读超时时间
		WriteTimeout: time.Duration(config.Conf.Redis.WriteTimeout) * time.Second, // 写超时时间
	})

	// 测试Redis连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping error: %v", err)
	}

	logger.Sugar().Infof("redis connect successfully! addr: %s", config.Conf.Redis.Addr)

	return &Redis{
		Client: client,
	}, nil
}
