package timescale

import (
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
)

type candleDedupeKey struct {
	symbolID  int32
	timeframe domain.Timeframe
	ts        time.Time
}

type verifiedCandle struct {
	symbolID int32
	candle   domain.Candle
	verified bool
}

func shouldReplaceCandle(cand, curr verifiedCandle) bool {
	if cand.verified != curr.verified {
		return cand.verified
	}
	if cand.candle.ObservedAt.IsZero() != curr.candle.ObservedAt.IsZero() {
		return !cand.candle.ObservedAt.IsZero()
	}
	if cand.candle.ObservedAt.IsZero() {
		return true
	}
	return !cand.candle.ObservedAt.Before(curr.candle.ObservedAt)
}

func dedupeCandles(entries []verifiedCandle) []verifiedCandle {
	byKey := make(map[candleDedupeKey]int, len(entries))
	out := make([]verifiedCandle, 0, len(entries))
	for _, entry := range entries {
		key := candleDedupeKey{
			symbolID:  entry.symbolID,
			timeframe: entry.candle.Timeframe,
			ts:        entry.candle.Timestamp.UTC().Truncate(0),
		}
		if idx, ok := byKey[key]; ok {
			if shouldReplaceCandle(entry, out[idx]) {
				out[idx] = entry
			}
			continue
		}
		byKey[key] = len(out)
		out = append(out, entry)
	}
	return out
}
