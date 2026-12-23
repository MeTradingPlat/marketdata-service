package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRetryUntilSuccessSucceedsAfterFailures(t *testing.T) {
	attempts := 0
	err := retryUntilSuccess(context.Background(), 1*time.Millisecond, 10*time.Millisecond, "test_step", func() error {
		attempts++
		if attempts < 3 {
			return errors.New("temporary failure")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if attempts != 3 {
		t.Fatalf("expected 3 attempts, got %d", attempts)
	}
}

func TestRetryUntilSuccessStopsOnCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	attempts := 0
	err := retryUntilSuccess(ctx, 50*time.Millisecond, 100*time.Millisecond, "test_step", func() error {
		attempts++
		cancel()
		return errors.New("failure")
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if attempts != 1 {
		t.Fatalf("expected 1 attempt, got %d", attempts)
	}
}
