package logging

import (
	"io"
	"log/slog"
	"os"
)

func Configure(w io.Writer, level slog.Leveler) *slog.Logger {
	logger := slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{
		Level: level,
	}))
	slog.SetDefault(logger)
	return logger
}

func ConfigureDefault() *slog.Logger {
	return Configure(os.Stdout, slog.LevelInfo)
}
