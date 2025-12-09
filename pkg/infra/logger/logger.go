package logger

import (
	"fmt"
	"os"
	"path"

	"github.com/Wexyuan/rapid-go/pkg/infra/config"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

// Logger 日志记录器结构体
type Logger struct {
	*zap.Logger // Zap日志记录器实例
}

// NewLogger 创建新的日志记录器实例
func NewLogger(config *config.Config) (*Logger, error) {
	var cores []zapcore.Core
	level := getLevel(config.Conf.Logger.Level)

	// 文件输出核心
	if config.Conf.Logger.Filename != "" {
		// 创建日志目录
		if err := os.MkdirAll(config.Conf.Logger.RootPath, os.ModePerm); err != nil {
			return nil, fmt.Errorf("create log directory failed: %v", err)
		}
		// 配置文件日志写入器，使用lumberjack进行日志轮转
		fileWriter := zapcore.AddSync(&lumberjack.Logger{
			Filename:   path.Join(config.Conf.Logger.RootPath, config.Conf.Logger.Filename),
			MaxAge:     config.Conf.Logger.MaxAge,
			MaxSize:    config.Conf.Logger.MaxSize,
			MaxBackups: config.Conf.Logger.MaxBackups,
			Compress:   config.Conf.Logger.Compress,
		})
		fileEncoder := getJSONEncoder()
		fileCore := zapcore.NewCore(fileEncoder, fileWriter, level)
		cores = append(cores, fileCore)
	}

	// 控制台输出核心
	if config.Conf.Logger.EnableConsole {
		consoleEncoder := getConsoleEncoder()
		consoleCore := zapcore.NewCore(consoleEncoder, zapcore.AddSync(os.Stdout), level)
		cores = append(cores, consoleCore)
	}

	// 组合多个核心，支持同时输出到文件和控制台
	core := zapcore.NewTee(cores...)
	// 创建日志记录器，添加调用者信息和错误级别堆栈跟踪
	logger := zap.New(core, zap.AddCaller(), zap.AddStacktrace(zap.ErrorLevel))
	// 替换全局日志记录器
	zap.ReplaceGlobals(logger)

	return &Logger{
		Logger: logger,
	}, nil
}

// getLevel 将字符串日志级别转换为zapcore.Level
func getLevel(level string) zapcore.Level {
	switch level {
	case "info":
		return zapcore.InfoLevel
	case "debug":
		return zapcore.DebugLevel
	case "warn":
		return zapcore.WarnLevel
	case "error":
		return zapcore.ErrorLevel
	default:
		return zapcore.InfoLevel
	}
}

// getJSONEncoder 获取JSON格式的日志编码器
func getJSONEncoder() zapcore.Encoder {
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout("2006-01-02 15:04:05.000")
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	return zapcore.NewJSONEncoder(encoderConfig)
}

// getConsoleEncoder 获取控制台格式的日志编码器
func getConsoleEncoder() zapcore.Encoder {
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout("2006-01-02 15:04:05.000")
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	return zapcore.NewConsoleEncoder(encoderConfig)
}
