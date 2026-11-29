package tastytrade

import (
	"context"
	"sync"
	"time"
)

func subMsgsHasRemove(msgs []recordedSubMsg, symbol, eventType string) bool {
	for _, m := range msgs {
		for _, it := range m.Remove {
			if it.Symbol == symbol && it.Type == eventType {
				return true
			}
		}
	}
	return false
}

func subMsgsHasAdd(msgs []recordedSubMsg, symbol, eventType string) bool {
	for _, m := range msgs {
		for _, it := range m.Add {
			if it.Symbol == symbol && it.Type == eventType {
				return true
			}
		}
	}
	return false
}

type controlledRejectClock struct {
	mu     sync.Mutex
	waits  []time.Duration
	onWait func(idx int, d time.Duration) error
}

func (c *controlledRejectClock) wait(ctx context.Context, d time.Duration) error {
	c.mu.Lock()
	c.waits = append(c.waits, d)
	idx := len(c.waits)
	fn := c.onWait
	c.mu.Unlock()
	if fn != nil {
		return fn(idx, d)
	}
	return nil
}

func (c *controlledRejectClock) snapshotWaits() []time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]time.Duration, len(c.waits))
	copy(out, c.waits)
	return out
}
