package level

// Level represents the log severity level
type Level int

const (
	// TraceLevel is the lowest log level
	TraceLevel Level = iota
	// DebugLevel is for debug messages
	DebugLevel
	// InfoLevel is for general informational messages
	InfoLevel
	// WarnLevel is for warning messages
	WarnLevel
	// ErrorLevel is for error messages
	ErrorLevel
	// FatalLevel is for fatal messages that will exit the program
	FatalLevel
)

// String returns the string representation of the log level
func (l Level) String() string {
	switch l {
	case TraceLevel:
		return "TRACE"
	case DebugLevel:
		return "DEBUG"
	case InfoLevel:
		return "INFO"
	case WarnLevel:
		return "WARN"
	case ErrorLevel:
		return "ERROR"
	case FatalLevel:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

// ParseLevel parses a string into a Level
func ParseLevel(level string) (Level, error) {
	switch level {
	case "TRACE", "trace":
		return TraceLevel, nil
	case "DEBUG", "debug":
		return DebugLevel, nil
	case "INFO", "info":
		return InfoLevel, nil
	case "WARN", "warn":
		return WarnLevel, nil
	case "ERROR", "error":
		return ErrorLevel, nil
	case "FATAL", "fatal":
		return FatalLevel, nil
	default:
		return InfoLevel, &unknownLevelError{level: level}
	}
}

// unknownLevelError is returned when an unknown level string is parsed
type unknownLevelError struct {
	level string
}

func (e *unknownLevelError) Error() string {
	return "unknown log level: " + e.level
}
