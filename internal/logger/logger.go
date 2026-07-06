package logger

import (
	"go-mall/internal/config"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Log 是全局日志对象
// 项目中其他地方可以通过 logger.Log.Info / Error / Debug 打印日志
var Log = zap.NewNop()

// InitLogger 初始化 zap 日志
func InitLogger(cfg config.LogConfig) error {
	var zapCfg zap.Config

	// 根据 mode 选择日志配置
	// dev：开发环境，日志更适合人看
	// prod：生产环境，日志更适合机器采集
	if cfg.Mode == "prod" {
		zapCfg = zap.NewProductionConfig()
	} else {
		zapCfg = zap.NewDevelopmentConfig()
	}

	// 设置日志级别
	level := parseLevel(cfg.Level)
	zapCfg.Level = zap.NewAtomicLevelAt(level)

	// 设置时间格式
	// 默认 zap 的时间是时间戳，这里改成更容易读的格式
	zapCfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	// 创建 logger
	log, err := zapCfg.Build()
	if err != nil {
		return err
	}

	Log = log

	return nil
}

// parseLevel 将配置文件中的字符串日志级别转换为 zapcore.Level
func parseLevel(level string) zapcore.Level {
	switch level {
	case "debug":
		return zapcore.DebugLevel
	case "info":
		return zapcore.InfoLevel
	case "warn":
		return zapcore.WarnLevel
	case "error":
		return zapcore.ErrorLevel
	default:
		// 默认使用 info，避免配置错误导致日志过多
		return zapcore.InfoLevel
	}
}

// Sync 刷新日志缓冲区
// 程序退出前调用，确保日志完整输出
func Sync() {
	if Log != nil {
		_ = Log.Sync()
	}
}
