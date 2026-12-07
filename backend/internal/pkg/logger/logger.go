package logger

import (
	"book/internal/config"
	"os"
	"path/filepath"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func InitLogger(cfg *config.Config) *zap.Logger {

	// 1. 解析日志级别
	// 默认info级别
	level := zapcore.InfoLevel
	// 根据配置文件中的level解析日志级别
	switch cfg.Log.Level {
	case "debug":
		level = zapcore.DebugLevel
	case "info":
		level = zapcore.InfoLevel
	case "warn":
		level = zapcore.WarnLevel
	case "error":
		level = zapcore.ErrorLevel
	}
	// 2. log 格式配置
	encCfg := zapcore.EncoderConfig{
		TimeKey:        "time",                         // 时间戳 key
		LevelKey:       "level",                        // 日志级别 key
		NameKey:        "logger",                       // 日志名称 key
		CallerKey:      "caller",                       // 调用者 key
		MessageKey:     "msg",                          // 日志消息 key
		StacktraceKey:  "stack",                        // 堆栈跟踪 key
		LineEnding:     zapcore.DefaultLineEnding,      // 行结束符
		EncodeLevel:    zapcore.LowercaseLevelEncoder,  // 小写 level（info/error）
		EncodeTime:     zapcore.ISO8601TimeEncoder,     // 2026-08-15T10:00:00.000+0800
		EncodeDuration: zapcore.SecondsDurationEncoder, // 持续时间 encoder
		EncodeCaller:   zapcore.ShortCallerEncoder,     // pkg/file.go:line
	}
	var encoder zapcore.Encoder        // 日志编码器
	if cfg.Log.Encoding == "console" { // 如果是 console 格式，使用 console 编码器
		encoder = zapcore.NewConsoleEncoder(encCfg)
	} else { // 如果是 json 格式，使用 json 编码器
		encoder = zapcore.NewJSONEncoder(encCfg)
	}
	// Core = 格式 + 写到哪 + 级别；Tee 把多个 Core 合成一个，打一次日志同时写多处
	var cores []zapcore.Core
	cores = append(cores, zapcore.NewCore(encoder, zapcore.AddSync(os.Stdout), level))
	if cfg.Log.Output == "file" {
		if err := os.MkdirAll("logs", 0o755); err == nil {
			cores = append(cores, zapcore.NewCore(encoder, zapcore.AddSync(fileSync("logs/app.log")), level))
		}
	}
	// AddCaller：带上调用位置；AddCallerSkip(0)：不额外跳栈
	zapLogger := zap.New(zapcore.NewTee(cores...), zap.AddCaller(), zap.AddCallerSkip(0))
	return zapLogger
}

// fileSync：把路径变成 Zap 可写的 WriteSyncer；打不开文件就降级写 stderr
func fileSync(path string) zapcore.WriteSyncer {
	_ = os.MkdirAll(filepath.Dir(path), 0o755) // 确保父目录存在
	// O_CREATE 不存在则创建；O_APPEND 追加写；O_WRONLY 只写
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return zapcore.AddSync(os.Stderr)
	}
	return zapcore.AddSync(f) // AddSync：包装成并发安全的同步写
}

// os 相关：
// - filepath.Dir(path)  取父目录，如 logs/app.log → logs
// - os.MkdirAll         递归建目录，已存在也不报错
// - os.OpenFile         按 flag 打开/创建文件，返回 *os.File
// - os.Stderr           标准错误输出，打开失败时的兜底
