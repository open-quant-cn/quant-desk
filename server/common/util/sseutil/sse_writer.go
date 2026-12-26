package sseutil

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"
)

// SSEWriter handles Server-Sent Events formatting for OpenAI streaming responses
type SSEWriter struct {
	writer       io.Writer
	writeTimeout time.Duration // Optional write timeout
	maxDuration  time.Duration // Maximum total duration for keep-alive
}

// SSEWriterOption is a functional option for configuring SSEWriter
type SSEWriterOption func(*SSEWriter)

// WithWriteTimeout sets a timeout for individual write operations
func WithWriteTimeout(timeout time.Duration) SSEWriterOption {
	return func(w *SSEWriter) {
		w.writeTimeout = timeout
	}
}

// WithMaxDuration sets the maximum duration for keep-alive to run
func WithMaxDuration(duration time.Duration) SSEWriterOption {
	return func(w *SSEWriter) {
		w.maxDuration = duration
	}
}

// NewSSEWriter creates a new SSE writer with optional configuration
func NewSSEWriter(w io.Writer, opts ...SSEWriterOption) *SSEWriter {
	writer := &SSEWriter{
		writer:       w,
		writeTimeout: 0, // No timeout by default
		maxDuration:  0, // No max duration by default
	}

	for _, opt := range opts {
		opt(writer)
	}

	return writer
}

// WriteData writes any JSON-marshallable data as an SSE event
func (w *SSEWriter) WriteData(data interface{}) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	_, err = fmt.Fprintf(w.writer, "data: %s\n\n", jsonData)
	return err
}

// WriteDataWithContext writes data with context support for cancellation
func (w *SSEWriter) WriteDataWithContext(ctx context.Context, data interface{}) error {
	// Check if context is already cancelled
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	// Marshal data
	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	// If write timeout is set, create a timeout context
	if w.writeTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, w.writeTimeout)
		defer cancel()
	}

	// Create a channel for write operation
	errChan := make(chan error, 1)
	go func() {
		_, writeErr := fmt.Fprintf(w.writer, "data: %s\n\n", jsonData)
		errChan <- writeErr
	}()

	// Wait for write to complete or context cancellation
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-errChan:
		return err
	}
}

// WriteDone writes the [DONE] message to indicate stream completion
func (w *SSEWriter) WriteDone() error {
	_, err := fmt.Fprintf(w.writer, "data: [DONE]\n\n")
	return err
}

// WriteDoneWithContext writes the [DONE] message with context support
func (w *SSEWriter) WriteDoneWithContext(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	errChan := make(chan error, 1)
	go func() {
		_, err := fmt.Fprintf(w.writer, "data: [DONE]\n\n")
		errChan <- err
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-errChan:
		return err
	}
}

// WriteError writes an error as an SSE event
func (w *SSEWriter) WriteError(err error) error {
	errorData := map[string]interface{}{
		"error": map[string]string{
			"message": err.Error(),
			"type":    "stream_error",
		},
	}

	data, marshalErr := json.Marshal(errorData)
	if marshalErr != nil {
		return fmt.Errorf("failed to marshal error: %w", marshalErr)
	}

	_, writeErr := fmt.Fprintf(w.writer, "data: %s\n\n", data)
	return writeErr
}

// WriteErrorWithContext writes an error with context support
func (w *SSEWriter) WriteErrorWithContext(ctx context.Context, err error) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	errorData := map[string]interface{}{
		"error": map[string]string{
			"message": err.Error(),
			"type":    "stream_error",
		},
	}

	data, marshalErr := json.Marshal(errorData)
	if marshalErr != nil {
		return fmt.Errorf("failed to marshal error: %w", marshalErr)
	}

	errChan := make(chan error, 1)
	go func() {
		_, writeErr := fmt.Fprintf(w.writer, "data: %s\n\n", data)
		errChan <- writeErr
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-errChan:
		return err
	}
}

// Flush flushes the writer if it implements http.Flusher
func (w *SSEWriter) Flush() {
	if flusher, ok := w.writer.(interface{ Flush() }); ok {
		flusher.Flush()
	}
}

// FlushWithContext flushes the writer with context support
func (w *SSEWriter) FlushWithContext(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	if flusher, ok := w.writer.(interface{ Flush() }); ok {
		// Flush in goroutine to allow cancellation
		done := make(chan struct{})
		go func() {
			flusher.Flush()
			close(done)
		}()

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-done:
			return nil
		}
	}

	return nil
}
