package metadata

import (
	"testing"
	"time"
)

func TestRealSessionVolumes_PostMarketPreIsTheExtendedBaselineNotTheLiveExtended(t *testing.T) {
	tracker := trackerWith(20_300_000, 0, 0)
	tracker.SetExtended(sessionDay, map[string]int64{"AAPL": 512_000})
	tracker.SetExtendedBaseline(sessionDay, map[string]int64{"AAPL": 480_000})

	got := withRealSessionVolumes(tracker, "AAPL", candleBased(), etAt(2026, time.September, 23, 17, 0))

	if got.PreMarketVolume != 480_000 {
		t.Fatalf("pre = %d, want the frozen baseline 480000, not the live Extended", got.PreMarketVolume)
	}
}
