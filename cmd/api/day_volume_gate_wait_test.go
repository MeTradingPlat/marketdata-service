package main

import (
	"testing"
	"time"
)

func waitForRefreshWaiting(t *testing.T, g *dayVolumeGate, want int, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		g.mu.Lock()
		n := g.refreshWaiting
		g.mu.Unlock()
		if n >= want {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("timed out waiting for %d refresh waiters", want)
}
