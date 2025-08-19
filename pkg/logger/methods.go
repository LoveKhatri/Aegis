package logger

import (
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Info logs a message at InfoLevel
func (l *Logger) Info(msg string, fields ...zap.Field) {
	l.log(zapcore.InfoLevel, msg, fields...)
}

// Error logs a message at ErrorLevel
func (l *Logger) Error(msg string, fields ...zap.Field) {
	l.log(zapcore.ErrorLevel, msg, fields...)
}

// Debug logs a message at DebugLevel
func (l *Logger) Debug(msg string, fields ...zap.Field) {
	l.log(zapcore.DebugLevel, msg, fields...)
}

// Warn logs a message at WarnLevel
func (l *Logger) Warn(msg string, fields ...zap.Field) {
	l.log(zapcore.WarnLevel, msg, fields...)
}

// WithMetrics adds execution time metrics to the log
func (l *Logger) WithMetrics(start time.Time, fields ...zap.Field) []zap.Field {
	duration := time.Since(start)
	return append(fields, zap.Duration("execution_time", duration))
}

// WithType returns a new logger instance with preset log type.
// It creates a new logger that shares the same underlying resources
// but has its own zap logger with the log type field.
func (l *Logger) WithType(logType string) *Logger {
	return &Logger{
		config: l.config,
		zap:    l.zap.With(zap.String("log_type", logType)),
		sugar:  l.zap.With(zap.String("log_type", logType)).Sugar(),
		buffer: l.buffer, // Share the same channel
		wg:     l.wg,     // Share the same WaitGroup pointer
	}
}

// log handles the actual logging
func (l *Logger) log(level zapcore.Level, msg string, fields ...zap.Field) {
	// Add common fields at the end for better readability
	commonFields := []zap.Field{
		zap.String("service", l.config.ServiceName),
		zap.String("environment", l.config.Environment),
	}

	// Redact sensitive information
	fields = l.redactSensitiveFields(fields)

	// Combine all fields
	allFields := append(fields, commonFields...)

	// Send to buffer for async processing
	l.wg.Add(1)
	l.buffer <- logEvent{
		level:   level,
		message: msg,
		fields:  allFields,
	}
}

// Add these package-level functions
func Info(msg string, fields ...zap.Field) {
	if instance != nil {
		instance.Info(msg, fields...)
	}
}

func Error(msg string, fields ...zap.Field) {
	if instance != nil {
		instance.Error(msg, fields...)
	}
}

func Debug(msg string, fields ...zap.Field) {
	if instance != nil {
		instance.Debug(msg, fields...)
	}
}

func Warn(msg string, fields ...zap.Field) {
	if instance != nil {
		instance.Warn(msg, fields...)
	}
}
