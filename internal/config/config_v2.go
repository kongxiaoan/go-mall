package config

import (
	"fmt"

	"github.com/spf13/viper"
)

// Config 表示项目整体配置
// 所有配置都从 configs/config.yaml 中读取
type ConfigV2 struct {
	Server ServerConfig `mapstructure:"server"` // HTTP 服务配置
	MySQL  MySQLConfig  `mapstructure:"mysql"`  // MySQL 数据库配置
	Log    LogConfig    `mapstructure:"log"`    // 日志配置
	JWT    JWTConfig    `mapstructure:"jwt"`
	Redis  RedisConfig  `mapstructure:"redis"`
}

// ServerConfig 表示 HTTP 服务配置
type ServerConfigV2 struct {
	Port string `mapstructure:"port"` // 服务端口
}

type LogConfig struct {
	Level string `mapstructure:"level"`
	Mode  string `mapstructure:"mode"`
}

// JWTConfig 表示 JWT 配置
type JWTConfig struct {
	Secret     string `mapstructure:"secret"`
	ExpireHour int    `mapstructure:"expire_hours"`
}

// MySQLConfig 表示 MySQL 数据库配置
type MySQLConfigV2 struct {
	Host     string `mapstructure:"host"`     // 数据库地址
	Port     string `mapstructure:"port"`     // 数据库端口
	Username string `mapstructure:"username"` // 数据库用户名
	Password string `mapstructure:"password"` // 数据库密码
	Database string `mapstructure:"database"` // 数据库名称
	Charset  string `mapstructure:"charset"`  // 字符集
}

// RedisConfig 表示redis 配置
type RedisConfig struct {
	Addr     string `mapstructure:"addr"`     // Redis 地址，例如 127.0.0.1:6379\
	Password string `mapstructure:"password"` // 密码
	DB       int    `mapstructure:"db"`       // redis 数据库编号
}

// LoadConfig 加载配置文件
func LoadConfigV2() (*ConfigV2, error) {
	// 指定配置文件名称，不需要写后缀
	viper.SetConfigName("config")

	// 指定配置文件类型
	viper.SetConfigType("yaml")

	// 指定配置文件所在目录
	viper.AddConfigPath("./configs")

	// 读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	var cfg ConfigV2

	// 将配置文件内容解析到 Config 结构体中
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	return &cfg, nil
}
