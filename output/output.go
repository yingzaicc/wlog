package output

// Output is the interface for writing log data
type Output interface {
	// Write writes the data to the output
	Write(p []byte) (n int, err error)

	// Close closes the output (if applicable)
	Close() error
}
