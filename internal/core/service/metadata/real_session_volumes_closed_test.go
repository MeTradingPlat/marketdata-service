package metadata

import (
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/service/intraday"
)

func etDay(y int, m time.Month, d int) time.Time {
	loc, _ := time.LoadLocation("America/New_York")
	return time.Date(y, m, d, 0, 0, 0, 0, loc)
}

func etAt(y int, m time.Month, d, hour, minute int) time.Time {
	loc, _ := time.LoadLocation("America/New_York")
	return time.Date(y, m, d, hour, minute, 0, 0, loc)
}

func trackerWithSession(sessionDay time.Time, pre, post int64) *intraday.DayVolumeTracker {
	tracker := intraday.NewDayVolumeTracker()
	tracker.SetSession(sessionDay, map[string]int64{"AAPL": pre}, map[string]int64{"AAPL": post})
	return tracker
}

func TestRealSessionVolumes_ClosedServesTheSessionCapturedToday(t *testing.T) {
	tracker := trackerWithSession(etDay(2026, time.September, 23), 480_000, 538_000)

	got := withRealSessionVolumes(tracker, "AAPL", candleBased(), etAt(2026, time.September, 23, 21, 0))

	if got.PreMarketVolume != 480_000 || got.PostMarketVolume != 538_000 {
		t.Fatalf("pre=%d post=%d, want the consolidated 480000 and 538000", got.PreMarketVolume, got.PostMarketVolume)
	}
}

func TestRealSessionVolumes_ClosedOnSaturdayWithFridaysSessionKeepsTheCandles(t *testing.T) {
	tracker := trackerWithSession(etDay(2026, time.September, 25), 480_000, 538_000)

	got := withRealSessionVolumes(tracker, "AAPL", candleBased(), etAt(2026, time.September, 26, 21, 0))

	if got.PreMarketVolume != 11 || got.PostMarketVolume != 22 {
		t.Fatalf("pre=%d post=%d, want the candle-based 11 and 22", got.PreMarketVolume, got.PostMarketVolume)
	}
}

func TestRealSessionVolumes_ClosedAfterAnEarlyCloseServesTheSession(t *testing.T) {
	tracker := trackerWithSession(etDay(2026, time.November, 27), 480_000, 538_000)

	got := withRealSessionVolumes(tracker, "AAPL", candleBased(), etAt(2026, time.November, 27, 17, 30))

	if got.PreMarketVolume != 480_000 || got.PostMarketVolume != 538_000 {
		t.Fatalf("pre=%d post=%d, want the consolidated 480000 and 538000", got.PreMarketVolume, got.PostMarketVolume)
	}
}

func TestRealSessionVolumes_ClosedWithOnlyThePostSideServesThePostAndKeepsTheCandlePre(t *testing.T) {
	tracker := intraday.NewDayVolumeTracker()
	tracker.SetSession(etDay(2026, time.September, 23), nil, map[string]int64{"AAPL": 538_000})

	got := withRealSessionVolumes(tracker, "AAPL", candleBased(), etAt(2026, time.September, 23, 21, 0))

	if got.PreMarketVolume != 11 || got.PostMarketVolume != 538_000 {
		t.Fatalf("pre=%d post=%d, want the candle-based 11 and the session 538000", got.PreMarketVolume, got.PostMarketVolume)
	}
}

func TestRealSessionVolumes_ClosedWithoutSessionUsesTheBoundaries(t *testing.T) {
	tracker := intraday.NewDayVolumeTracker()
	day := etDay(2026, time.September, 23)
	tracker.Update(day, map[string]int64{"AAPL": 5_000_000})
	tracker.SetBoundary(day, intraday.PreMarketEnd, map[string]int64{"AAPL": 480_000})
	tracker.SetBoundary(day, intraday.RegularEnd, map[string]int64{"AAPL": 4_000_000})

	got := withRealSessionVolumes(tracker, "AAPL", candleBased(), etAt(2026, time.September, 23, 20, 30))

	if got.PreMarketVolume != 480_000 || got.PostMarketVolume != 1_000_000 {
		t.Fatalf("pre=%d post=%d, want the boundary-based 480000 and 1000000", got.PreMarketVolume, got.PostMarketVolume)
	}
}

func TestRealSessionVolumes_ClosedOnSaturdayDoesNotUseFridaysBoundaries(t *testing.T) {
	tracker := intraday.NewDayVolumeTracker()
	friday := etDay(2026, time.September, 25)
	tracker.Update(friday, map[string]int64{"AAPL": 5_000_000})
	tracker.SetBoundary(friday, intraday.PreMarketEnd, map[string]int64{"AAPL": 480_000})
	tracker.SetBoundary(friday, intraday.RegularEnd, map[string]int64{"AAPL": 4_000_000})

	got := withRealSessionVolumes(tracker, "AAPL", candleBased(), etAt(2026, time.September, 26, 21, 0))

	if got.PreMarketVolume != 11 || got.PostMarketVolume != 22 {
		t.Fatalf("pre=%d post=%d, want the candle-based 11 and 22", got.PreMarketVolume, got.PostMarketVolume)
	}
}
