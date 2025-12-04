package scriba

import (
	"context"
	"os"
	"sync"
	"time"
)

type Level int8

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
	LevelFatal
)

func (l Level) String() string {
	switch l {
	case LevelDebug:
		return "DEBUG"
	case LevelInfo:
		return "INFO"
	case LevelWarn:
		return "WARN"
	case LevelError:
		return "ERROR"
	case LevelFatal:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

type Entry struct {
	Time    time.Time
	Level   Level
	Message string
	Fields  Fields
	Err     error

	TraceID string
	SpanID  string
}

type Formatter interface {
	Format(entry Entry) ([]byte, error)
}

type Driver interface {
	Write(ctx context.Context, entry Entry, formatted []byte) error
}

type driverConfig struct {
	driver    Driver
	formatter Formatter
	minLevel  Level
}

type Logger struct {
	mu          sync.RWMutex
	drivers     []driverConfig
	minLevel    Level
	defaultTime func() time.Time
	baseFields  Fields
}

type Option func(*Logger)

func WithDriver(d Driver, f Formatter, min Level) Option {
	return func(l *Logger) {
		l.drivers = append(l.drivers, driverConfig{
			driver:    d,
			formatter: f,
			minLevel:  min,
		})
	}
}

func WithMinLevel(min Level) Option {
	return func(l *Logger) {
		l.minLevel = min
	}
}

func WithBaseFields(fields ...Field) Option {
	return func(l *Logger) {
		l.baseFields = append(l.baseFields, fields...)
	}
}

func WithNowFunc(fn func() time.Time) Option {
	return func(l *Logger) {
		if fn != nil {
			l.defaultTime = fn
		}
	}
}

func retUTC() time.Time {
	return time.Now().UTC()
}

func New(opts ...Option) *Logger {
	l := &Logger{
		minLevel:    LevelDebug,
		defaultTime: retUTC,
	}
	for _, opt := range opts {
		opt(l)
	}
	return l
}

func (l *Logger) WithFields(fields ...Field) *Logger {
	l.mu.RLock()
	defer l.mu.RUnlock()

	n := &Logger{
		minLevel:    l.minLevel,
		defaultTime: l.defaultTime,
	}
	n.baseFields = append(n.baseFields, l.baseFields...)
	n.baseFields = append(n.baseFields, fields...)
	n.drivers = append(n.drivers, l.drivers...)
	return n
}

func (l *Logger) log(ctx context.Context, level Level, msg string, fields []Field, err error) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	if level < l.minLevel {
		return
	}

	entry := Entry{
		Time:    l.defaultTime(),
		Level:   level,
		Message: msg,
		Fields:  append(append(Fields{}, l.baseFields...), fields...),
		Err:     err,
	}

	for _, dc := range l.drivers {
		if level < dc.minLevel {
			continue
		}
		formatted, ferr := dc.formatter.Format(entry)
		if ferr != nil {
			continue
		}
		_ = dc.driver.Write(ctx, entry, formatted)
	}
}

func (l *Logger) Debug(ctx context.Context, msg string, fields ...Field) {
	l.log(ctx, LevelDebug, msg, fields, nil)
}

func (l *Logger) Info(ctx context.Context, msg string, fields ...Field) {
	l.log(ctx, LevelInfo, msg, fields, nil)
}

func (l *Logger) Warn(ctx context.Context, msg string, fields ...Field) {
	l.log(ctx, LevelWarn, msg, fields, nil)
}

func (l *Logger) Error(ctx context.Context, msg string, err error, fields ...Field) {
	l.log(ctx, LevelError, msg, fields, err)
}

func (l *Logger) Fatal(ctx context.Context, msg string, err error, fields ...Field) {
	l.log(ctx, LevelFatal, msg, fields, err)

	os.Exit(1)
}
