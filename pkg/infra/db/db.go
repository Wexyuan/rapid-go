package db

import (
	"fmt"
	"io"
	"log"
	"os"
	"path"
	"strings"
	"time"

	"github.com/Wexyuan/rapid-go/pkg/infra/config"
	"github.com/Wexyuan/rapid-go/pkg/infra/logger"
	"gopkg.in/natefinch/lumberjack.v2"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// DB 数据库连接结构体
type DB struct {
	*gorm.DB // GORM数据库实例
}

// NewDB 创建新的数据库连接实例
func NewDB(config *config.Config, logger *logger.Logger) (*DB, error) {
	var (
		db  *gorm.DB
		err error
	)

	// 获取数据库驱动和连接字符串
	driver := config.Conf.DB.Driver
	source := config.Conf.DB.Source

	// 根据驱动类型创建数据库连接
	switch driver {
	case "mysql":
		db, err = gorm.Open(mysql.Open(source), &gorm.Config{
			Logger: getGormLogger(config),
		})
	case "postgres":
		db, err = gorm.Open(postgres.Open(source), &gorm.Config{
			Logger: getGormLogger(config),
		})
	case "sqlite3":
		db, err = gorm.Open(sqlite.Open(source), &gorm.Config{
			Logger: getGormLogger(config),
		})
	default:
		return nil, fmt.Errorf("unsupported db driver: %s", driver)
	}

	if err != nil {
		return nil, fmt.Errorf("db connect error: %w", err)
	}

	// 获取底层sql.DB实例以配置连接池
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get db instance error: %w", err)
	}

	// 测试数据库连接
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("ping db error: %w", err)
	}

	// 配置数据库连接池参数
	sqlDB.SetMaxIdleConns(config.Conf.DB.MaxIdleConns)
	sqlDB.SetMaxOpenConns(config.Conf.DB.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Duration(config.Conf.DB.ConnMaxLifetime))

	// 提取 tcp() 括号内的地址用于日志显示
	addrStart := strings.Index(source, "tcp(") + 4
	addrEnd := strings.Index(source, ")")
	var addr string
	if addrStart > 3 && addrEnd > addrStart {
		addr = source[addrStart:addrEnd]
	} else {
		addr = "unknown"
	}
	logger.Sugar().Infof("db connect successfully! driver: %s, addr: %s", driver, addr)

	return &DB{
		DB: db,
	}, nil
}

// getGormLogger 获取GORM日志记录器
func getGormLogger(config *config.Config) gormlogger.Interface {
	var logLevel gormlogger.LogLevel

	// 根据配置设置日志级别
	switch config.Conf.DB.LogLevel {
	case "silent":
		logLevel = gormlogger.Silent
	case "error":
		logLevel = gormlogger.Error
	case "warn":
		logLevel = gormlogger.Warn
	case "info":
		logLevel = gormlogger.Info
	default:
		logLevel = gormlogger.Info
	}

	return gormlogger.New(getGormLogWriter(config), gormlogger.Config{
		SlowThreshold: time.Duration(config.Conf.DB.SlowThreshold) * time.Millisecond, // 慢查询阈值
		LogLevel:      logLevel,                                                       // 日志级别
	})
}

// getGormLogWriter 获取GORM日志写入器
func getGormLogWriter(config *config.Config) gormlogger.Writer {
	var writer io.Writer

	// 根据配置选择日志输出方式
	if config.Conf.DB.EnableFileLog {
		// 输出到文件，使用lumberjack进行日志轮转
		writer = &lumberjack.Logger{
			Filename:   path.Join(config.Conf.DB.RootPath, config.Conf.DB.Filename),
			MaxAge:     config.Conf.Logger.MaxAge,
			MaxSize:    config.Conf.Logger.MaxSize,
			MaxBackups: config.Conf.Logger.MaxBackups,
			Compress:   config.Conf.Logger.Compress,
		}
	} else {
		// 输出到标准输出
		writer = os.Stdout
	}

	return log.New(writer, "\r\n", log.LstdFlags)
}
