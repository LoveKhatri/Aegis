package logger

import (
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func (l *Logger) getLogLevel() zapcore.Level {
	switch strings.ToLower(l.config.LogLevel) {
	case "debug":
		return zapcore.DebugLevel
	case "info":
		return zapcore.InfoLevel
	case "warn":
		return zapcore.WarnLevel
	case "error":
		return zapcore.ErrorLevel
	default:
		return zapcore.InfoLevel
	}
}

func (l *Logger) redactSensitiveFields(fields []zap.Field) []zap.Field {
	result := make([]zap.Field, len(fields))
	for i, field := range fields {
		if l.isSensitive(field.Key) {
			result[i] = zap.String(field.Key, "***REDACTED***")
		} else {
			result[i] = field
		}
	}
	return result
}

func (l *Logger) isSensitive(key string) bool {
	lowercaseKey := strings.ToLower(key)
	for _, sensitive := range l.config.SensitiveFields {
		if strings.Contains(lowercaseKey, strings.ToLower(sensitive)) {
			return true
		}
	}
	return false
}
