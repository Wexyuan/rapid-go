package config

import (
	"flag"
	"fmt"
	"os"

	"github.com/spf13/viper"
)

// Config 配置管理结构体
type Config struct {
	*viper.Viper            // Viper实例，用于配置文件读取
	Conf         *AppConfig // 应用程序配置结构体
}

// NewConfig 创建新的配置实例
func NewConfig() (*Config, error) {
	// 获取配置文件路径，优先从环境变量获取，其次从命令行参数，最后使用默认值
	configEnv := os.Getenv("APP_CONFIG")
	if configEnv == "" {
		flag.StringVar(&configEnv, "config", "configs/config.yaml", "config path, eg: -config configs/config.yaml")
		flag.Parse()
	}
	if configEnv == "" {
		configEnv = "configs/config.yaml"
	}
	fmt.Println("load config file:", configEnv)

	// 创建配置实例并读取配置文件
	appConfig := &AppConfig{}
	vp := viper.New()
	vp.SetConfigFile(configEnv)
	if err := vp.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config file error: %v", err)
	}

	// 将配置文件内容反序列化到配置结构体
	if err := vp.Unmarshal(appConfig); err != nil {
		return nil, fmt.Errorf("unmarshal config error: %v", err)
	}

	return &Config{
		Viper: vp,
		Conf:  appConfig,
	}, nil
}
