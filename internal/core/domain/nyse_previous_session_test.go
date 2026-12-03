package domain

import (
	"testing"
	"time"
)

func TestPreviousNYSESessionDay(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatalf("loading America/New_York: %v", err)
	}
	at := func(y int, m time.Month, d, hour int) time.Time {
		return time.Date(y, m, d, hour, 0, 0, 0, loc)
	}
	cases := map[string]struct{ when, want time.Time }{
		"monday goes back to friday":                 {at(2026, time.September, 28, 10), at(2026, time.September, 25, 0)},
		"day after thanksgiving skips the holiday":   {at(2026, time.November, 27, 10), at(2026, time.November, 25, 0)},
		"saturday goes back to friday":               {at(2026, time.September, 26, 12), at(2026, time.September, 25, 0)},
		"midweek goes back to the previous week day": {at(2026, time.September, 23, 3), at(2026, time.September, 22, 0)},
		"day after new year jumps the holiday":       {at(2026, time.January, 2, 9), at(2025, time.December, 31, 0)},
	}
	for name, tc := range cases {
		if got := PreviousNYSESessionDay(tc.when); !got.Equal(tc.want) {
			t.Errorf("%s: got %s, want %s", name, got, tc.want)
		}
	}
}
