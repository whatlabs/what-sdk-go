// Copyright (c) 2026 WhatLabs

package logger

import (
	"fmt"
	"os"
	"sync"
)

// AsyncLogger wraps a Logger to provide asynchronous logging.
// Log entries are queued and written in a background goroutine.
type AsyncLogger struct {
	logger *Logger
	rt     *asyncRuntime
}

type asyncRuntime struct {
	queue     chan *Entry
	wg        *sync.WaitGroup
	done      chan struct{}
	closeOnce sync.Once
	stopped   chan struct{}
	writer    *Logger
}

// NewAsyncLogger creates a new async logger that wraps the given logger.
// Log entries are queued and written in a background goroutine for non-blocking logging.
//
// Input:
//   - logger: The base logger instance to wrap
//   - queueSize: Size of the log entry queue (if <= 0, defaults to 100)
//
// Output:
//   - *AsyncLogger: A new async logger instance
//
// Example:
//
//	baseLogger := NewLogger(config, outputs)
//	asyncLogger := NewAsyncLogger(baseLogger, 200)
//	asyncLogger.Info("Non-blocking log message")
func NewAsyncLogger(logger *Logger, queueSize int) *AsyncLogger {
	if queueSize <= 0 {
		queueSize = 100 // Default queue size
	}

	rt := &asyncRuntime{
		queue:   make(chan *Entry, queueSize),
		wg:      &sync.WaitGroup{},
		done:    make(chan struct{}),
		stopped: make(chan struct{}),
		writer:  logger,
	}

	al := &AsyncLogger{
		logger: logger,
		rt:     rt,
	}

	rt.wg.Add(1)
	go al.worker()

	return al
}

func (al *AsyncLogger) worker() {
	defer al.rt.wg.Done()

	for {
		select {
		case entry := <-al.rt.queue:
			if entry == nil {
				return
			}
			al.rt.writer.writeEntry(entry)
		case <-al.rt.done:
			al.drainQueue()
			close(al.rt.stopped)
			return
		}
	}
}

func (al *AsyncLogger) drainQueue() {
	for {
		select {
		case entry := <-al.rt.queue:
			if entry == nil {
				return
			}
			al.rt.writer.writeEntry(entry)
		default:
			return
		}
	}
}

func (al *AsyncLogger) log(level Level, skipOffset int, msg string, fields ...Field) {
	entry := al.logger.createEntry(level, asyncCallerSkipDelta+skipOffset, msg, fields)
	if entry == nil {
		return
	}

	select {
	case al.rt.queue <- entry:
	case <-al.rt.done:
		al.rt.writer.writeEntry(entry)
	default:
		al.rt.writer.writeEntry(entry)
	}
}

// Debug logs a message at debug level asynchronously.
//
// Input:
//   - args: Variadic arguments to log (can be message string or key-value pairs)
//
// Output:
//   - None
//
// Example:
//
//	asyncLogger.Debug("Debug message")
//	asyncLogger.Debug("Processing user", "user_id", 12345, "action", "create")
func (al *AsyncLogger) Debug(args ...any) {
	msg, fields := al.logger.formatArgs(args...)
	al.log(LevelDebug, 1, msg, fields...)
}

// Debugf logs a formatted message at debug level asynchronously using Printf-style formatting.
//
// Input:
//   - template: Format string (Printf-style)
//   - args: Arguments for the format string (variadic any)
//
// Output:
//   - None
//
// Example:
//
//	asyncLogger.Debugf("Processing user %s with id %d", "john", 12345)
func (al *AsyncLogger) Debugf(template string, args ...any) {
	msg := fmt.Sprintf(template, args...)
	al.log(LevelDebug, 1, msg)
}

// Debugw logs a message with structured key-value pairs at debug level asynchronously.
//
// Input:
//   - msg: Log message
//   - keysAndValues: Alternating keys and values for structured logging (variadic any)
//
// Output:
//   - None
//
// Example:
//
//	asyncLogger.Debugw("Request received", "method", "GET", "path", "/api/users", "ip", "192.168.1.1")
func (al *AsyncLogger) Debugw(msg string, keysAndValues ...any) {
	fsp, n := al.logger.parseKeysAndValues(keysAndValues...)
	if fsp != nil {
		al.log(LevelDebug, 1, msg, (*fsp)[:n]...)
		putFieldSlice(fsp)
	} else {
		al.log(LevelDebug, 1, msg)
	}
}

