// Package worker runs the background jobs: reading documents, alerts about
// goals and the daily clean-up.
package worker

import (
	"context"
	"log/slog"
	"time"

	"github.com/AndreeJait/go-corekit/app"

	"github.com/AndreeJait/open-bot-transaction/api/internal/core/service"
)

// Documents returns a component that reads queued documents, one at a time.
// Add it more than once to read more at the same time.
func Documents(docs *service.Documents, log *slog.Logger) app.Component {
	return app.ComponentFunc(func(ctx context.Context) error {
		tick := time.NewTicker(5 * time.Second) // retries, and documents of a process that died
		defer tick.Stop()
		for {
			for ctx.Err() == nil {
				more, err := docs.ProcessNext(ctx)
				if err != nil && ctx.Err() == nil {
					log.ErrorContext(ctx, "process document", "err", err)
					break
				}
				if !more {
					break
				}
			}
			select {
			case <-ctx.Done():
				return nil
			case <-docs.Wake():
			case <-tick.C:
			}
		}
	})
}

// Alerts returns a component that looks for goals that fell behind.
func Alerts(goals *service.Goals, log *slog.Logger) app.Component {
	return app.ComponentFunc(func(ctx context.Context) error {
		for {
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(15 * time.Minute): // not at once: the bots need a moment to connect
			}
			if err := goals.SendAlerts(ctx); err != nil && ctx.Err() == nil {
				log.ErrorContext(ctx, "goal alerts", "err", err)
			}
		}
	})
}

// CleanUp returns a component that deletes old sessions and message ids at
// the start and every day.
func CleanUp(accounts *service.Accounts, log *slog.Logger) app.Component {
	return app.ComponentFunc(func(ctx context.Context) error {
		for {
			if err := accounts.CleanUp(ctx); err != nil && ctx.Err() == nil {
				log.ErrorContext(ctx, "clean up", "err", err)
			}
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(24 * time.Hour):
			}
		}
	})
}
