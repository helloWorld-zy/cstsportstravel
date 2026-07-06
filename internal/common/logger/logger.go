package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"

	"github.com/travel-booking/server/internal/common/config"
)

// New creates a new zap logger with lumberjack rotation.
//
// Log format: Structured JSON with trace_id and span_id fields for
// distributed tracing correlation. Each log entry includes:
//   - ts: ISO8601 timestamp
//   - level: DEBUG/INFO/WARN/ERROR/FATAL
//   - msg: Log message
//   - caller: Source file and line
//   - trace_id: Distributed trace ID (empty if not in trace context)
//   - span_id: Current span ID (empty if not in trace context)
//
// Retention policy (via Loki):
//   - ERROR/FATAL: 180 days (等保 ≥ 6 months)
//   - INFO/WARN: 30 days
//   - Audit logs: 2 years
func New(cfg config.LogConfig) (*zap.Logger, error) {
	level := zapcore.InfoLevel
	if err := level.UnmarshalText([]byte(cfg.Level)); err != nil {
		level = zapcore.InfoLevel
	}

	// Lumberjack for file rotation
	rotator := &lumberjack.Logger{
		Filename:   cfg.FilePath,
		MaxSize:    cfg.MaxSize,    // MB (100MB per constitution)
		MaxBackups: cfg.MaxBackups, // 10 files
		MaxAge:     cfg.MaxAge,     // days
		Compress:   true,
	}

	// JSON encoder with trace context fields
	encoderCfg := zap.NewProductionEncoderConfig()
	encoderCfg.TimeKey = "ts"
	encoderCfg.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderCfg.EncodeDuration = zapcore.MillisDurationEncoder
	encoderCfg.EncodeCaller = zapcore.ShortCallerEncoder

	core := zapcore.NewTee(
		// File output (JSON) — for Loki/Promtail collection
		zapcore.NewCore(
			zapcore.NewJSONEncoder(encoderCfg),
			zapcore.AddSync(rotator),
			level,
		),
		// Stdout output (console) — for development
		zapcore.NewCore(
			zapcore.NewConsoleEncoder(encoderCfg),
			zapcore.AddSync(os.Stdout),
			level,
		),
	)

	return zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel)), nil
}
