package wlog

import (
	"github.com/yingzai/wlog/api"
	"github.com/yingzai/wlog/level"
)

// Logger is the interface for logging operations
type Logger interface {
	// Log methods for different levels
	Trace(msg string)
	Debug(msg string)
	Info(msg string)
	Warn(msg string)
	Error(msg string)
	Fatal(msg string)

	// Structured logging with fields
	WithField(key string, value interface{}) Logger
	WithFields(fields api.Fields) Logger
}

// Entry represents a single log entry
type Entry struct {
	Logger    Logger
	Level     level.Level
	Message   string
	Fields    api.Fields
	Timestamp string
	File      string
	Line      int
}

// Format returns the formatted log entry
func (e *Entry) Format() string {
	// This will be implemented by formatters
	return ""
}
