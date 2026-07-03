// Package logging provides structured logging configuration for all Travel Booking services.
//
// Constitution compliance:
//   - Zap + Lumberjack for structured JSON logs with auto-rotation
//   - Loki-compatible output format for log aggregation
//   - All services use identical logging configuration
package logging

import (
	"os"
	"path/filepath"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinish/lumberjack.v2"
)

// Config holds logging configuration for all services.
type Config struct {
	// Level is the minimum log level (debug, info, warn, error).
	Level string `json:"level" yaml:"level"`
	// Format is the output format (json, console). Production uses json.
	Format string `json:"format" yaml:"format"`
	// Dir is the directory for log files. Defaults to ./logs/<service>.
	Dir string `json:"dir" yaml:"dir"`
	// ServiceName is the service identifier for log labels.
	ServiceName string `json:"service_name" yaml:"service_name"`
	// MaxSize is the maximum size in MB before rotation. Default: 100.
	MaxSize int `json:"max_size" yaml:"max_size"`
	// MaxBackups is the max number of old log files. Default: 5.
	MaxBackups int `json:"max_backups" yaml:"max_backups"`
	// MaxAge is the max days to retain old log files. Default: 30.
	MaxAge int `json:"max_age" yaml:"max_age"`
	// Compress determines if rotated files should be gzip compressed. Default: true.
	Compress bool `json:"compress" yaml:"compress"`
	// LokiURL is the Loki push endpoint for log shipping. Empty = file-only.
	LokiURL string `json:"loki_url" yaml:"loki_url"`
}

// DefaultConfig returns a Config with production defaults.
func DefaultConfig(serviceName string) Config {
	return Config{
		Level:       "info",
		Format:      "json",
		Dir:         filepath.Join("logs", serviceName),
		ServiceName: serviceName,
		MaxSize:     100,
		MaxBackups:  5,
		MaxAge:      30,
		Compress:    true,
		LokiURL:     "",
	}
}

// NewLogger creates a zap.Logger from the given Config.
// The logger outputs JSON to both stdout and a lumberjack-managed log file.
// Log format is compatible with Promtail → Loki ingestion.
func NewLogger(cfg Config) (*zap.Logger, error) {
	// Parse log level
	level, err := parseLevel(cfg.Level)
	if err != nil {
		level = zapcore.InfoLevel
	}

	// Ensure log directory exists
	if cfg.Dir != "" {
		if err := os.MkdirAll(cfg.Dir, 0o755); err != nil {
			return nil, err
		}
	}

	// Encoder config: JSON format with Loki-compatible fields
	encoderCfg := zapcore.EncoderConfig{
		TimeKey:        "ts",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		FunctionKey:    zapcore.OmitKey,
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     lokiTimeEncoder,
		EncodeDuration: zapcore.MillisDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	// Create file writer with lumberjack rotation
	var cores []zapcore.Core

	if cfg.Dir != "" {
		logFile := filepath.Join(cfg.Dir, cfg.ServiceName+".log")
		rotator := &lumberjack.Logger{
			Filename:   logFile,
			MaxSize:    cfg.MaxSize,
			MaxBackups: cfg.MaxBackups,
			MaxAge:     cfg.MaxAge,
			Compress:   cfg.Compress,
		}
		fileCore := zapcore.NewCore(
			zapcore.NewJSONEncoder(encoderCfg),
			zapcore.AddSync(rotator),
			level,
		)
		cores = append(cores, fileCore)
	}

	// Also write to stdout (for container/service environments)
	stdoutCore := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderCfg),
		zapcore.AddSync(os.Stdout),
		level,
	)
	cores = append(cores, stdoutCore)

	// Create combined logger
	core := zapcore.NewTee(cores...)
	logger := zap.New(core,
		zap.AddCaller(),
		zap.AddCallerSkip(0),
		zap.Fields(
			zap.String("service", cfg.ServiceName),
			zap.String("env", getEnv("GIN_MODE", "debug")),
		),
	)

	return logger, nil
}

// lokiTimeEncoder formats timestamps in RFC3339 with millisecond precision.
// This format is compatible with Loki/Promtail log ingestion.
func lokiTimeEncoder(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
	enc.AppendString(t.Format("2006-01-02T15:04:05.000Z07:00"))
}

// parseLevel converts a string level to zapcore.Level.
func parseLevel(s string) (zapcore.Level, error) {
	var level zapcore.Level
	err := level.UnmarshalText([]byte(s))
	return level, err
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
