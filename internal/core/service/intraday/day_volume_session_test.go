package intraday

import (
	"testing"
	"time"
)

func TestDayVolumeTracker_SetSessionAndSession(t *testing.T) {
	day := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)
	tracker := NewDayVolumeTracker()
	tracker.SetSession(day, map[string]int64{"AAPL": 480_000}, map[string]int64{"AAPL": 538_000})

	pre, hasPre, post, hasPost, sessionDay := tracker.Session("AAPL")
	if !hasPre || !hasPost || pre != 480_000 || post != 538_000 || !sessionDay.Equal(day) {
		t.Fatalf("pre=%d hasPre=%v post=%d hasPost=%v day=%s, want 480000 and 538000 and %s", pre, hasPre, post, hasPost, sessionDay, day)
	}
	if _, hasPre, _, hasPost, _ := tracker.Session("MSFT"); hasPre || hasPost {
		t.Fatal("a symbol without a session row must not report one")
	}
}

func TestDayVolumeTracker_SessionReportsEachSideSeparately(t *testing.T) {
	tracker := NewDayVolumeTracker()
	tracker.SetSession(time.Date(2026, time.December, 2, 0, 0, 0, 0, time.UTC), nil, map[string]int64{"AAPL": 538_000})

	pre, hasPre, post, hasPost, _ := tracker.Session("AAPL")
	if hasPre || pre != 0 {
		t.Fatalf("pre=%d hasPre=%v, want no pre-market side", pre, hasPre)
	}
	if !hasPost || post != 538_000 {
		t.Fatalf("post=%d hasPost=%v, want 538000", post, hasPost)
	}
}

func TestDayVolumeTracker_ResetForANewDayDropsTheSession(t *testing.T) {
	day := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)
	tracker := NewDayVolumeTracker()
	tracker.SetSession(day, map[string]int64{"AAPL": 480_000}, map[string]int64{"AAPL": 538_000})
	tracker.Update(day.AddDate(0, 0, 1), map[string]int64{"AAPL": 1})

	if _, hasPre, _, hasPost, _ := tracker.Session("AAPL"); hasPre || hasPost {
		t.Fatal("a new day must drop the previous session's volumes")
	}
}
