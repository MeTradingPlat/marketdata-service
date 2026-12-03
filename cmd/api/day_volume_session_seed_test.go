package main

import (
	"context"
	"testing"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
	"github.com/MeTradingPlat/marketdata-service/internal/core/service/intraday"
)

func TestSeedDayVolumesFromDB_OnlyYesterdaysSessionRowLeavesSessionEmpty(t *testing.T) {
	symbols := &fakeTrackedSymbols{tracked: []domain.Symbol{{Symbol: "SPY"}}}
	tracker := intraday.NewDayVolumeTracker()

	seedDayVolumesFromDB(context.Background(), &fakeDayVolumeRepo{}, &fakeSessionVolumeRepo{}, symbols, tracker)

	if _, hasPre, _, hasPost, _ := tracker.Session("SPY"); hasPre || hasPost {
		t.Fatal("a session row from another day must not be seeded as today's session")
	}
}

func TestSeedDayVolumesFromDB_RestoresTodaysSessionVolumes(t *testing.T) {
	symbols := &fakeTrackedSymbols{tracked: []domain.Symbol{{Symbol: "SPY"}}}
	session := &fakeSessionVolumeRepo{pre: map[string]int64{"SPY": 480_000}, post: map[string]int64{"SPY": 300_000}}
	tracker := intraday.NewDayVolumeTracker()

	seedDayVolumesFromDB(context.Background(), &fakeDayVolumeRepo{}, session, symbols, tracker)

	pre, hasPre, post, hasPost, _ := tracker.Session("SPY")
	if !hasPre || !hasPost || pre != 480_000 || post != 300_000 {
		t.Fatalf("pre=%d hasPre=%v post=%d hasPost=%v, want 480000 and 300000", pre, hasPre, post, hasPost)
	}
}
