package main

import (
	"github.com/yingzai/wlog"
	"github.com/yingzai/wlog/formatter"
	"github.com/yingzai/wlog/level"
	"github.com/yingzai/wlog/output"
)

func main() {
	// Example 1: JSON formatter
	jsonLogger := wlog.New(
		wlog.WithFormatter(formatter.NewJSONFormatter()),
	)
	jsonLogger.Info("This will be formatted as JSON")
	jsonLogger.WithField("user_id", 12345).Info("User logged in")

	// Example 2: Console formatter with colors
	consoleLogger := wlog.New(
		wlog.WithFormatter(formatter.NewConsoleFormatter()),
	)
	consoleLogger.Info("This will have colors")
	consoleLogger.Warn("Warning message")
	consoleLogger.Error("Error message")

	// Example 3: File output
	fileLogger := wlog.New(
		wlog.WithOutput(output.MustFileOutput("app.log")),
	)
	fileLogger.Info("This will be written to app.log")
	fileLogger.WithField("module", "startup").Info("Application started")

	// Example 4: Multiple outputs (console + file)
	multiLogger := wlog.New(
		wlog.WithOutput(output.NewMultiOutput(
			output.NewStdoutOutput(),
			output.MustFileOutput("app.log"),
		)),
	)
	multiLogger.Info("This will be written to both console and file")

	// Example 5: Custom text formatter with custom timestamp format
	customFormatter := wlog.New(
		wlog.WithFormatter(&formatter.TextFormatter{
			TimestampFormat: "2006-01-02 15:04:05.000",
			FullTimestamp:   true,
		}),
	)
	customFormatter.Info("Custom timestamp format")

	// Example 6: All options combined
	advancedLogger := wlog.New(
		wlog.WithLevel(level.DebugLevel),
		wlog.WithFormatter(formatter.NewConsoleFormatter()),
		wlog.WithOutput(output.NewMultiOutput(
			output.NewStdoutOutput(),
			output.MustFileOutput("advanced.log"),
		)),
	)

	advancedLogger.Debug("Debug message with custom configuration")
	advancedLogger.WithFields(map[string]interface{}{
		"component": "database",
		"query":     "SELECT * FROM users",
		"duration":  "45ms",
	}).Info("Database query executed")
}
