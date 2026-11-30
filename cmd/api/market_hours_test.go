package main

import (
	"testing"
	"time"
)

func TestIsMarketClosedAt(t *testing.T) {
	loc := easternTime()
	at := func(month time.Month, day, hour, minute int) time.Time {
		return time.Date(2026, month, day, hour, minute, 0, 0, loc)
	}
	cases := map[string]struct {
		when time.Time
		want bool
	}{
		"saturday":            {at(time.November, 28, 12, 0), true},
		"monday before pre":   {at(time.November, 30, 3, 59), true},
		"monday pre-market":   {at(time.November, 30, 6, 0), false},
		"monday regular":      {at(time.November, 30, 12, 0), false},
		"monday post-market":  {at(time.November, 30, 19, 59), false},
		"monday after post":   {at(time.November, 30, 20, 5), true},
		"early close post":    {at(time.November, 27, 18, 0), true},
		"thanksgiving closed": {at(time.November, 26, 12, 0), true},
	}
	for name, tc := range cases {
		if got := isMarketClosedAt(tc.when); got != tc.want {
			t.Errorf("%s: got %v, want %v", name, got, tc.want)
		}
	}
}
