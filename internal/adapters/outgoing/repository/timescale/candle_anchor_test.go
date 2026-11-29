package timescale

import (
	"testing"
	"time"
)

func TestResolveCandleAnchor(t *testing.T) {
	before := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	wm := time.Date(2026, 11, 15, 0, 0, 0, 0, time.UTC)
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

	if got := resolveCandleAnchor(&before, &wm, now); !got.Equal(before) {
		t.Fatalf("with before: got %v, want %v", got, before)
	}
	if got := resolveCandleAnchor(nil, &wm, now); !got.Equal(wm) {
		t.Fatalf("with watermark: got %v, want %v", got, wm)
	}
	if got := resolveCandleAnchor(nil, nil, now); !got.Equal(now) {
		t.Fatalf("without watermark: got %v, want %v", got, now)
	}
}
