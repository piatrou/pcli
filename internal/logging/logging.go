package logging

import (
	"log/slog"
	"os"
)

// New returns a slog.Logger configured by verbosity:
//
//	0 = WARN, 1 = INFO, 2+ = DEBUG
func New(verbosity int) *slog.Logger {
	var level slog.Level
	switch {
	case verbosity >= 2:
		level = slog.LevelDebug
	case verbosity == 1:
		level = slog.LevelInfo
	default:
		level = slog.LevelWarn
	}
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
}
