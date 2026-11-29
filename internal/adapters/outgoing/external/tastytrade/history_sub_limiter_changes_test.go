package tastytrade

import (
	"context"
	"testing"
	"time"
)

func TestHistorySubLimiter_AcquireChangesBlocksAndResumes(t *testing.T) {
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	lim := newHistorySubLimiterWithClock(5, 60*time.Second, func() time.Time { return now })
	res, err := lim.acquireChanges(context.Background(), 4)
	if err != nil {
		t.Fatalf("first acquireChanges failed: %v", err)
	}
	res.commitAdds(4)
	res.release()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := lim.acquireChanges(ctx, 2); err == nil {
		t.Fatal("expected second acquireChanges to wait and time out")
	}

	now = now.Add(60 * time.Second)
	res2, err := lim.acquireChanges(context.Background(), 2)
	if err != nil {
		t.Fatalf("acquireChanges after expiry failed: %v", err)
	}
	res2.release()
}

func TestHistorySubLimiter_RecordChangesNeverWaitsAndSums(t *testing.T) {
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	lim := newHistorySubLimiterWithClock(4, 60*time.Second, func() time.Time { return now })
	lim.recordChanges(6)

	lim.mu.Lock()
	used := lim.used
	lim.mu.Unlock()
	if used != 6 {
		t.Fatalf("used = %d, want 6", used)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := lim.acquireChanges(ctx, 1); err == nil {
		t.Fatal("expected acquireChanges to wait when used exceeds quota")
	}
}
