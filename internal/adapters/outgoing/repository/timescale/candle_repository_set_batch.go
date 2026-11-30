package timescale

import (
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
	"github.com/jackc/pgx/v5"
)

func buildSetBasedSaveBatch(groups []candleSeriesGroup, latestDailies []domain.Candle) *pgx.Batch {
	batch := &pgx.Batch{}
	for _, g := range groups {
		queueSeriesUnnest(batch, g)
		batch.Queue(upsertWatermarkByIDSQL, g.symbolID, string(g.timeframe), g.maxTS)
	}
	for _, c := range latestDailies {
		batch.Queue(updateLastVolumeSQL, c.Symbol, c.Volume, c.Timestamp)
	}
	return batch
}

func queueSeriesUnnest(batch *pgx.Batch, g candleSeriesGroup) {
	n := len(g.candles)
	symbolIDs := make([]int32, n)
	timeframes := make([]string, n)
	timestamps := make([]time.Time, n)
	opens := make([]float64, n)
	highs := make([]float64, n)
	lows := make([]float64, n)
	closes := make([]float64, n)
	volumes := make([]int64, n)
	tradeCounts := make([]int32, n)
	vwaps := make([]float64, n)
	sources := make([]string, n)
	verifieds := make([]bool, n)
	observedAts := make([]*time.Time, n)
	for i, entry := range g.candles {
		c := entry.candle
		symbolIDs[i] = entry.symbolID
		timeframes[i] = string(c.Timeframe)
		timestamps[i] = c.Timestamp
		opens[i] = c.Open
		highs[i] = c.High
		lows[i] = c.Low
		closes[i] = c.Close
		volumes[i] = c.Volume
		tradeCounts[i] = int32(c.TradeCount)
		vwaps[i] = c.VWAP
		sources[i] = c.Source
		verifieds[i] = entry.verified
		if !c.ObservedAt.IsZero() {
			obs := c.ObservedAt
			observedAts[i] = &obs
		}
	}
	batch.Queue(upsertCandleUnnestQuery(g.timeframe),
		symbolIDs, timeframes, timestamps, opens, highs, lows, closes,
		volumes, tradeCounts, vwaps, sources, verifieds, observedAts)
}
