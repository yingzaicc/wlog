package formatter

import (
	"github.com/yingzai/wlog/api"
	"github.com/yingzai/wlog/level"
)

// ConsoleFormatter formats log entries for console output with colors
type ConsoleFormatter struct {
	// TimestampFormat is the format for timestamp
	TimestampFormat string
	// FullTimestamp enables full timestamp output
	FullTimestamp bool
}

// NewConsoleFormatter creates a new ConsoleFormatter with default settings
func NewConsoleFormatter() *ConsoleFormatter {
	return &ConsoleFormatter{
		TimestampFormat: "2006-01-02 15:04:05",
		FullTimestamp:   true,
	}
}

// Format formats a log entry with colors for console output
func (f *ConsoleFormatter) Format(lvl level.Level, msg string, fields api.Fields) ([]byte, error) {
	// Create a TextFormatter with colors enabled
	textFormatter := &TextFormatter{
		TimestampFormat: f.TimestampFormat,
		FullTimestamp:   f.FullTimestamp,
		ShowColor:       true,
	}

	// Format using TextFormatter
	data, err := textFormatter.Format(lvl, msg, fields)
	if err != nil {
		return nil, err
	}

	// Add colors
	color := levelColor(lvl)
	result := string(data)
	if len(result) > 0 {
		// Find the level position and wrap with color
		levelStr := "[" + lvl.String() + "]"
		levelPos := findString(result, levelStr)
		if levelPos >= 0 {
			result = result[:levelPos] +
				color +
				result[levelPos:levelPos+len(levelStr)] +
				colorReset +
				result[levelPos+len(levelStr):]
		}
	}

	return []byte(result), nil
}

// findString finds the position of a substring in a string
func findString(s, substr string) int {
	return indexOf(s, substr)
}

// indexOf returns the index of the first occurrence of substr in s
func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
