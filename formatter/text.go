package formatter

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"github.com/yingzai/wlog/api"
	"github.com/yingzai/wlog/level"
)

// TextFormatter formats log entries as plain text
type TextFormatter struct {
	// TimestampFormat is the format for timestamp (default: "2006-01-02 15:04:05")
	TimestampFormat string
	// FullTimestamp enables full timestamp output
	FullTimestamp bool
	// ShowColor enables color output for terminal
	ShowColor bool
}

// NewTextFormatter creates a new TextFormatter with default settings
func NewTextFormatter() *TextFormatter {
	return &TextFormatter{
		TimestampFormat: "2006-01-02 15:04:05",
		FullTimestamp:   true,
		ShowColor:       false,
	}
}

// Format formats a log entry as text
func (f *TextFormatter) Format(lvl level.Level, msg string, fields api.Fields) ([]byte, error) {
	var buf bytes.Buffer

	// Add timestamp if enabled
	if f.FullTimestamp {
		buf.WriteString(time.Now().Format(f.TimestampFormat))
		buf.WriteString(" ")
	}

	// Add level
	buf.WriteString(fmt.Sprintf("[%s] ", lvl.String()))

	// Add message
	buf.WriteString(msg)

	// Add fields if any
	if len(fields) > 0 {
		buf.WriteString(" ")
		f.writeFields(&buf, fields)
	}

	buf.WriteString("\n")
	return buf.Bytes(), nil
}

// writeFields writes fields to the buffer
func (f *TextFormatter) writeFields(buf *bytes.Buffer, fields api.Fields) {
	buf.WriteString("(")
	first := true
	for k, v := range fields {
		if !first {
			buf.WriteString(" ")
		}
		buf.WriteString(fmt.Sprintf("%s=%v", k, v))
		first = false
	}
	buf.WriteString(")")
}

// colors for terminal output
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorYellow = "\033[33m"
	colorGreen  = "\033[32m"
	colorCyan   = "\033[36m"
)

// levelColor returns the color for a given level
func levelColor(lvl level.Level) string {
	switch lvl {
	case level.ErrorLevel, level.FatalLevel:
		return colorRed
	case level.WarnLevel:
		return colorYellow
	case level.InfoLevel:
		return colorGreen
	case level.DebugLevel, level.TraceLevel:
		return colorCyan
	default:
		return colorReset
	}
}

// stripColor removes ANSI color codes from a string
func stripColor(s string) string {
	var result strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\033' {
			// Skip escape sequence
			for i < len(s) && s[i] != 'm' {
				i++
			}
			continue
		}
		result.WriteByte(s[i])
	}
	return result.String()
}
