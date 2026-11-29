package tastytrade

import (
	"context"
	"time"
)

func (t *rateRejectTracker) now() time.Time {
	t.mu.Lock()
	fn := t.nowFn
	t.mu.Unlock()
	if fn != nil {
		return fn()
	}
	return time.Now()
}

func (t *rateRejectTracker) wait(ctx context.Context, d time.Duration) error {
	t.mu.Lock()
	fn := t.waitFn
	t.mu.Unlock()
	if fn != nil {
		return fn(ctx, d)
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (t *rateRejectTracker) sendLimit() time.Duration {
	t.mu.Lock()
	d := t.sendTimeout
	t.mu.Unlock()
	if d > 0 {
		return d
	}
	return rateRejectRetryTimeout
}

func (t *rateRejectTracker) notifyChunk(chunk []string) {
	t.mu.Lock()
	fn := t.onChunkFn
	t.mu.Unlock()
	if fn != nil {
		fn(chunk)
	}
}
