package wlog

import (
	"fmt"
	"os"
	"runtime"

	"github.com/yingzai/wlog/api"
	"github.com/yingzai/wlog/formatter"
	"github.com/yingzai/wlog/level"
	"github.com/yingzai/wlog/output"
)

// defaultLogger is the default implementation of Logger
type defaultLogger struct {
	config *Config
	fields api.Fields
}

// New creates a new logger with optional configuration
func New(opts ...Option) Logger {
	config := DefaultConfig()
	for _, opt := range opts {
		opt(config)
	}

	return &defaultLogger{
		config: config,
		fields: make(api.Fields),
	}
}

// NewWithFormatter creates a new logger with a specific formatter
func NewWithFormatter(fmtr formatter.Formatter) Logger {
	return New(WithFormatter(fmtr))
}

// NewWithOutput creates a new logger with a specific output
func NewWithOutput(out output.Output) Logger {
	return New(WithOutput(out))
}

// NewWithLevel creates a new logger with a specific level
func NewWithLevel(lvl level.Level) Logger {
	return New(WithLevel(lvl))
}

// Log logs a message at the specified level
func (l *defaultLogger) log(lvl level.Level, msg string) {
	// Check if the level should be logged
	if lvl < l.config.Level {
		return
	}

	// Get caller information (for future use)
	_, _, _, _ = runtime.Caller(2)


	// Format the log entry
	formatted, err := l.config.Formatter.Format(lvl, msg, l.fields)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to format log: %v\n", err)
		return
	}

	// Write to output
	if l.config.Output != nil {
		_, err = l.config.Output.Write(formatted)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to write log: %v\n", err)
		}
	}

	// Exit if fatal level
	if lvl == level.FatalLevel {
		os.Exit(1)
	}
}

// Trace logs a trace message
func (l *defaultLogger) Trace(msg string) {
	l.log(level.TraceLevel, msg)
}

// Debug logs a debug message
func (l *defaultLogger) Debug(msg string) {
	l.log(level.DebugLevel, msg)
}

// Info logs an info message
func (l *defaultLogger) Info(msg string) {
	l.log(level.InfoLevel, msg)
}

// Warn logs a warning message
func (l *defaultLogger) Warn(msg string) {
	l.log(level.WarnLevel, msg)
}

// Error logs an error message
func (l *defaultLogger) Error(msg string) {
	l.log(level.ErrorLevel, msg)
}

// Fatal logs a fatal message and exits
func (l *defaultLogger) Fatal(msg string) {
	l.log(level.FatalLevel, msg)
}

// WithField adds a single field to the logger
func (l *defaultLogger) WithField(key string, value interface{}) Logger {
	newFields := make(api.Fields)
	// Copy existing fields
	for k, v := range l.fields {
		newFields[k] = v
	}
	// Add new field
	newFields[key] = value

	return &defaultLogger{
		config: l.config,
		fields: newFields,
	}
}

// WithFields adds multiple fields to the logger
func (l *defaultLogger) WithFields(fields api.Fields) Logger {
	newFields := make(api.Fields)
	// Copy existing fields
	for k, v := range l.fields {
		newFields[k] = v
	}
	// Add new fields
	for k, v := range fields {
		newFields[k] = v
	}

	return &defaultLogger{
		config: l.config,
		fields: newFields,
	}
}

// Close closes the logger and releases resources
func (l *defaultLogger) Close() error {
	if l.config.Output != nil {
		return l.config.Output.Close()
	}
	return nil
}

// global logger instance
var std Logger = New()

// SetStd sets the standard logger
func SetStd(l Logger) {
	std = l
}

// Std returns the standard logger
func Std() Logger {
	return std
}

// Trace logs a trace message with the standard logger
func Trace(msg string) {
	std.Trace(msg)
}

// Debug logs a debug message with the standard logger
func Debug(msg string) {
	std.Debug(msg)
}

// Info logs an info message with the standard logger
func Info(msg string) {
	std.Info(msg)
}

// Warn logs a warning message with the standard logger
func Warn(msg string) {
	std.Warn(msg)
}

// Error logs an error message with the standard logger
func Error(msg string) {
	std.Error(msg)
}

// Fatal logs a fatal message with the standard logger and exits
func Fatal(msg string) {
	std.Fatal(msg)
}

// WithField adds a field to the standard logger
func WithField(key string, value interface{}) Logger {
	return std.WithField(key, value)
}

// WithFields adds fields to the standard logger
func WithFields(fields api.Fields) Logger {
	return std.WithFields(fields)
}
