package repository

import (
	"context"

	"github.com/Wexyuan/rapid-go/pkg/infra/config"
	dbinfra "github.com/Wexyuan/rapid-go/pkg/infra/db"
	"github.com/Wexyuan/rapid-go/pkg/infra/logger"
	"github.com/Wexyuan/rapid-go/pkg/infra/redis"
	"gorm.io/gorm"
)

type ctxTxKey string

const txKey ctxTxKey = "TxKey"

// Repository 基础仓库结构体，用于统一管理依赖并嵌入其它仓库
type Repository struct {
	config *config.Config
	logger *logger.Logger
	db     *dbinfra.DB
	rdb    *redis.Redis
}

// NewRepository 创建基础仓库实例
func NewRepository(
	config *config.Config,
	logger *logger.Logger,
	db *dbinfra.DB,
	rdb *redis.Redis,
) (*Repository, func()) {
	// 清理资源
	cleanup := func() {
		logger.Sugar().Info("closing the resources")
		// 关闭数据库连接
		if db != nil {
			sqlDB, _ := db.DB.DB()
			if sqlDB != nil {
				_ = sqlDB.Close()
				logger.Sugar().Info("closed the db connection")
			}
		}
		// 关闭 Redis 连接
		if rdb != nil {
			_ = rdb.Close()
			logger.Sugar().Info("closed the redis connection")
		}
		// 刷新日志
		_ = logger.Sync()
	}

	return &Repository{
		config: config,
		logger: logger,
		db:     db,
		rdb:    rdb,
	}, cleanup
}

func (r *Repository) DB(ctx context.Context) *gorm.DB {
	v := ctx.Value(txKey)
	if v != nil {
		if tx, ok := v.(*gorm.DB); ok {
			return tx
		}
	}
	return r.db.WithContext(ctx)
}

func (r *Repository) Transaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		ctx = context.WithValue(ctx, txKey, tx)
		return fn(ctx)
	})
}
