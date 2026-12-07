package logx

import (
	"log/slog"
	"os"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/lmittmann/tint"
)

func Setup(cfg config.Config) {
	level := parseLevel(cfg.LogLevel, cfg.AppEnv)
	var handler slog.Handler
	if cfg.IsProduction() {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level})
	} else {
		handler = tint.NewHandler(os.Stdout, &tint.Options{Level: level, TimeFormat: "15:04:05"})
	}
	slog.SetDefault(slog.New(handler))
}

func parseLevel(logLevel, appEnv string) slog.Level {
	switch strings.ToLower(logLevel) {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		if appEnv == "production" {
			return slog.LevelInfo
		}
		return slog.LevelDebug
	}
}
