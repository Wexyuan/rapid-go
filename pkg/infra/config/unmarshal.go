package config

// AppConfig 应用程序配置结构体
type AppConfig struct {
	Server ServerConfig `mapstructure:"server"` // 服务器配置
	Logger LoggerConfig `mapstructure:"logger"` // 日志配置
	DB     DBConfig     `mapstructure:"db"`     // 数据库配置
	Redis  RedisConfig  `mapstructure:"redis"`  // Redis配置
	JWT    JWTConfig    `mapstructure:"jwt"`    // JWT认证配置
}

// ServerConfig HTTP服务器配置
type ServerConfig struct {
	Host         string `mapstructure:"host"`          // 服务监听地址
	Port         string `mapstructure:"port"`          // 服务监听端口
	ReadTimeout  int    `mapstructure:"read_timeout"`  // 读取超时时间(秒)
	WriteTimeout int    `mapstructure:"write_timeout"` // 写入超时时间(秒)
	IdleTimeout  int    `mapstructure:"idle_timeout"`  // 空闲超时时间(秒)
}

// LoggerConfig 日志系统配置
type LoggerConfig struct {
	Level         string `mapstructure:"level"`          // 日志级别
	RootPath      string `mapstructure:"root_path"`      // 日志目录
	Filename      string `mapstructure:"filename"`       // 日志文件名
	MaxAge        int    `mapstructure:"max_age"`        // 日志文件保留天数
	MaxSize       int    `mapstructure:"max_size"`       // 日志文件最大大小(MB)
	MaxBackups    int    `mapstructure:"max_backups"`    // 日志文件最大备份数
	Compress      bool   `mapstructure:"compress"`       // 日志文件是否压缩
	EnableConsole bool   `mapstructure:"enable_console"` // 是否启用控制台日志
}

// DBConfig 数据库连接配置
type DBConfig struct {
	Driver          string `mapstructure:"driver"`            // 数据库驱动
	Source          string `mapstructure:"source"`            // 数据库连接地址
	MaxOpenConns    int    `mapstructure:"max_open_conns"`    // 最大连接数
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`    // 最大空闲连接数
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"` // 连接最大存活时间(秒)
	EnableFileLog   bool   `mapstructure:"enable_file_log"`   // 是否启用文件日志
	LogLevel        string `mapstructure:"log_level"`         // 日志级别
	RootPath        string `mapstructure:"root_path"`         // 日志目录
	Filename        string `mapstructure:"filename"`          // 日志文件名
	SlowThreshold   int    `mapstructure:"slow_threshold"`    // 慢查询阈值(毫秒)
}

// RedisConfig Redis缓存配置
type RedisConfig struct {
	Addr         string `mapstructure:"addr"`          // Redis 地址
	Password     string `mapstructure:"password"`      // Redis 密码
	DB           int    `mapstructure:"db"`            // Redis 数据库编号
	PoolSize     int    `mapstructure:"pool_size"`     // Redis 连接池大小
	ReadTimeout  int    `mapstructure:"read_timeout"`  // Redis 读超时时间(毫秒)
	WriteTimeout int    `mapstructure:"write_timeout"` // Redis 写超时时间(毫秒)
}

// JWTConfig JWT认证配置
type JWTConfig struct {
	Secret        string `mapstructure:"secret"`         // JWT 密钥
	AccessExpiry  int    `mapstructure:"access_expiry"`  // 访问令牌过期时间(分钟)
	RefreshExpiry int    `mapstructure:"refresh_expiry"` // 刷新令牌过期时间(天)
	Issuer        string `mapstructure:"issuer"`         // JWT 颁发者标识
}
