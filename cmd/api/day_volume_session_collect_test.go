package main

import (
	"context"
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
	"github.com/MeTradingPlat/marketdata-service/internal/core/service/intraday"
)

func trackerForSessionCapture() *intraday.DayVolumeTracker {
	day := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)
	tracker := intraday.NewDayVolumeTracker()
	tracker.Update(day, map[string]int64{"SPY": 5_000_000, "BOUNDARY": 5_000_000})
	tracker.SetBoundary(day, intraday.PreMarketEnd, map[string]int64{"SPY": 480_000, "BOUNDARY": 480_000})
	tracker.SetBoundary(day, intraday.RegularEnd, map[string]int64{"SPY": 4_000_000, "BOUNDARY": 4_000_000})
	tracker.SetExtended(day, map[string]int64{"SPY": 4_700_000})
	tracker.SetExtendedBaseline(day, map[string]int64{"SPY": 490_000})
	return tracker
}

func TestCollectSessionVolumes_UsesTheExtendedSourcesWhenAvailable(t *testing.T) {
	pre, post := collectSessionVolumes(trackerForSessionCapture(), []string{"SPY", "BOUNDARY", "NOSESSION"})

	if pre["SPY"] != 490_000 || post["SPY"] != 4_210_000 {
		t.Fatalf("pre=%v post=%v, want SPY 490000 and 4210000", pre, post)
	}
	if pre["BOUNDARY"] != 480_000 || post["BOUNDARY"] != 1_000_000 {
		t.Fatalf("pre=%v post=%v, want BOUNDARY 480000 and 1000000", pre, post)
	}
	if len(pre) != 2 || len(post) != 2 {
		t.Fatalf("pre=%v post=%v, want only SPY and BOUNDARY", pre, post)
	}
}

func TestCaptureSessionVolumes_SavesAndKeepsTheValuesInTheTracker(t *testing.T) {
	symbols := &fakeTrackedSymbols{tracked: []domain.Symbol{{Symbol: "SPY"}}}
	repo := &fakeSessionVolumeRepo{}
	tracker := trackerForSessionCapture()

	captureSessionVolumes(context.Background(), repo, symbols, tracker)

	if repo.savedPre["SPY"] != 490_000 || repo.savedPost["SPY"] != 4_210_000 {
		t.Fatalf("saved pre=%v post=%v, want SPY 490000 and 4210000", repo.savedPre, repo.savedPost)
	}
	pre, hasPre, post, hasPost, _ := tracker.Session("SPY")
	if !hasPre || !hasPost || pre != 490_000 || post != 4_210_000 {
		t.Fatalf("session pre=%d hasPre=%v post=%d hasPost=%v, want 490000 and 4210000", pre, hasPre, post, hasPost)
	}
}
