// Package platform holds the setup the binaries share.
package platform

import (
	"fmt"
	"log/slog"

	"github.com/AndreeJait/go-corekit/logger"
)

// Log configures the logger.
type Log struct {
	// Format is json or text.
	Format string `env:"FORMAT" default:"json"`
	// Level is debug, info, warn or error.
	Level string `env:"LEVEL" default:"info"`
}

// NewLogger returns the logger and makes it slog's default.
func NewLogger(cfg Log) (*slog.Logger, error) {
	log, err := logger.New(logger.Options{Format: cfg.Format, Level: cfg.Level})
	if err != nil {
		return nil, fmt.Errorf("logger: %w", err)
	}
	slog.SetDefault(log)
	return log, nil
}
