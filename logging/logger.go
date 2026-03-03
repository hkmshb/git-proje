package logging

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
)

type Level string

const (
	LevelDebug Level = "debug"
	LevelInfo  Level = "info"
	LevelWarn  Level = "warn"
	LevelError Level = "error"
)

func NewLogger(level Level) (*slog.Logger, error) {
	var logLevel slog.Level

	switch level {
	case LevelDebug:
		logLevel = slog.LevelDebug
	case LevelInfo:
		logLevel = slog.LevelInfo
	case LevelWarn:
		logLevel = slog.LevelWarn
	case LevelError:
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelWarn
	}

	handler := slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
		Level: logLevel,
	})

	logger := slog.New(handler)
	return logger, nil
}

func Parse(level string) (Level, error) {
	norm := strings.ToLower(level)
	logLevel := Level(norm)

	switch logLevel {
	case LevelDebug, LevelInfo, LevelWarn, LevelError:
		return logLevel, nil
	default:
		return "",
			fmt.Errorf("invalid log level. %s (must be debug, info, warn or error)", level)
	}
}
