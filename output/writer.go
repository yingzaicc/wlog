package output

import (
	"io"
)

// WriterOutput adapts an io.Writer to an Output
type writerOutput struct {
	writer io.Writer
}

// NewWriterOutput creates a new WriterOutput from an io.Writer
func NewWriterOutputFromWriter(w io.Writer) Output {
	return &writerOutput{writer: w}
}

// Write writes to the underlying writer
func (o *writerOutput) Write(p []byte) (n int, err error) {
	return o.writer.Write(p)
}

// Close is a no-op for io.Writer
func (o *writerOutput) Close() error {
	return nil
}

// Writer returns an io.Writer from an Output
func Writer(o Output) io.Writer {
	return &outputWriter{output: o}
}

type outputWriter struct {
	output Output
}

func (w *outputWriter) Write(p []byte) (n int, err error) {
	return w.output.Write(p)
}
