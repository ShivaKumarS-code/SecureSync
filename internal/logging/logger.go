package logging

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/google/uuid"
)

// LogLevel represents the severity level of a log entry
type LogLevel string

const (
	DEBUG LogLevel = "DEBUG"
	INFO  LogLevel = "INFO"
	WARN  LogLevel = "WARN"
	ERROR LogLevel = "ERROR"
	FATAL LogLevel = "FATAL"
)

// LogEntry represents a structured log entry
type LogEntry struct {
	Timestamp     time.Time              `json:"timestamp"`
	Level         LogLevel               `json:"level"`
	Message       string                 `json:"message"`
	CorrelationID string                 `json:"correlation_id,omitempty"`
	Component     string                 `json:"component"`
	Operation     string                 `json:"operation,omitempty"`
	UserID        string                 `json:"user_id,omitempty"`
	NodeID        string                 `json:"node_id,omitempty"`
	Filename      string                 `json:"filename,omitempty"`
	Duration      string                 `json:"duration,omitempty"`
	Error         string                 `json:"error,omitempty"`
	Fields        map[string]interface{} `json:"fields,omitempty"`
}

// Logger provides structured logging functionality
type Logger struct {
	component string
	output    *log.Logger
}

// contextKey is used for context keys
type contextKey string

const correlationIDKey contextKey = "correlation_id"

// NewLogger creates a new structured logger
func NewLogger(component string) *Logger {
	return &Logger{
		component: component,
		output:    log.New(os.Stdout, "", 0),
	}
}

// WithCorrelationID adds a correlation ID to the context
func WithCorrelationID(ctx context.Context, correlationID string) context.Context {
	return context.WithValue(ctx, correlationIDKey, correlationID)
}

// NewCorrelationID generates a new correlation ID
func NewCorrelationID() string {
	return uuid.New().String()
}

// GetCorrelationID retrieves the correlation ID from context
func GetCorrelationID(ctx context.Context) string {
	if id, ok := ctx.Value(correlationIDKey).(string); ok {
		return id
	}
	return ""
}

