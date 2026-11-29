package tastytrade

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestRateReject_CaseJ_SendErrorRetriesAndAbortFreesPending(t *testing.T) {
	for _, abortMode := range []string{"retry_ok", "retired", "stopping"} {
		t.Run(abortMode, func(t *testing.T) {
			wsURL, subCh := startRateRejectFakeServer(t)
			p, pc, ch := newRateRejectTestPool(t, wsURL)
			now := time.Date(2026, 11, 28, 15, 0, 0, 0, time.UTC)
			inWait2, gate2 := make(chan struct{}), make(chan struct{})
			var waits atomic.Int32
			p.setRateRejectClock(func() time.Time { return now }, func(context.Context, time.Duration) error {
				if waits.Add(1) == 2 {
					close(inWait2)
					<-gate2
				}
				return nil
			})
			drainSubMsgsSentinel(t, ch, subCh)
			ch.channel.client.mu.Lock()
			savedWS := ch.channel.client.conn
			ch.channel.client.conn = nil
			ch.channel.client.mu.Unlock()

			p.handleChannelRateReject(pc, ch.channel.id)
			select {
			case <-inWait2:
			case <-time.After(2 * time.Second):
				t.Fatal("expected second pass wait after send error")
			}
			ch.channel.client.mu.Lock()
			ch.channel.client.conn = savedWS
			ch.channel.client.mu.Unlock()
			switch abortMode {
			case "retired":
				ch.channel.retired.Store(true)
			case "stopping":
				p.liveMu.Lock()
				p.liveStopping++
				p.liveMu.Unlock()
			}
			close(gate2)
			waitRateRejectIdle(t, p, ch)
			msgs := drainSubMsgsSentinel(t, ch, subCh)
			if abortMode == "retry_ok" && len(msgs) == 0 {
				t.Fatal("expected second pass send after send error")
			}
			if abortMode != "retry_ok" && len(msgs) != 0 {
				t.Fatalf("expected no send on %s, got %d", abortMode, len(msgs))
			}
		})
	}
}
