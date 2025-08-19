package logger

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// testBuffer is a helper struct to capture log output
type testBuffer struct {
	bytes.Buffer
}

func (b *testBuffer) Sync() error { return nil }

// testConfig returns a basic configuration for testing
func testConfig() LogConfig {
	return LogConfig{
		Environment:     "test",
		ServiceName:     "test-service",
		LogLevel:        "debug",
		SensitiveFields: []string{"password", "secret", "token"},
		Console: ConsoleConfig{
			Enabled: true,
			Format:  "text",
			Colors:  true,
		},
		File: FileConfig{
			Enabled:    false,
			Directory:  "testdata/logs",
			MaxSize:    1,
			MaxAge:     1,
			MaxBackups: 1,
			Compress:   false,
		},
		Loki: LokiConfig{
			Enabled: false,
		},
	}
}

// setupTest creates a test environment and returns cleanup function
func setupTest(t *testing.T) (string, func()) {
	// Create temporary directory for test logs
	tempDir, err := os.MkdirTemp("", "logger-test-*")
	require.NoError(t, err)

	// Return cleanup function
	cleanup := func() {
		os.RemoveAll(tempDir)
		instance = nil // Reset singleton
		once = sync.Once{}
	}

	return tempDir, cleanup
}

// captureOutput replaces standard output with a buffer and returns the buffer
// along with a function to restore the original output
func captureOutput() (*testBuffer, func()) {
	var buf testBuffer

	// Create test encoder config
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.StringDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	// Create test core
	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderConfig),
		zapcore.AddSync(&buf),
		zapcore.DebugLevel,
	)

	// Create test logger
	testLogger := &Logger{
		config: testConfig(),
		zap:    zap.New(core),
		buffer: make(chan logEvent, 1000),
	}

	// Start processing logs
	go testLogger.processLogs()

	// Store original instance
	originalInstance := instance
	instance = testLogger

	cleanup := func() {
		// Close the buffer and wait for processing to complete
		close(testLogger.buffer)
		time.Sleep(10 * time.Millisecond) // Give time for processing to complete
		instance = originalInstance
	}

	return &buf, cleanup
}

// waitForLogs waits for log processing to complete
func waitForLogs() {
	time.Sleep(50 * time.Millisecond)
}

// parseLogEntry parses a JSON log entry into a map
func parseLogEntry(t *testing.T, line string) map[string]interface{} {
	line = strings.TrimSpace(line)
	if line == "" {
		t.Fatal("Empty log line")
	}

	var entry map[string]interface{}
	err := json.Unmarshal([]byte(line), &entry)
	require.NoError(t, err, "Failed to parse log entry: %s", line)
	return entry
}

// TestLoggerInitialization tests the logger initialization
func TestLoggerInitialization(t *testing.T) {
	tempDir, cleanup := setupTest(t)
	defer cleanup()

	tests := []struct {
		name        string
		config      LogConfig
		expectError bool
	}{
		{
			name:        "Basic initialization",
			config:      testConfig(),
			expectError: false,
		},
		{
			name: "File logging enabled",
			config: func() LogConfig {
				cfg := testConfig()
				cfg.File.Enabled = true
				cfg.File.Directory = tempDir
				return cfg
			}(),
			expectError: false,
		},
		{
			name: "Invalid log level",
			config: func() LogConfig {
				cfg := testConfig()
				cfg.LogLevel = "invalid"
				return cfg
			}(),
			expectError: false, // Should default to info level
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset singleton before each test
			instance = nil
			once = sync.Once{}

			// Initialize logger
			err := Initialize(tt.config)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, instance)
				assert.NotNil(t, instance.zap)
				assert.NotNil(t, instance.buffer)
			}

			// Cleanup
			if instance != nil {
				instance.Cleanup()
			}
		})
	}
}

// TestLoggingLevels tests different logging levels
func TestLoggingLevels(t *testing.T) {
	buf, cleanup := captureOutput()
	defer cleanup()

	tests := []struct {
		level   string
		logFunc func(msg string, fields ...zap.Field)
	}{
		{"debug", Debug},
		{"info", Info},
		{"warn", Warn},
		{"error", Error},
	}

	for _, tt := range tests {
		t.Run(tt.level, func(t *testing.T) {
			buf.Reset()
			testMessage := "test message"

			tt.logFunc(testMessage)

			// Wait for async processing
			waitForLogs()

			output := buf.String()
			entry := parseLogEntry(t, strings.TrimSpace(output))

			assert.Equal(t, testMessage, entry["msg"])
			assert.Equal(t, tt.level, entry["level"])
		})
	}
}

// TestSensitiveFieldRedaction tests the redaction of sensitive fields
func TestSensitiveFieldRedaction(t *testing.T) {
	buf, cleanup := captureOutput()
	defer cleanup()

	tests := []struct {
		name           string
		fields         []zap.Field
		expectedFields map[string]string
	}{
		{
			name: "Sensitive fields are redacted",
			fields: []zap.Field{
				zap.String("password", "secret123"),
				zap.String("token", "abc123"),
				zap.String("normal", "visible"),
			},
			expectedFields: map[string]string{
				"password": "***REDACTED***",
				"token":    "***REDACTED***",
				"normal":   "visible",
			},
		},
		{
			name: "Case insensitive redaction",
			fields: []zap.Field{
				zap.String("PASSWORD", "secret123"),
				zap.String("Token", "abc123"),
				zap.String("normal", "visible"),
			},
			expectedFields: map[string]string{
				"PASSWORD": "***REDACTED***",
				"Token":    "***REDACTED***",
				"normal":   "visible",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf.Reset()

			Info("test message", tt.fields...)

			// Wait for async processing
			waitForLogs()

			output := buf.String()

			entry := parseLogEntry(t, strings.TrimSpace(output))

			// Fields are directly in the entry map, not nested under "fields"
			for key, expectedValue := range tt.expectedFields {
				actualValue, exists := entry[key].(string)
				require.True(t, exists, "Field %s not found in log entry", key)
				assert.Equal(t, expectedValue, actualValue)
			}
		})
	}
}

// TestConcurrentLogging tests concurrent logging operations
func TestConcurrentLogging(t *testing.T) {
	buf, cleanup := captureOutput()
	defer cleanup()

	const numGoroutines = 10
	const numLogsPerGoroutine = 100

	var wg sync.WaitGroup
	wg.Add(numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < numLogsPerGoroutine; j++ {
				Info("test message",
					zap.Int("goroutine", id),
					zap.Int("iteration", j),
				)
			}
		}(i)
	}

	wg.Wait()

	// Wait for async processing
	waitForLogs()

	output := buf.String()
	lines := strings.Split(strings.TrimSpace(output), "\n")

	// Verify number of log entries
	assert.Equal(t, numGoroutines*numLogsPerGoroutine, len(lines))

	// Verify each line is valid JSON
	for _, line := range lines {
		entry := parseLogEntry(t, line)
		assert.NotNil(t, entry)
		assert.Contains(t, entry, "msg")
		assert.Contains(t, entry, "level")
		assert.Contains(t, entry, "goroutine")
		assert.Contains(t, entry, "iteration")
	}
}
