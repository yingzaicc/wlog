package formatter

import (
	"encoding/json"
	"time"

	"github.com/yingzai/wlog/api"
	"github.com/yingzai/wlog/level"
)

// JSONFormatter formats log entries as JSON
type JSONFormatter struct {
	// TimestampFormat is the format for timestamp (default: RFC3339)
	TimestampFormat string
	// DisableTimestamp disables timestamp output
	DisableTimestamp bool
}

// NewJSONFormatter creates a new JSONFormatter with default settings
func NewJSONFormatter() *JSONFormatter {
	return &JSONFormatter{
		TimestampFormat: time.RFC3339,
	}
}

// Format formats a log entry as JSON
func (f *JSONFormatter) Format(lvl level.Level, msg string, fields api.Fields) ([]byte, error) {
	data := make(map[string]interface{})

	// Add timestamp if not disabled
	if !f.DisableTimestamp {
		data["timestamp"] = time.Now().Format(f.TimestampFormat)
	}

	// Add level and message
	data["level"] = lvl.String()
	data["message"] = msg

	// Add fields
	for k, v := range fields {
		data[k] = v
	}

	// Marshal to JSON
	return json.Marshal(data)
}
