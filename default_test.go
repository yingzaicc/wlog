package wlog

import (
	"bytes"
	"strings"
	"testing"

	"github.com/yingzai/wlog/api"
	"github.com/yingzai/wlog/level"
)

type mockOutput struct {
	buf bytes.Buffer
}

func (m *mockOutput) Write(p []byte) (n int, err error) {
	return m.buf.Write(p)
}

func (m *mockOutput) Close() error {
	return nil
}

func (m *mockOutput) String() string {
	return m.buf.String()
}

func TestNewLogger(t *testing.T) {
	logger := New()
	if logger == nil {
		t.Fatal("New() returned nil logger")
	}
}

func TestLoggerWithLevel(t *testing.T) {
	mock := &mockOutput{}
	logger := New(
		WithLevel(level.WarnLevel),
		WithOutput(&writerOutput{writer: mock}),
	)

	logger.Debug("debug message")
	logger.Info("info message")
	logger.Warn("warn message")
	logger.Error("error message")

	output := mock.String()
	if strings.Contains(output, "debug message") {
		t.Error("Debug message should not be logged at Warn level")
	}
	if strings.Contains(output, "info message") {
		t.Error("Info message should not be logged at Warn level")
	}
	if !strings.Contains(output, "warn message") {
		t.Error("Warn message should be logged")
	}
	if !strings.Contains(output, "error message") {
		t.Error("Error message should be logged")
	}
}

func TestLoggerWithFields(t *testing.T) {
	mock := &mockOutput{}
	logger := New(
		WithOutput(&writerOutput{writer: mock}),
	)

	logger.WithField("user_id", 123).Info("user logged in")
	logger.WithFields(api.Fields{
		"action": "purchase",
		"item":   "book",
	}).Info("purchase made")

	output := mock.String()
	if !strings.Contains(output, "user_id=123") {
		t.Error("Output should contain user_id field")
	}
	if !strings.Contains(output, "action=purchase") {
		t.Error("Output should contain action field")
	}
	if !strings.Contains(output, "item=book") {
		t.Error("Output should contain item field")
	}
}

func TestLoggerChaining(t *testing.T) {
	mock := &mockOutput{}
	logger := New(
		WithOutput(&writerOutput{writer: mock}),
	)

	logger.WithField("module", "auth").
		WithField("user_id", 123).
		Info("authentication successful")

	output := mock.String()
	if !strings.Contains(output, "module=auth") {
		t.Error("Output should contain module field")
	}
	if !strings.Contains(output, "user_id=123") {
		t.Error("Output should contain user_id field")
	}
	if !strings.Contains(output, "authentication successful") {
		t.Error("Output should contain message")
	}
}

func TestStandardLogger(t *testing.T) {
	// Test standard logger functions
	SetStd(New(
		WithLevel(level.InfoLevel),
	))

	Info("standard logger info")
	Debug("standard logger debug")

	// These should not panic
	Trace("trace message")
	Warn("warning message")
	Error("error message")
}

func TestLoggerLevels(t *testing.T) {
	mock := &mockOutput{}
	logger := New(
		WithLevel(level.TraceLevel),
		WithOutput(&writerOutput{writer: mock}),
	)

	logger.Trace("trace")
	logger.Debug("debug")
	logger.Info("info")
	logger.Warn("warn")
	logger.Error("error")

	output := mock.String()
	expectedLevels := []string{"[TRACE]", "[DEBUG]", "[INFO]", "[WARN]", "[ERROR]"}
	for _, level := range expectedLevels {
		if !strings.Contains(output, level) {
			t.Errorf("Output should contain %s", level)
		}
	}
}

type writerOutput struct {
	writer interface {
		Write(p []byte) (n int, err error)
	}
}

func (o *writerOutput) Write(p []byte) (n int, err error) {
	return o.writer.Write(p)
}

func (o *writerOutput) Close() error {
	return nil
}
