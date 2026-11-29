package main

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
)

type dayVolumeGateHarness struct {
	gw              fakeDayVolumeGateway
	refreshStarted  chan struct{}
	priorityStarted chan struct{}
	releasePriority chan struct{}
	mu              sync.Mutex
	events          []string
}

func newDayVolumeGateHarness(t *testing.T) *dayVolumeGateHarness {
	t.Helper()
	h := &dayVolumeGateHarness{
		refreshStarted:  make(chan struct{}),
		priorityStarted: make(chan struct{}),
		releasePriority: make(chan struct{}),
	}
	var active, calls atomic.Int32
	record := func(e string) { h.mu.Lock(); h.events = append(h.events, e); h.mu.Unlock() }
	h.gw = fakeDayVolumeGateway(func(ctx context.Context, _ []string) map[string]int64 {
		if active.Add(1) != 1 {
			t.Error("overlapping day volume fetches detected")
		}
		defer active.Add(-1)
		switch calls.Add(1) {
		case 1:
			close(h.refreshStarted)
			<-ctx.Done()
			record("refresh1-end")
			return map[string]int64{"SPY": 50}
		case 2:
			record("priority-start")
			close(h.priorityStarted)
			<-h.releasePriority
			record("priority-end")
			return map[string]int64{"SPY": 99}
		default:
			record("refresh2-start")
			return map[string]int64{"MSFT": 100}
		}
	})
	return h
}

func (h *dayVolumeGateHarness) eventsSnapshot() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]string(nil), h.events...)
}