// log writes a structured log entry
func (l *Logger) log(ctx context.Context, level LogLevel, message string, fields map[string]interface{}) {
	entry := LogEntry{
		Timestamp:     time.Now().UTC(),
		Level:         level,
		Message:       message,
		Component:     l.component,
		CorrelationID: GetCorrelationID(ctx),
		Fields:        fields,
	}

	// Extract common fields from the fields map
	if operation, ok := fields["operation"].(string); ok {
		entry.Operation = operation
		delete(fields, "operation")
	}
	if userID, ok := fields["user_id"].(string); ok {
		entry.UserID = userID
		delete(fields, "user_id")
	}
	if nodeID, ok := fields["node_id"].(string); ok {
		entry.NodeID = nodeID
		delete(fields, "node_id")
	}
	if filename, ok := fields["filename"].(string); ok {
		entry.Filename = filename
		delete(fields, "filename")
	}
	if duration, ok := fields["duration"].(time.Duration); ok {
		entry.Duration = duration.String()
		delete(fields, "duration")
	}
	if err, ok := fields["error"].(error); ok {
		entry.Error = err.Error()
		delete(fields, "error")
	}

	// Remove empty fields map
	if len(entry.Fields) == 0 {
		entry.Fields = nil
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(entry)
	if err != nil {
		// Fallback to simple logging if JSON marshaling fails
		l.output.Printf("[%s] %s: %s", level, l.component, message)
		return
	}

	l.output.Println(string(jsonData))
}

// Debug logs a debug message
func (l *Logger) Debug(ctx context.Context, message string, fields ...map[string]interface{}) {
	var f map[string]interface{}
	if len(fields) > 0 {
		f = fields[0]
	}
	l.log(ctx, DEBUG, message, f)
}

// Info logs an info message
func (l *Logger) Info(ctx context.Context, message string, fields ...map[string]interface{}) {
	var f map[string]interface{}
	if len(fields) > 0 {
		f = fields[0]
	}
	l.log(ctx, INFO, message, f)
}

// Warn logs a warning message
func (l *Logger) Warn(ctx context.Context, message string, fields ...map[string]interface{}) {
	var f map[string]interface{}
	if len(fields) > 0 {
		f = fields[0]
	}
	l.log(ctx, WARN, message, f)
}

// Error logs an error message
func (l *Logger) Error(ctx context.Context, message string, fields ...map[string]interface{}) {
	var f map[string]interface{}
	if len(fields) > 0 {
		f = fields[0]
	}
	l.log(ctx, ERROR, message, f)
}

// Fatal logs a fatal message and exits
func (l *Logger) Fatal(ctx context.Context, message string, fields ...map[string]interface{}) {
	var f map[string]interface{}
	if len(fields) > 0 {
		f = fields[0]
	}
	l.log(ctx, FATAL, message, f)
	os.Exit(1)
}

// WithFields creates a new logger with additional fields
func (l *Logger) WithFields(fields map[string]interface{}) *FieldLogger {
	return &FieldLogger{
		logger: l,
		fields: fields,
	}
}

// FieldLogger is a logger with pre-set fields
type FieldLogger struct {
	logger *Logger
	fields map[string]interface{}
}

// mergeFields merges the pre-set fields with additional fields
func (fl *FieldLogger) mergeFields(additional map[string]interface{}) map[string]interface{} {
	merged := make(map[string]interface{})
	
	// Copy pre-set fields
	for k, v := range fl.fields {
		merged[k] = v
	}
	
	// Add additional fields (they override pre-set fields)
	for k, v := range additional {
		merged[k] = v
	}
	
	return merged
}

// Debug logs a debug message with pre-set fields
func (fl *FieldLogger) Debug(ctx context.Context, message string, fields ...map[string]interface{}) {
	var f map[string]interface{}
	if len(fields) > 0 {
		f = fl.mergeFields(fields[0])
	} else {
		f = fl.fields
	}
	fl.logger.log(ctx, DEBUG, message, f)
}

// Info logs an info message with pre-set fields
func (fl *FieldLogger) Info(ctx context.Context, message string, fields ...map[string]interface{}) {
	var f map[string]interface{}
	if len(fields) > 0 {
		f = fl.mergeFields(fields[0])
	} else {
		f = fl.fields
	}
	fl.logger.log(ctx, INFO, message, f)
}

// Warn logs a warning message with pre-set fields
func (fl *FieldLogger) Warn(ctx context.Context, message string, fields ...map[string]interface{}) {
	var f map[string]interface{}
	if len(fields) > 0 {
		f = fl.mergeFields(fields[0])
	} else {
		f = fl.fields
	}
	fl.logger.log(ctx, WARN, message, f)
}

// Error logs an error message with pre-set fields
func (fl *FieldLogger) Error(ctx context.Context, message string, fields ...map[string]interface{}) {
	var f map[string]interface{}
	if len(fields) > 0 {
		f = fl.mergeFields(fields[0])
	} else {
		f = fl.fields
	}
	fl.logger.log(ctx, ERROR, message, f)
}

// Fatal logs a fatal message with pre-set fields and exits
func (fl *FieldLogger) Fatal(ctx context.Context, message string, fields ...map[string]interface{}) {
	var f map[string]interface{}
	if len(fields) > 0 {
		f = fl.mergeFields(fields[0])
	} else {
		f = fl.fields
	}
	fl.logger.log(ctx, FATAL, message, f)
	os.Exit(1)
}

// Global logger instances
var (
	CoordinatorLogger = NewLogger("coordinator")
	StorageLogger     = NewLogger("storage-node")
	ClientLogger      = NewLogger("client")
)

// Helper functions for common logging patterns

// LogOperation logs the start and end of an operation
func LogOperation(ctx context.Context, logger *Logger, operation string, fn func() error) error {
	start := time.Now()
	
	logger.Info(ctx, fmt.Sprintf("Starting %s", operation), map[string]interface{}{
		"operation": operation,
	})
	
	err := fn()
	duration := time.Since(start)
	
	if err != nil {
		logger.Error(ctx, fmt.Sprintf("Failed %s", operation), map[string]interface{}{
			"operation": operation,
			"duration":  duration,
			"error":     err,
		})
	} else {
		logger.Info(ctx, fmt.Sprintf("Completed %s", operation), map[string]interface{}{
			"operation": operation,
			"duration":  duration,
		})
	}
	
	return err
}

// LogFileOperation logs file-specific operations
func LogFileOperation(ctx context.Context, logger *Logger, operation, filename string, fn func() error) error {
	start := time.Now()
	
	logger.Info(ctx, fmt.Sprintf("Starting %s for file", operation), map[string]interface{}{
		"operation": operation,
		"filename":  filename,
	})
	
	err := fn()
	duration := time.Since(start)
	
	if err != nil {
		logger.Error(ctx, fmt.Sprintf("Failed %s for file", operation), map[string]interface{}{
			"operation": operation,
			"filename":  filename,
			"duration":  duration,
			"error":     err,
		})
	} else {
		logger.Info(ctx, fmt.Sprintf("Completed %s for file", operation), map[string]interface{}{
			"operation": operation,
			"filename":  filename,
			"duration":  duration,
		})
	}
	
	return err
}