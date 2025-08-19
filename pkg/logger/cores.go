package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/buffer"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

// createConsoleCore configures and creates a logging core for console output
// Process:
//  1. Gets encoder configuration with colors and formatting
//  2. Creates either JSON or simple console encoder based on config
//  3. Initializes core with stdout and configured log level
//
// The console core supports:
//   - Colored output for different log levels
//   - Custom time format with timestamps in brackets
//   - Optional JSON formatting for structured logging
//   - Simplified console output for better readability
func (l *Logger) createConsoleCore() zapcore.Core {
	encoderConfig := l.getConsoleEncoderConfig()

	var encoder zapcore.Encoder
	if l.config.Console.Format == "json" {
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	} else {
		// Use custom encoder that filters out service and environment fields
		// for cleaner development output
		encoder = &simpleConsoleEncoder{zapcore.NewConsoleEncoder(encoderConfig)}
	}

	return zapcore.NewCore(
		encoder,
		zapcore.AddSync(os.Stdout),
		l.getLogLevel(),
	)
}

// createFileCore configures and creates file-based logging cores
// Process:
//  1. Creates a default core for general application logs
//  2. Creates additional specialized cores based on FileOutputs configuration
//  3. Combines all cores using zapcore.Tee
//
// Features:
//   - Automatic log rotation using lumberjack
//   - Separate log files for different log types (auth, requests, etc.)
//   - JSON formatting for structured logging
//   - Configurable retention policies per log type
//
// Returns:
//   - zapcore.Core: combined core for all file outputs
//   - error: if file system operations fail
func (l *Logger) createFileCore() (zapcore.Core, error) {
	var cores []zapcore.Core

	encoderConfig := l.getFileEncoderConfig()
	encoder := zapcore.NewJSONEncoder(encoderConfig)

	// Initialize main application log file with rotation
	generalLogs := &lumberjack.Logger{
		Filename:   filepath.Join(l.config.File.Directory, "app.log"),
		MaxSize:    l.config.File.MaxSize,
		MaxAge:     l.config.File.MaxAge,
		MaxBackups: l.config.File.MaxBackups,
		Compress:   l.config.File.Compress,
	}

	// All file outputs use JSON encoding for consistent parsing
	cores = append(cores, zapcore.NewCore(encoder, zapcore.AddSync(generalLogs), l.getLogLevel()))

	// Process specialized log types from configuration
	for logType, cfg := range l.config.FileOutputs {
		if !cfg.Enabled {
			continue
		}

		cfg.mergeWithDefaults()

		logger := &lumberjack.Logger{
			Filename:   filepath.Join(cfg.Directory, logType+".log"),
			MaxSize:    cfg.MaxSize,
			MaxAge:     cfg.MaxAge,
			MaxBackups: cfg.MaxBackups,
			Compress:   cfg.Compress,
		}

		// Add log_type field for easier log aggregation and filtering
		core := zapcore.NewCore(encoder, zapcore.AddSync(logger), l.getLogLevel()).
			With([]zap.Field{zap.String("log_type", logType)})

		cores = append(cores, core)
	}

	return zapcore.NewTee(cores...), nil
}

// simpleConsoleEncoder provides a streamlined console output format
// by filtering out common fields that may clutter development logs.
// It wraps the standard console encoder but modifies the output
// to be more readable during local development.
type simpleConsoleEncoder struct {
	zapcore.Encoder
}

// Clone creates a copy of the encoder for thread-safe operation
func (e *simpleConsoleEncoder) Clone() zapcore.Encoder {
	return &simpleConsoleEncoder{e.Encoder.Clone()}
}

