package formatter

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/yingzai/wlog/api"
	"github.com/yingzai/wlog/level"
)

func TestTextFormatter(t *testing.T) {
	formatter := NewTextFormatter()

	tests := []struct {
		name     string
		level    level.Level
		msg      string
		fields   api.Fields
		contains []string
	}{
		{
			name:     "basic message",
			level:    level.InfoLevel,
			msg:      "test message",
			fields:   nil,
			contains: []string{"[INFO]", "test message"},
		},
		{
			name:     "message with fields",
			level:    level.DebugLevel,
			msg:      "debug message",
			fields:   api.Fields{"key": "value"},
			contains: []string{"[DEBUG]", "debug message", "key=value"},
		},
		{
			name:  "message with multiple fields",
			level: level.WarnLevel,
			msg:   "warning message",
			fields: api.Fields{
				"user_id": 123,
				"action":  "login",
			},
			contains: []string{"[WARN]", "warning message", "user_id=123", "action=login"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, err := formatter.Format(tt.level, tt.msg, tt.fields)
			if err != nil {
				t.Fatalf("Format() error = %v", err)
			}

			outputStr := string(output)
			for _, contain := range tt.contains {
				if !strings.Contains(outputStr, contain) {
					t.Errorf("Format() output = %v, does not contain %v", outputStr, contain)
				}
			}
		})
	}
}

func TestJSONFormatter(t *testing.T) {
	formatter := NewJSONFormatter()

	tests := []struct {
		name    string
		level   level.Level
		msg     string
		fields  api.Fields
		checkFn func(t *testing.T, data map[string]interface{})
	}{
		{
			name:  "basic message",
			level: level.InfoLevel,
			msg:   "test message",
			fields: api.Fields{
				"key": "value",
			},
			checkFn: func(t *testing.T, data map[string]interface{}) {
				if data["level"] != "INFO" {
					t.Errorf("Expected level INFO, got %v", data["level"])
				}
				if data["message"] != "test message" {
					t.Errorf("Expected message 'test message', got %v", data["message"])
				}
				if data["key"] != "value" {
					t.Errorf("Expected key 'value', got %v", data["key"])
				}
			},
		},
		{
			name:  "message with multiple fields",
			level: level.ErrorLevel,
			msg:   "error occurred",
			fields: api.Fields{
				"user_id": 123,
				"error":   "database error",
			},
			checkFn: func(t *testing.T, data map[string]interface{}) {
				if data["level"] != "ERROR" {
					t.Errorf("Expected level ERROR, got %v", data["level"])
				}
				if data["user_id"] != float64(123) {
					t.Errorf("Expected user_id 123, got %v", data["user_id"])
				}
				if data["error"] != "database error" {
					t.Errorf("Expected error 'database error', got %v", data["error"])
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, err := formatter.Format(tt.level, tt.msg, tt.fields)
			if err != nil {
				t.Fatalf("Format() error = %v", err)
			}

			var data map[string]interface{}
			if err := json.Unmarshal(output, &data); err != nil {
				t.Fatalf("Failed to unmarshal JSON: %v", err)
			}

			if tt.checkFn != nil {
				tt.checkFn(t, data)
			}
		})
	}
}

func TestConsoleFormatter(t *testing.T) {
	formatter := NewConsoleFormatter()

	output, err := formatter.Format(level.InfoLevel, "test message", nil)
	if err != nil {
		t.Fatalf("Format() error = %v", err)
	}

	outputStr := string(output)
	if !strings.Contains(outputStr, "[INFO]") {
		t.Errorf("ConsoleFormatter output does not contain [INFO]: %v", outputStr)
	}
	if !strings.Contains(outputStr, "test message") {
		t.Errorf("ConsoleFormatter output does not contain message: %v", outputStr)
	}
}
