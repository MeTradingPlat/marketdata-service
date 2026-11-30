package timescale

import (
	"sort"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
)

type candleSeriesKey struct {
	symbolID  int32
	timeframe domain.Timeframe
}

type candleSeriesGroup struct {
	symbolID  int32
	timeframe domain.Timeframe
	candles   []verifiedCandle
	maxTS     time.Time
}

func groupCandlesBySeries(candles []domain.Candle, symbolIDs map[string]int32, verified bool) ([]candleSeriesGroup, int) {
	entries := make([]verifiedCandle, 0, len(candles))
	for _, c := range candles {
		id, ok := symbolIDs[c.Symbol]
		if !ok {
			continue
		}
		entries = append(entries, verifiedCandle{symbolID: id, candle: c, verified: verified})
	}
	deduped := dedupeCandles(entries)
	bySeries := make(map[candleSeriesKey]*candleSeriesGroup)
	for _, entry := range deduped {
		key := candleSeriesKey{symbolID: entry.symbolID, timeframe: entry.candle.Timeframe}
		g, ok := bySeries[key]
		if !ok {
			g = &candleSeriesGroup{symbolID: entry.symbolID, timeframe: entry.candle.Timeframe, maxTS: entry.candle.Timestamp}
			bySeries[key] = g
		}
		if entry.candle.Timestamp.After(g.maxTS) {
			g.maxTS = entry.candle.Timestamp
		}
		g.candles = append(g.candles, entry)
	}
	groups := make([]candleSeriesGroup, 0, len(bySeries))
	for _, g := range bySeries {
		sort.Slice(g.candles, func(i, j int) bool {
			return g.candles[i].candle.Timestamp.Before(g.candles[j].candle.Timestamp)
		})
		groups = append(groups, *g)
	}
	sort.Slice(groups, func(i, j int) bool {
		if groups[i].symbolID != groups[j].symbolID {
			return groups[i].symbolID < groups[j].symbolID
		}
		return groups[i].timeframe < groups[j].timeframe
	})
	return groups, len(deduped)
}
