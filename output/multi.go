package output

import (
	"sync"
)

// MultiOutput writes to multiple outputs
type MultiOutput struct {
	outputs []Output
	mu      sync.Mutex
}

// NewMultiOutput creates a new multi-output from the given outputs
func NewMultiOutput(outputs ...Output) *MultiOutput {
	return &MultiOutput{
		outputs: outputs,
	}
}

// Write writes to all outputs
func (m *MultiOutput) Write(p []byte) (n int, err error) {
	if m == nil {
		return len(p), nil
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	// Write to all outputs
	for _, output := range m.outputs {
		if output != nil {
			_, writeErr := output.Write(p)
			if writeErr != nil && err == nil {
				err = writeErr
			}
		}
	}

	return len(p), err
}

// Close closes all outputs
func (m *MultiOutput) Close() error {
	if m == nil {
		return nil
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	var firstErr error
	for _, output := range m.outputs {
		if output != nil {
			if err := output.Close(); err != nil && firstErr == nil {
				firstErr = err
			}
		}
	}

	return firstErr
}

// AddOutput adds an output to the multi-output
func (m *MultiOutput) AddOutput(output Output) {
	if m == nil {
		return
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	m.outputs = append(m.outputs, output)
}
