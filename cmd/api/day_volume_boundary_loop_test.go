package main

import (
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/service/intraday"
)

func TestDueDayBoundary(t *testing.T) {
	loc, _ := time.LoadLocation("America/New_York")
	at := func(day, hour, minute, second int) time.Time {
		return time.Date(2026, 9, day, hour, minute, second, 0, loc)
	}
	cases := map[string]struct {
		when     time.Time
		wantKind intraday.DayBoundary
		wantDue  bool
	}{
		"too early for pre-market end": {at(23, 9, 25, 0), 0, false},
		"start of pre-market end":      {at(23, 9, 26, 0), intraday.PreMarketEnd, true},
		"end of pre-market window":     {at(23, 9, 27, 59), intraday.PreMarketEnd, true},
		"too late for pre-market end":  {at(23, 9, 28, 0), 0, false},
		"before the closing cross":     {at(23, 16, 0, 30), 0, false},
		"start of regular end":         {at(23, 16, 1, 0), intraday.RegularEnd, true},
		"end of regular window":        {at(23, 16, 3, 59), intraday.RegularEnd, true},
		"after the regular window":     {at(23, 16, 4, 0), 0, false},
		"weekend":                      {at(26, 9, 29, 0), 0, false},
		"early close regular end":      {time.Date(2026, 11, 27, 13, 1, 0, 0, loc), intraday.RegularEnd, true},
		"early close 16:01 ignored":    {time.Date(2026, 11, 27, 16, 1, 0, 0, loc), 0, false},
		"before the post end":          {at(23, 19, 55, 0), 0, false},
		"start of post end":            {at(23, 19, 56, 0), intraday.PostMarketEnd, true},
		"end of post end window":       {at(23, 19, 57, 59), intraday.PostMarketEnd, true},
		"after the post end window":    {at(23, 19, 58, 0), 0, false},
		"early close post end":         {time.Date(2026, 11, 27, 16, 56, 0, 0, loc), intraday.PostMarketEnd, true},
		"early close after post end":   {time.Date(2026, 11, 27, 16, 58, 0, 0, loc), 0, false},
		"thanksgiving pre-market end":  {time.Date(2026, 11, 26, 9, 26, 0, 0, loc), 0, false},
		"thanksgiving regular end":     {time.Date(2026, 11, 26, 16, 1, 0, 0, loc), 0, false},
		"thanksgiving post end":        {time.Date(2026, 11, 26, 19, 56, 0, 0, loc), 0, false},
	}
	for name, tc := range cases {
		kind, due := dueDayBoundary(tc.when)
		if due != tc.wantDue || (due && kind != tc.wantKind) {
			t.Errorf("%s: got kind=%v due=%v, want kind=%v due=%v", name, kind, due, tc.wantKind, tc.wantDue)
		}
	}
}

func TestIsBoundaryCaptureTooLate(t *testing.T) {
	loc, _ := time.LoadLocation("America/New_York")
	at := func(hour, minute, second int) time.Time { return time.Date(2026, 9, 23, hour, minute, second, 0, loc) }

	if isBoundaryCaptureTooLate(intraday.PreMarketEnd, at(9, 29, 59)) {
		t.Error("a pre-market capture that ended before the open is still valid")
	}
	if !isBoundaryCaptureTooLate(intraday.PreMarketEnd, at(9, 39, 7)) {
		t.Error("a pre-market capture that ended after the open includes regular-session volume and must be discarded")
	}
	if isBoundaryCaptureTooLate(intraday.RegularEnd, at(16, 9, 0)) {
		t.Error("the regular-close boundary has no upper deadline")
	}
}
