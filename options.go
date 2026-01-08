package wlog

import (
	"github.com/yingzai/wlog/formatter"
	"github.com/yingzai/wlog/level"
	"github.com/yingzai/wlog/output"
)

// Option is a function that configures the logger
type Option func(*Config)

// WithLevel sets the log level
func WithLevel(lvl level.Level) Option {
	return func(cfg *Config) {
		cfg.Level = lvl
	}
}

// WithFormatter sets the formatter
func WithFormatter(fmtr formatter.Formatter) Option {
	return func(cfg *Config) {
		cfg.Formatter = fmtr
	}
}

// WithOutput sets the output
func WithOutput(out output.Output) Option {
	return func(cfg *Config) {
		cfg.Output = out
	}
}
