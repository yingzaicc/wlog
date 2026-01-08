package formatter

import (
	"github.com/yingzai/wlog/api"
	"github.com/yingzai/wlog/level"
)

// Formatter is the interface for formatting log entries
type Formatter interface {
	Format(lvl level.Level, msg string, fields api.Fields) ([]byte, error)
}
