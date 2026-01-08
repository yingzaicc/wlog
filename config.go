package wlog

import (
	"github.com/yingzai/wlog/formatter"
	"github.com/yingzai/wlog/level"
	"github.com/yingzai/wlog/output"
)

// Config holds the configuration for the logger
type Config struct {
	Level     level.Level
	Formatter formatter.Formatter
	Output    output.Output
}

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
	return &Config{
		Level:     level.InfoLevel,
		Formatter: formatter.NewTextFormatter(),
		Output:    output.NewStdoutOutput(),
	}
}
