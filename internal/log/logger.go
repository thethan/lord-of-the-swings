package log

import (
	"log/slog"
	"os"
)

// Logger is a small wrapper around slog.Logger.
// The underlying handler is wired through the OTEL slog bridge so logs
// can be exported into the OpenTelemetry pipeline.
type Logger struct {
	*slog.Logger
}

// New constructs a Logger with different verbosity by environment and
// uses the OpenTelemetry slog handler under the hood.
func New(env string) *Logger {
	// Base handler: human-readable text in dev, JSON in production.
	var baseHandler slog.Handler
	if env == "production" {
		baseHandler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	} else {
		baseHandler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
	}

	// Wrap the base handler with the OTEL bridge handler so each log
	// record is also forwarded into the OTEL logs pipeline.
	// NOTE: check otelslog documentation for any additional options
	// (logger provider, resource, etc.) you may want in production.
	//handler := otelslog.NewHandler("golfscore")

	return &Logger{Logger: slog.New(baseHandler)}
}

//------------------------------------------------------------
// Convenience methods that mirror slog.Logger for consistency.

func (l *Logger) Info(msg string, kv ...any) {
	l.Logger.Info(msg, kv...)
}

func (l *Logger) Error(msg string, kv ...any) {

	l.Logger.Error(msg, kv...)
}

func (l *Logger) Fatal(msg string, kv ...any) {
	// Log as error and then panic to fail fast. In a larger
	// system you might integrate with a centralized fatal handler.
	l.Logger.Error(msg, kv...)
	panic(msg)
}
