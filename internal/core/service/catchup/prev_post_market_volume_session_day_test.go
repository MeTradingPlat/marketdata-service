package catchup

import (
	"testing"
	"time"
)

func TestPostMarketSessionDay(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatalf("loading America/New_York: %v", err)
	}
	at := func(m time.Month, d, hour, minute int) time.Time {
		return time.Date(2026, m, d, hour, minute, 0, 0, loc)
	}
	day := func(m time.Month, d int) time.Time { return time.Date(2026, m, d, 0, 0, 0, 0, loc) }
	cases := map[string]struct{ now, want time.Time }{
		"friday after the post closes is friday":    {at(time.December, 4, 20, 5), day(time.December, 4)},
		"saturday is friday":                        {at(time.December, 5, 10, 0), day(time.December, 4)},
		"monday before the open is friday":          {at(time.December, 7, 3, 0), day(time.December, 4)},
		"friday before the open skips thanksgiving": {at(time.November, 27, 3, 0), day(time.November, 25)},
	}
	for name, tc := range cases {
		if got := postMarketSessionDay(tc.now); !got.Equal(tc.want) {
			t.Errorf("%s: got %s, want %s", name, got, tc.want)
		}
	}
}
