package tastytrade

import (
	"testing"
	"time"
)

func TestLiveStartFrom(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	wm := now.Add(-3 * time.Hour)

	if got := liveStartFrom(wm, now, 24*time.Hour); !got.Equal(wm) {
		t.Fatalf("with watermark = %v, want %v", got, wm)
	}
	if got, want := liveStartFrom(time.Time{}, now, 24*time.Hour), now.Add(-24*time.Hour); !got.Equal(want) {
		t.Fatalf("no watermark = %v, want %v", got, want)
	}
	if got := liveStartFrom(time.Time{}, now, 0); !got.Equal(ProbeFromTime) {
		t.Fatalf("no window = %v, want ProbeFromTime", got)
	}
}