// Info logs a message at info level asynchronously.
//
// Input:
//   - args: Variadic arguments to log (can be message string or key-value pairs)
//
// Output:
//   - None
//
// Example:
//
//	asyncLogger.Info("Application started")
//	asyncLogger.Info("User created", "user_id", 12345, "email", "user@example.com")
func (al *AsyncLogger) Info(args ...any) {
	msg, fields := al.logger.formatArgs(args...)
	al.log(LevelInfo, 1, msg, fields...)
}

// Infof logs a formatted message at info level asynchronously using Printf-style formatting.
//
// Input:
//   - template: Format string (Printf-style)
//   - args: Arguments for the format string (variadic any)
//
// Output:
//   - None
//
// Example:
//
//	asyncLogger.Infof("User %s logged in with id %d", "john", 12345)
func (al *AsyncLogger) Infof(template string, args ...any) {
	msg := fmt.Sprintf(template, args...)
	al.log(LevelInfo, 1, msg)
}

// Infow logs a message with structured key-value pairs at info level asynchronously.
//
// Input:
//   - msg: Log message
//   - keysAndValues: Alternating keys and values for structured logging (variadic any)
//
// Output:
//   - None
//
// Example:
//
//	asyncLogger.Infow("User created", "user_id", 12345, "email", "user@example.com")
func (al *AsyncLogger) Infow(msg string, keysAndValues ...any) {
	fsp, n := al.logger.parseKeysAndValues(keysAndValues...)
	if fsp != nil {
		al.log(LevelInfo, 1, msg, (*fsp)[:n]...)
		putFieldSlice(fsp)
	} else {
		al.log(LevelInfo, 1, msg)
	}
}

// Warn logs a message at warning level asynchronously.
//
// Input:
//   - args: Variadic arguments to log (can be message string or key-value pairs)
//
// Output:
//   - None
//
// Example:
//
//	asyncLogger.Warn("Slow query detected")
//	asyncLogger.Warn("Connection slow", "duration_ms", 1500, "host", "database.example.com")
func (al *AsyncLogger) Warn(args ...any) {
	msg, fields := al.logger.formatArgs(args...)
	al.log(LevelWarn, 1, msg, fields...)
}

// Warnf logs a formatted message at warning level asynchronously using Printf-style formatting.
//
// Input:
//   - template: Format string (Printf-style)
//   - args: Arguments for the format string (variadic any)
//
// Output:
//   - None
//
// Example:
//
//	asyncLogger.Warnf("Connection attempt %d of %d failed", attempt, maxAttempts)
func (al *AsyncLogger) Warnf(template string, args ...any) {
	msg := fmt.Sprintf(template, args...)
	al.log(LevelWarn, 1, msg)
}

// Warnw logs a message with structured key-value pairs at warning level asynchronously.
//
// Input:
//   - msg: Log message
//   - keysAndValues: Alternating keys and values for structured logging (variadic any)
//
// Output:
//   - None
//
// Example:
//
//	asyncLogger.Warnw("Slow query detected", "query", "SELECT * FROM users", "duration_ms", 1500)
func (al *AsyncLogger) Warnw(msg string, keysAndValues ...any) {
	fsp, n := al.logger.parseKeysAndValues(keysAndValues...)
	if fsp != nil {
		al.log(LevelWarn, 1, msg, (*fsp)[:n]...)
		putFieldSlice(fsp)
	} else {
		al.log(LevelWarn, 1, msg)
	}
}

// Error logs a message at error level asynchronously.
//
// Input:
//   - args: Variadic arguments to log (can be message string or key-value pairs)
//
// Output:
//   - None
//
// Example:
//
//	asyncLogger.Error("Operation failed")
//	asyncLogger.Error("Database error", "error", err.Error(), "operation", "fetch_user")
func (al *AsyncLogger) Error(args ...any) {
	msg, fields := al.logger.formatArgs(args...)
	al.log(LevelError, 1, msg, fields...)
}

// Errorf logs a formatted message at error level asynchronously using Printf-style formatting.
//
// Input:
//   - template: Format string (Printf-style)
//   - args: Arguments for the format string (variadic any)
//
// Output:
//   - None
//
// Example:
//
//	asyncLogger.Errorf("Failed to connect to %s on port %d", "database", 5432)
func (al *AsyncLogger) Errorf(template string, args ...any) {
	msg := fmt.Sprintf(template, args...)
	al.log(LevelError, 1, msg)
}

