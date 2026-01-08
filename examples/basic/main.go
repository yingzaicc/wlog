package main

import (
	"github.com/yingzai/wlog"
	"github.com/yingzai/wlog/level"
)

func main() {
	// Example 1: Basic usage with default logger
	wlog.Info("Application started")

	// Example 2: Different log levels
	wlog.Trace("This is a trace message")
	wlog.Debug("This is a debug message")
	wlog.Info("This is an info message")
	wlog.Warn("This is a warning message")
	wlog.Error("This is an error message")

	// Example 3: Structured logging with fields
	wlog.WithField("user_id", 12345).Info("User logged in")
	wlog.WithField("ip", "192.168.1.1").WithField("action", "login").Info("User action")

	// Example 4: Multiple fields
	wlog.WithFields(map[string]interface{}{
		"user_id": 12345,
		"action":  "purchase",
		"item":    "book",
		"price":   29.99,
	}).Info("User made a purchase")

	// Example 5: Custom logger with specific level
	logger := wlog.New(wlog.WithLevel(level.DebugLevel))
	logger.Debug("This debug message will be visible")
	logger.Trace("This trace message won't be visible (level is set to Debug)")

	// Example 6: Chaining with fields
	wlog.WithField("module", "auth").
		WithField("user_id", 12345).
		WithField("ip", "127.0.0.1").
		Info("User authentication successful")
}