// EncodeEntry customizes log entry formatting by removing service-level
// metadata that's typically only useful in production environments.
// This makes console output cleaner and more focused on the actual message.
func (e *simpleConsoleEncoder) EncodeEntry(ent zapcore.Entry, fields []zapcore.Field) (*buffer.Buffer, error) {
	buf := buffer.NewPool().Get()

	// Timestamp in cyan
	buf.AppendString("\x1b[36m") // Cyan
	buf.AppendString(ent.Time.Format("[15:04:05]"))
	buf.AppendString("\x1b[0m ")

	// Level with color
	switch ent.Level {
	case zapcore.InfoLevel:
		buf.AppendString("\x1b[32mINFO \x1b[0m") // Green
	case zapcore.WarnLevel:
		buf.AppendString("\x1b[33mWARN \x1b[0m") // Yellow
	case zapcore.ErrorLevel:
		buf.AppendString("\x1b[31mERROR\x1b[0m") // Red
	case zapcore.DebugLevel:
		buf.AppendString("\x1b[34mDEBUG\x1b[0m") // Blue
	default:
		buf.AppendString(ent.Level.CapitalString())
	}

	// Separator and message
	buf.AppendString(" │ ")
	buf.AppendString("\x1b[97m") // Bright white for message
	buf.AppendString(ent.Message)
	buf.AppendString("\x1b[0m")

	// Fields with colors based on type
	for _, field := range fields {
		if field.Key == "service" || field.Key == "environment" {
			continue
		}

		buf.AppendString("  |  ")
		// Key in dim gray
		buf.AppendString("\x1b[90m") // Dim gray
		buf.AppendString(field.Key)
		buf.AppendString(":\x1b[0m ")

		switch field.Type {
		case zapcore.StringType:
			buf.AppendString("\x1b[36m") // Cyan for strings
			buf.AppendString(field.String)

		case zapcore.Int8Type, zapcore.Int16Type, zapcore.Int32Type,
			zapcore.Int64Type, zapcore.Uint8Type, zapcore.Uint16Type,
			zapcore.Uint32Type, zapcore.Uint64Type:
			buf.AppendString("\x1b[33m") // Yellow for numbers
			buf.AppendString(fmt.Sprint(field.Integer))

		case zapcore.Float32Type, zapcore.Float64Type:
			buf.AppendString("\x1b[33m") // Yellow for numbers
			if f, ok := field.Interface.(float64); ok {
				buf.AppendString(fmt.Sprintf("%.3f", f))
			} else if f, ok := field.Interface.(float32); ok {
				buf.AppendString(fmt.Sprintf("%.3f", f))
			}

		case zapcore.DurationType:
			buf.AppendString("\x1b[35m") // Magenta for durations
			duration := time.Duration(field.Integer)
			buf.AppendString(duration.String())
		case zapcore.TimeType:
			buf.AppendString("\x1b[36m") // Cyan for timestamps
			// Handle different time-related types safely
			if timeValue, ok := field.Interface.(time.Time); ok {
				buf.AppendString(timeValue.Format("2006-01-02 15:04:05"))
			} else if locValue, ok := field.Interface.(*time.Location); ok {
				buf.AppendString(locValue.String())
			} else {
				buf.AppendString(fmt.Sprintf("%v", field.Interface))
			}

		case zapcore.BoolType:
			buf.AppendString("\x1b[33m") // Yellow for booleans
			buf.AppendString(fmt.Sprint(field.Integer == 1))

		case zapcore.ErrorType:
			buf.AppendString("\x1b[31m") // Red for errors
			if err, ok := field.Interface.(error); ok {
				buf.AppendString(err.Error())
			}

		default:
			if field.Interface != nil {
				buf.AppendString("\x1b[97m") // Bright white for unknown types
				buf.AppendString(fmt.Sprint(field.Interface))
			}
		}
		buf.AppendString("\x1b[0m") // Reset color
	}

	buf.AppendString("\n")
	return buf, nil
}

// getColoredTimeEncoder returns a custom time encoder that formats timestamps
// with brackets for better visual separation in console output
// Format example: [02/01/2006 15:04:05]
func (l *Logger) getColoredTimeEncoder() zapcore.TimeEncoder {
	return func(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
		enc.AppendString(t.Format("[02/01/2006 15:04:05]"))
	}
}

// getConsoleEncoderConfig creates encoder configuration optimized for console output
// with colored level names and bracketed timestamps
func (l *Logger) getConsoleEncoderConfig() zapcore.EncoderConfig {
	return zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		FunctionKey:    zapcore.OmitKey,
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalColorLevelEncoder, // Use colors for console
		EncodeTime:     l.getColoredTimeEncoder(),
		EncodeDuration: zapcore.StringDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}
}

// getFileEncoderConfig creates encoder configuration for file output
// with plain text levels and standard timestamps
func (l *Logger) getFileEncoderConfig() zapcore.EncoderConfig {
	return zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		FunctionKey:    zapcore.OmitKey,
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder, // No colors for files
		EncodeTime:     zapcore.ISO8601TimeEncoder,    // Standard timestamp format
		EncodeDuration: zapcore.StringDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}
}
