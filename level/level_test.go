package level

import (
	"testing"
)

func TestLevelString(t *testing.T) {
	tests := []struct {
		level    Level
		expected string
	}{
		{TraceLevel, "TRACE"},
		{DebugLevel, "DEBUG"},
		{InfoLevel, "INFO"},
		{WarnLevel, "WARN"},
		{ErrorLevel, "ERROR"},
		{FatalLevel, "FATAL"},
		{Level(999), "UNKNOWN"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			if got := tt.level.String(); got != tt.expected {
				t.Errorf("Level.String() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestParseLevel(t *testing.T) {
	tests := []struct {
		name     string
		level    string
		expected Level
		wantErr  bool
	}{
		{"trace uppercase", "TRACE", TraceLevel, false},
		{"trace lowercase", "trace", TraceLevel, false},
		{"debug uppercase", "DEBUG", DebugLevel, false},
		{"debug lowercase", "debug", DebugLevel, false},
		{"info uppercase", "INFO", InfoLevel, false},
		{"info lowercase", "info", InfoLevel, false},
		{"warn uppercase", "WARN", WarnLevel, false},
		{"warn lowercase", "warn", WarnLevel, false},
		{"error uppercase", "ERROR", ErrorLevel, false},
		{"error lowercase", "error", ErrorLevel, false},
		{"fatal uppercase", "FATAL", FatalLevel, false},
		{"fatal lowercase", "fatal", FatalLevel, false},
		{"unknown level", "UNKNOWN", InfoLevel, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseLevel(tt.level)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseLevel() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.expected {
				t.Errorf("ParseLevel() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestLevelComparison(t *testing.T) {
	tests := []struct {
		name     string
		level1   Level
		level2   Level
		expected bool
	}{
		{"trace < debug", TraceLevel, DebugLevel, true},
		{"debug < info", DebugLevel, InfoLevel, true},
		{"info < warn", InfoLevel, WarnLevel, true},
		{"warn < error", WarnLevel, ErrorLevel, true},
		{"error < fatal", ErrorLevel, FatalLevel, true},
		{"info == info", InfoLevel, InfoLevel, false},
		{"warn > debug", WarnLevel, DebugLevel, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.level1 < tt.level2
			if got != tt.expected {
				t.Errorf("Level comparison failed: %v < %v = %v, want %v",
					tt.level1, tt.level2, got, tt.expected)
			}
		})
	}
}
