// Package logger provides a flexible, multi-output logging system with async processing
// Provides:
//  - Concurrent-safe logging operations using channels and sync primitives
//  - Multiple output targets (Console, File, Loki) combined using zap.Tee
//  - Buffered async logging with configurable buffer size
//  - Graceful shutdown handling with wait groups

package logger

import (
	"fmt"
	"sync"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Logger implements a concurrent-safe logging system using buffered channels
// Contains:
//   - config: stores initialization configuration for all outputs
//   - zap: underlying zap logger instance for actual logging
//   - sugar: provides a simplified logging API
//   - buffer: channel for async log processing (reduces I/O blocking)
//   - wg: ensures all logs are processed during shutdown
type Logger struct {
	config LogConfig
	zap    *zap.Logger
	sugar  *zap.SugaredLogger
	buffer chan logEvent
	wg     *sync.WaitGroup // Change to pointer
}

// logEvent encapsulates a single log entry for async processing
// Fields:
//   - level: severity of the log (debug, info, error, etc.)
//   - message: main log content
//   - fields: structured metadata for the log entry
type logEvent struct {
	level   zapcore.Level
	message string
	fields  []zap.Field
}

// Singleton pattern implementation
// instance: holds the single logger instance
// once: ensures thread-safe single initialization
var (
	instance *Logger
	once     sync.Once
)

// Initialize implements the singleton pattern for logger creation
// Uses sync.Once to ensure the initialization code runs exactly once
// even when called concurrently from multiple goroutines
// Params:
//   - cfg: LogConfig containing output configurations
//
// Returns:
//   - error: if any output initialization fails
func Initialize(cfg LogConfig) error {
	var err error
	once.Do(func() {
		instance, err = newLogger(cfg)
	})
	return err
}

// newLogger constructs and configures all logging outputs
// The function follows a builder pattern:
// 1. Creates logger instance with buffered channel for async processing
// 2. Builds an array of enabled output cores based on configuration
// 3. Combines all cores using zapcore.Tee for simultaneous output
// 4. Initializes zap logger with combined core
// 5. Starts asynchronous log processor goroutine
// Params:
//   - cfg: LogConfig for initializing outputs
//
// Returns:
//   - *Logger: configured logger instance
//   - error: if output initialization fails
func newLogger(cfg LogConfig) (*Logger, error) {
	// Initialize WaitGroup as pointer
	wg := &sync.WaitGroup{}

	// Initialize logger with buffered channel
	// Buffer size 1000 prevents blocking while maintaining memory efficiency
	logger := &Logger{
		config: cfg,
		buffer: make(chan logEvent, 1000),
		wg:     wg,
	}

	// Collect enabled logging cores
	cores := []zapcore.Core{}

	// Each output type is optional and independently configured
	// Console logging for development environment
	if cfg.Console.Enabled {
		core := logger.createConsoleCore()
		cores = append(cores, core)
	}

	// File logging for persistent storage
	if cfg.File.Enabled {
		core, err := logger.createFileCore()
		if err != nil {
			return nil, fmt.Errorf("failed to create file core: %w", err)
		}
		cores = append(cores, core)
	}

	// Loki logging for centralized log aggregation
	if cfg.Loki.Enabled {
		core := newLokiCore(cfg.Loki, logger.getLogLevel(), cfg.Environment, cfg.ServiceName)
		cores = append(cores, core)
	}

	// Combine all enabled cores to write to multiple outputs simultaneously
	core := zapcore.NewTee(cores...)

	// Initialize the logger and start async processing
	logger.zap = zap.New(core)
	logger.sugar = logger.zap.Sugar()

	// Start async logging
	go logger.processLogs()

	return logger, nil
}

// GetLogger provides access to the singleton logger instance
// Implements lazy initialization pattern with panic safety
// Returns:
//   - *Logger: the initialized logger instance
//
// Panics: if logger is not initialized
func GetLogger() *Logger {
	if instance == nil {
		panic("logger not initialized")
	}
	return instance
}

// processLogs implements the async log processing loop
// Operates as a separate goroutine to prevent I/O blocking
// Uses channel to receive logs and WaitGroup to track completion
// Continues running until buffer channel is closed during cleanup
// Thread-safety: Safe for concurrent access
func (l *Logger) processLogs() {
	for event := range l.buffer {
		if l.zap != nil {
			// We are not using Suggared Logger cause it's not thread-safe or type safe
			l.zap.Log(event.level, event.message, event.fields...)
		}
		l.wg.Done()
	}
}

// Cleanup implements graceful shutdown of the logging system
//
// Process:
//  1. Closes buffer channel to stop accepting new logs
//  2. Uses WaitGroup to wait for all buffered logs to be processed
//  3. Flushes Loki buffer with small delay to ensure delivery
//  4. Syncs all remaining outputs before shutdown
//
// Steps:
//  1. Close async buffer
//  2. Wait for pending logs
//  3. Flush Loki buffer if enabled
//  4. Sync remaining outputs
func (l *Logger) Cleanup() {
	if l.buffer != nil {
		close(l.buffer)
		l.wg.Wait()

		if l.zap != nil {
			if lokiCore, ok := l.zap.Core().(*lokiCore); ok {
				lokiCore.done <- true
				time.Sleep(10 * time.Millisecond)
			}
			_ = l.zap.Sync()
		}
	}
}
