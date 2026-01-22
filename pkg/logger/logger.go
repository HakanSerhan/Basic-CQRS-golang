package logger

import (
	"context"
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"
)

// ctxKey is the context key type for logger
type ctxKey struct{}

// Logger wraps zerolog.Logger with additional functionality
type Logger struct {
	zl zerolog.Logger
}

// Config holds logger configuration
type Config struct {
	Level      string
	Pretty     bool
	TimeFormat string
	Caller     bool
}

// New creates a new Logger instance
func New(cfg Config) *Logger {
	var output io.Writer = os.Stdout

	if cfg.Pretty {
		output = zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: time.RFC3339,
		}
	}

	level, err := zerolog.ParseLevel(cfg.Level)
	if err != nil {
		level = zerolog.InfoLevel
	}

	zerolog.SetGlobalLevel(level)

	if cfg.TimeFormat != "" {
		zerolog.TimeFieldFormat = cfg.TimeFormat
	}

	zl := zerolog.New(output).With().Timestamp().Logger()

	if cfg.Caller {
		zl = zl.With().Caller().Logger()
	}

	return &Logger{zl: zl}
}

// Default creates a logger with default settings
func Default() *Logger {
	return New(Config{
		Level:  "info",
		Pretty: true,
		Caller: true,
	})
}

// WithContext adds logger to context
func (l *Logger) WithContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, ctxKey{}, l)
}

// FromContext retrieves logger from context
func FromContext(ctx context.Context) *Logger {
	if l, ok := ctx.Value(ctxKey{}).(*Logger); ok {
		return l
	}
	return Default()
}

// With creates a child logger with additional fields
func (l *Logger) With() *LoggerContext {
	return &LoggerContext{zc: l.zl.With()}
}

// Debug logs a debug message
func (l *Logger) Debug() *Event {
	return &Event{ze: l.zl.Debug()}
}

// Info logs an info message
func (l *Logger) Info() *Event {
	return &Event{ze: l.zl.Info()}
}

// Warn logs a warning message
func (l *Logger) Warn() *Event {
	return &Event{ze: l.zl.Warn()}
}

// Error logs an error message
func (l *Logger) Error() *Event {
	return &Event{ze: l.zl.Error()}
}

// Fatal logs a fatal message and exits
func (l *Logger) Fatal() *Event {
	return &Event{ze: l.zl.Fatal()}
}

// LoggerContext is a builder for creating child loggers
type LoggerContext struct {
	zc zerolog.Context
}

// Str adds a string field
func (c *LoggerContext) Str(key, value string) *LoggerContext {
	c.zc = c.zc.Str(key, value)
	return c
}

// Int adds an integer field
func (c *LoggerContext) Int(key string, value int) *LoggerContext {
	c.zc = c.zc.Int(key, value)
	return c
}

// Bool adds a boolean field
func (c *LoggerContext) Bool(key string, value bool) *LoggerContext {
	c.zc = c.zc.Bool(key, value)
	return c
}

// Err adds an error field
func (c *LoggerContext) Err(err error) *LoggerContext {
	c.zc = c.zc.Err(err)
	return c
}

// Logger returns the child logger
func (c *LoggerContext) Logger() *Logger {
	return &Logger{zl: c.zc.Logger()}
}

// Event represents a log event
type Event struct {
	ze *zerolog.Event
}

// Str adds a string field
func (e *Event) Str(key, value string) *Event {
	e.ze = e.ze.Str(key, value)
	return e
}

// Int adds an integer field
func (e *Event) Int(key string, value int) *Event {
	e.ze = e.ze.Int(key, value)
	return e
}

// Int64 adds an int64 field
func (e *Event) Int64(key string, value int64) *Event {
	e.ze = e.ze.Int64(key, value)
	return e
}

// Float64 adds a float64 field
func (e *Event) Float64(key string, value float64) *Event {
	e.ze = e.ze.Float64(key, value)
	return e
}

// Bool adds a boolean field
func (e *Event) Bool(key string, value bool) *Event {
	e.ze = e.ze.Bool(key, value)
	return e
}

// Err adds an error field
func (e *Event) Err(err error) *Event {
	e.ze = e.ze.Err(err)
	return e
}

// Interface adds an interface field
func (e *Event) Interface(key string, value interface{}) *Event {
	e.ze = e.ze.Interface(key, value)
	return e
}

// Dur adds a duration field
func (e *Event) Dur(key string, d time.Duration) *Event {
	e.ze = e.ze.Dur(key, d)
	return e
}

// Time adds a time field
func (e *Event) Time(key string, t time.Time) *Event {
	e.ze = e.ze.Time(key, t)
	return e
}

// Msg sends the event with a message
func (e *Event) Msg(msg string) {
	e.ze.Msg(msg)
}

// Msgf sends the event with a formatted message
func (e *Event) Msgf(format string, v ...interface{}) {
	e.ze.Msgf(format, v...)
}

// Send sends the event without a message
func (e *Event) Send() {
	e.ze.Send()
}


