package output

import (
	"fmt"
	"os"
	"sync"
)

// StdoutOutput writes to standard output
type StdoutOutput struct {
	mu sync.Mutex
}

// NewStdoutOutput creates a new StdoutOutput
func NewStdoutOutput() *StdoutOutput {
	return &StdoutOutput{}
}

// Write writes to stdout
func (o *StdoutOutput) Write(p []byte) (n int, err error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return os.Stdout.Write(p)
}

// Close closes the output (no-op for stdout)
func (o *StdoutOutput) Close() error {
	return nil
}

// StderrOutput writes to standard error
type StderrOutput struct {
	mu sync.Mutex
}

// NewStderrOutput creates a new StderrOutput
func NewStderrOutput() *StderrOutput {
	return &StderrOutput{}
}

// Write writes to stderr
func (o *StderrOutput) Write(p []byte) (n int, err error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return os.Stderr.Write(p)
}

// Close closes the output (no-op for stderr)
func (o *StderrOutput) Close() error {
	return nil
}

// ConsoleOutput creates a new stdout output (alias for backward compatibility)
func ConsoleOutput() *StdoutOutput {
	return NewStdoutOutput()
}

// WriterOutput adapts an io.Writer to an Output
type WriterOutput struct {
	writer interface {
		Write(p []byte) (n int, err error)
	}
}

// NewWriterOutput creates a new WriterOutput from any io.Writer
func NewWriterOutput(w interface {
	Write(p []byte) (n int, err error)
}) *WriterOutput {
	return &WriterOutput{writer: w}
}

// Write writes to the underlying writer
func (o *WriterOutput) Write(p []byte) (n int, err error) {
	return o.writer.Write(p)
}

// Close closes the output (no-op unless writer implements Closer)
func (o *WriterOutput) Close() error {
	if closer, ok := o.writer.(interface{ Close() error }); ok {
		return closer.Close()
	}
	return nil
}

// FileOutput writes to a file
type FileOutput struct {
	file     *os.File
	filename string
	mu       sync.Mutex
}

// NewFileOutput creates a new file output
func NewFileOutput(filename string) (*FileOutput, error) {
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}

	return &FileOutput{
		file:     file,
		filename: filename,
	}, nil
}

// MustFileOutput creates a new file output and panics on error
func MustFileOutput(filename string) *FileOutput {
	output, err := NewFileOutput(filename)
	if err != nil {
		panic(err)
	}
	return output
}

// Write writes to the file
func (o *FileOutput) Write(p []byte) (n int, err error) {
	if o == nil || o.file == nil {
		return 0, nil
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.file.Write(p)
}

// Close closes the file
func (o *FileOutput) Close() error {
	if o == nil || o.file == nil {
		return nil
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.file.Close()
}

// Sync flushes the file to disk
func (o *FileOutput) Sync() error {
	if o == nil || o.file == nil {
		return nil
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.file.Sync()
}