// Errorw logs a message with structured key-value pairs at error level asynchronously.
//
// Input:
//   - msg: Log message
//   - keysAndValues: Alternating keys and values for structured logging (variadic any)
//
// Output:
//   - None
//
// Example:
//
//	asyncLogger.Errorw("Database connection failed", "error", err.Error(), "host", "localhost", "port", 5432)
func (al *AsyncLogger) Errorw(msg string, keysAndValues ...any) {
	fsp, n := al.logger.parseKeysAndValues(keysAndValues...)
	if fsp != nil {
		al.log(LevelError, 1, msg, (*fsp)[:n]...)
		putFieldSlice(fsp)
	} else {
		al.log(LevelError, 1, msg)
	}
}

// Fatal logs a message at error level and then exits the program with os.Exit(1).
// This is synchronous to ensure the message is logged before exit.
//
// Input:
//   - args: Variadic arguments to log (can be message string or key-value pairs)
//
// Output:
//   - None (exits program)
//
// Example:
//
//	asyncLogger.Fatal("Critical error occurred")
//	asyncLogger.Fatal("Database connection failed", "error", err.Error())
func (al *AsyncLogger) Fatal(args ...any) {
	msg, fields := al.logger.formatArgs(args...)
	al.fatalWithSkip(0, msg, fields)
}

// Fatalf logs a formatted message at error level and then exits the program with os.Exit(1).
// This is synchronous to ensure the message is logged before exit.
//
// Input:
//   - template: Format string (Printf-style)
//   - args: Arguments for the format string (variadic any)
//
// Output:
//   - None (exits program)
//
// Example:
//
//	asyncLogger.Fatalf("Failed to start server on port %d: %v", 8080, err)
func (al *AsyncLogger) Fatalf(template string, args ...any) {
	msg := fmt.Sprintf(template, args...)
	al.fatalWithSkip(0, msg, nil)
}

// Fatalw logs a message with structured key-value pairs at error level and then exits the program with os.Exit(1).
// This is synchronous to ensure the message is logged before exit.
//
// Input:
//   - msg: Log message
//   - keysAndValues: Alternating keys and values for structured logging (variadic any)
//
// Output:
//   - None (exits program)
//
// Example:
//
//	asyncLogger.Fatalw("Critical error", "error", err.Error(), "component", "database")
func (al *AsyncLogger) Fatalw(msg string, keysAndValues ...any) {
	fsp, n := al.logger.parseKeysAndValues(keysAndValues...)
	var fields []Field
	if fsp != nil {
		fields = make([]Field, n)
		copy(fields, (*fsp)[:n])
		putFieldSlice(fsp)
	}
	al.fatalWithSkip(0, msg, fields)
}

func (al *AsyncLogger) fatalWithSkip(skipOffset int, msg string, fields []Field) {
	entry := al.logger.createEntry(LevelError, asyncCallerSkipDelta+skipOffset, msg, fields)
	if entry != nil {
		al.rt.writer.writeEntry(entry)
	}
	al.Flush()
	os.Exit(1)
}

// With creates a new async logger instance with additional fields that will be included in all log messages.
//
// Input:
//   - fields: Field parameters to add as persistent context to all log messages
//
// Output:
//   - *AsyncLogger: A new async logger instance with the combined fields
//
// Example:
//
//	baseAsyncLogger := NewAsyncLogger(logger, 100)
//	serviceAsyncLogger := baseAsyncLogger.With(String("service", "user-service"))
//	serviceAsyncLogger.Info("User created") // Will include "service": "user-service" in all logs
func (al *AsyncLogger) With(fields ...Field) *AsyncLogger {
	return &AsyncLogger{
		logger: al.logger.With(fields...),
		rt:     al.rt,
	}
}

// Flush waits for all queued log entries to be written.
// This should be called before program exit to ensure all logs are persisted.
//
// Input:
//   - None
//
// Output:
//   - None
//
// Example:
//
//	defer asyncLogger.Flush() // Ensure all logs are written before exit
func (al *AsyncLogger) Flush() {
	if al == nil || al.rt == nil {
		return
	}
	al.rt.closeOnce.Do(func() {
		close(al.rt.done)
	})
	al.rt.wg.Wait()
	<-al.rt.stopped
	al.rt.writer.flushOutputs()
}

// Close stops the async logger and flushes all remaining entries.
// This is equivalent to calling Flush() and should be called before program exit.
//
// Input:
//   - None
//
// Output:
//   - error: Always returns nil (included for io.Closer interface compatibility)
//
// Example:
//
//	defer asyncLogger.Close() // Ensure all logs are written before exit
func (al *AsyncLogger) Close() error {
	al.Flush()
	return nil
}
