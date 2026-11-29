package main

import (
	"context"
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
	"github.com/MeTradingPlat/marketdata-service/internal/core/service/intraday"
)

func TestDayVolumeGate_PriorityInterruptsRefreshAndPreventsOverlap(t *testing.T) {
	symbols := &fakeTrackedSymbols{tracked: []domain.Symbol{{Symbol: "SPY"}}}
	repo := &fakeDayVolumeRepo{}
	tracker := intraday.NewDayVolumeTracker()
	h := newDayVolumeGateHarness(t)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	refresh1Done := make(chan struct{})
	go func() { defer close(refresh1Done); refreshDayVolumes(ctx, h.gw, repo, symbols, tracker) }()
	<-h.refreshStarted

	priorityDone := make(chan struct{})
	go func() {
		defer close(priorityDone)
		captureDayBoundary(ctx, h.gw, repo, symbols, tracker, intraday.RegularEnd)
	}()
	<-h.priorityStarted
	refresh2Done := make(chan struct{})
	go func() { defer close(refresh2Done); refreshDayVolumes(ctx, h.gw, repo, symbols, tracker) }()
	waitForRefreshWaiting(t, &dayVolumeGateInstance, 1, time.Second)
	close(h.releasePriority)
	<-refresh1Done
	<-priorityDone
	<-refresh2Done

	gotEvents := h.eventsSnapshot()
	want := []string{"refresh1-end", "priority-start", "priority-end", "refresh2-start"}
	if len(gotEvents) != len(want) {
		t.Fatalf("events = %v, want %v", gotEvents, want)
	}
	for i := range want {
		if gotEvents[i] != want[i] {
			t.Fatalf("events[%d] = %s, want %s (all=%v)", i, gotEvents[i], want[i], gotEvents)
		}
	}
	if v, ok := tracker.Get("SPY"); !ok || v != 50 {
		t.Fatalf("interrupted refresh partial SPY = %d ok=%v, want 50", v, ok)
	}
	if _, ok := tracker.Boundary("SPY", intraday.RegularEnd); !ok {
		t.Fatal("expected boundary to be captured")
	}
}
