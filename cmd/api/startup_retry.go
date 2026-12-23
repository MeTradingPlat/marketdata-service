package main

import (
	"context"
	"time"

	"github.com/rs/zerolog/log"
)

func retryUntilSuccess(ctx context.Context, initialDelay, maxDelay time.Duration, step string, attempt func() error) error {
	delay := initialDelay
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		err := attempt()
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		log.Error().Err(err).Str("step", step).Dur("retry_in", delay).Msg("startup step failed, retrying")
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
		delay *= 2
		if delay > maxDelay {
			delay = maxDelay
		}
	}
}
