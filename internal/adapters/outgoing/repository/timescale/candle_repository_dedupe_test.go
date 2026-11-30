package timescale

import (
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
)

func TestDedupeCandles_Precedence(t *testing.T) {
	ts := time.Date(2026, 11, 30, 14, 0, 0, 0, time.UTC)
	obs1 := ts.Add(1 * time.Second)
	obs2 := ts.Add(2 * time.Second)

	tests := []struct {
		name      string
		entries   []verifiedCandle
		wantCount int
		wantClose float64
		wantVer   bool
	}{
		{
			name: "verified beats unverified with newer observed_at",
			entries: []verifiedCandle{
				{symbolID: 1, candle: domain.Candle{Timeframe: domain.M1, Timestamp: ts, Close: 10, ObservedAt: obs2}, verified: false},
				{symbolID: 1, candle: domain.Candle{Timeframe: domain.M1, Timestamp: ts, Close: 20}, verified: true},
			},
			wantCount: 1, wantClose: 20, wantVer: true,
		},
		{
			name: "unverified does not beat verified",
			entries: []verifiedCandle{
				{symbolID: 1, candle: domain.Candle{Timeframe: domain.M1, Timestamp: ts, Close: 20, ObservedAt: obs1}, verified: true},
				{symbolID: 1, candle: domain.Candle{Timeframe: domain.M1, Timestamp: ts, Close: 10, ObservedAt: obs2}, verified: false},
			},
			wantCount: 1, wantClose: 20, wantVer: true,
		},
		{
			name: "same verified newer observed_at wins",
			entries: []verifiedCandle{
				{symbolID: 1, candle: domain.Candle{Timeframe: domain.M1, Timestamp: ts, Close: 10, ObservedAt: obs1}, verified: true},
				{symbolID: 1, candle: domain.Candle{Timeframe: domain.M1, Timestamp: ts, Close: 30, ObservedAt: obs2}, verified: true},
				{symbolID: 1, candle: domain.Candle{Timeframe: domain.M1, Timestamp: ts, Close: 15, ObservedAt: obs1}, verified: true},
			},
			wantCount: 1, wantClose: 30, wantVer: true,
		},
		{
			name: "non-null observed_at beats null",
			entries: []verifiedCandle{
				{symbolID: 1, candle: domain.Candle{Timeframe: domain.M1, Timestamp: ts, Close: 10}, verified: true},
				{symbolID: 1, candle: domain.Candle{Timeframe: domain.M1, Timestamp: ts, Close: 25, ObservedAt: obs1}, verified: true},
				{symbolID: 1, candle: domain.Candle{Timeframe: domain.M1, Timestamp: ts, Close: 99}, verified: true},
			},
			wantCount: 1, wantClose: 25, wantVer: true,
		},
		{
			name: "equivalent UTC and local timestamps dedupe",
			entries: []verifiedCandle{
				{symbolID: 1, candle: domain.Candle{Timeframe: domain.M1, Timestamp: ts, Close: 10, ObservedAt: obs1}, verified: true},
				{symbolID: 1, candle: domain.Candle{Timeframe: domain.M1, Timestamp: ts.In(time.FixedZone("ET", -5*3600)), Close: 40, ObservedAt: obs2}, verified: true},
			},
			wantCount: 1, wantClose: 40, wantVer: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := dedupeCandles(tt.entries)
			if len(got) != tt.wantCount {
				t.Fatalf("len = %d, want %d", len(got), tt.wantCount)
			}
			if got[0].candle.Close != tt.wantClose || got[0].verified != tt.wantVer {
				t.Fatalf("got (close=%.1f, verified=%v), want (%.1f, %v)", got[0].candle.Close, got[0].verified, tt.wantClose, tt.wantVer)
			}
		})
	}
}
