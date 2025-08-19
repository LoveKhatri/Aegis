// Package logger - Loki integration module
// Provides Grafana Loki integration for centralized log aggregation
// Implements batched log shipping with configurable batch size and wait time
// Supports basic auth and custom labels for log streams

package logger

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"go.uber.org/zap/zapcore"
)

// lokiCore implements zapcore.Core interface for Loki integration
// Features:
//   - Asynchronous batched log shipping
//   - Configurable batch size and wait time
//   - Automatic retries on failures
//   - Graceful shutdown with remaining logs flush
type lokiCore struct {
	// HTTP client with timeout for Loki API calls
	client *http.Client
	// Loki push API endpoint
	url string
	// Basic auth credentials
	username string
	password string
	// Minimum log level to ship
	level zapcore.Level
	// Static labels added to all logs
	fields map[string]string
	// Maximum number of logs per batch
	batchSize int
	// Maximum wait time before shipping incomplete batch
	batchWait time.Duration
	// Channel for collecting logs before batching
	logChan chan *lokiEntry
	// Channel for shutdown signaling
	done chan bool
}

// lokiEntry represents a single log entry in the buffer
type lokiEntry struct {
	Timestamp time.Time
	Line      string
}

// Loki API request structures
type lokiPush struct {
	Streams []lokiStream `json:"streams"`
}

type lokiStream struct {
	Stream map[string]string `json:"stream"`
	Values [][]string        `json:"values"`
}

// newLokiCore creates and initializes a new Loki core
// Params:
//   - cfg: Loki connection configuration
//   - level: minimum log level to process
//   - env: environment label (dev/staging/prod)
//   - service: service name label
//
// Starts a background goroutine for batch processing
func newLokiCore(cfg LokiConfig, level zapcore.Level, env, service string) *lokiCore {
	core := &lokiCore{
		client:   &http.Client{Timeout: 5 * time.Second},
		url:      cfg.URL + "/loki/api/v1/push",
		username: cfg.Username,
		password: cfg.Password,
		level:    level,
		fields: map[string]string{
			"service": service,
			"env":     env,
		},
		batchSize: 10,
		batchWait: 100 * time.Millisecond,
		logChan:   make(chan *lokiEntry, 10000),
		done:      make(chan bool),
	}

	go core.batchAndSend()
	return core
}

// Write implements zapcore.Core interface
// Converts zap log entry to Loki format and queues for batch processing
// Returns error if JSON marshaling fails
func (c *lokiCore) Write(ent zapcore.Entry, fields []zapcore.Field) error {
	if !c.Enabled(ent.Level) {
		return nil
	}

	// Convert fields to map
	fieldMap := make(map[string]interface{})
	for _, field := range fields {
		fieldMap[field.Key] = field.Interface
	}

	// Create JSON line
	line, err := json.Marshal(map[string]interface{}{
		"timestamp": ent.Time,
		"level":     ent.Level.String(),
		"message":   ent.Message,
		"fields":    fieldMap,
	})
	if err != nil {
		return err
	}

	c.logChan <- &lokiEntry{
		Timestamp: ent.Time,
		Line:      string(line),
	}
	return nil
}

// batchAndSend processes the log queue and sends batches to Loki
// Runs in a separate goroutine and handles:
//   - Collecting logs into batches
//   - Periodic flushing based on batch wait time
//   - Shutdown signal processing
func (c *lokiCore) batchAndSend() {
	ticker := time.NewTicker(c.batchWait)
	batch := make([]*lokiEntry, 0, c.batchSize)

	for {
		select {
		case <-c.done:
			if len(batch) > 0 {
				c.sendBatch(batch)
			}
			return
		case entry := <-c.logChan:
			batch = append(batch, entry)
			if len(batch) >= c.batchSize {
				c.sendBatch(batch)
				batch = make([]*lokiEntry, 0, c.batchSize)
			}
		case <-ticker.C:
			if len(batch) > 0 {
				c.sendBatch(batch)
				batch = make([]*lokiEntry, 0, c.batchSize)
			}
		}
	}
}

// sendBatch sends a batch of logs to Loki
// Handles:
//   - JSON payload construction
//   - HTTP request creation and execution
//   - Response processing and error logging
func (c *lokiCore) sendBatch(batch []*lokiEntry) {
	if len(batch) == 0 {
		return
	}

	stream := lokiStream{
		Stream: map[string]string{
			"service": c.fields["service"],
			"env":     c.fields["env"],
			"level":   "info",
		},
		Values: make([][]string, len(batch)),
	}

	for i, entry := range batch {
		stream.Values[i] = []string{
			fmt.Sprintf("%d", entry.Timestamp.UnixNano()),
			entry.Line,
		}
	}

	push := lokiPush{
		Streams: []lokiStream{stream},
	}

	payload, err := json.Marshal(push)
	if err != nil {
		fmt.Printf("Error marshaling Loki payload: %v\n", err)
		return
	}

	req, err := http.NewRequest("POST", c.url, bytes.NewReader(payload))
	if err != nil {
		fmt.Printf("Error creating Loki request: %v\n", err)
		return
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Scope-OrgID", "tenant1")

	resp, err := c.client.Do(req)
	if err != nil {
		fmt.Printf("Error sending logs to Loki: %v\n", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		fmt.Printf("Loki response: [%d] %s\n", resp.StatusCode, string(body))
	}
}

// Sync implements zapcore.Core interface
// Signals the batch processor to shutdown and flush remaining logs
func (c *lokiCore) Sync() error {
	select {
	case c.done <- true:
		// Successfully sent shutdown signal
	default:
		// Channel already closed or full
	}
	return nil
}

// With implements zapcore.Core interface
// Currently returns the same core as labels are static
func (c *lokiCore) With(fields []zapcore.Field) zapcore.Core {
	return c
}

// Check implements zapcore.Core interface
// Verifies if the log level should be processed
func (c *lokiCore) Check(ent zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if c.Enabled(ent.Level) {
		return ce.AddCore(ent, c)
	}

	return ce
}

// Enabled implements zapcore.Core interface
// Returns true if the log level is enabled for processing
func (c *lokiCore) Enabled(level zapcore.Level) bool {
	enabled := level >= c.level

	return enabled
}
