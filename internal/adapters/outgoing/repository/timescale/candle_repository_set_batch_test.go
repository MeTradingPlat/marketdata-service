package timescale

import (
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestGroupCandlesBySeries_OneWatermarkPerSymbolTF(t *testing.T) {
	t1 := time.Date(2026, 11, 28, 15, 0, 0, 0, time.UTC)
	t2 := t1.Add(time.Minute)
	t3 := t1.Add(24 * time.Hour)
	candles := []domain.Candle{
		{Symbol: "AAPL", Timeframe: domain.M1, Timestamp: t2, Close: 2},
		{Symbol: "AAPL", Timeframe: domain.M1, Timestamp: t1, Close: 1},
		{Symbol: "AAPL", Timeframe: domain.D1, Timestamp: t3, Close: 3},
		{Symbol: "UNKNOWN", Timeframe: domain.D1, Timestamp: t3, Close: 9},
	}
	groups, count := groupCandlesBySeries(candles, map[string]int32{"AAPL": 42}, true)
	if count != 3 || len(groups) != 2 {
		t.Fatalf("got count=%d groups=%d, want 3 and 2", count, len(groups))
	}
	if groups[0].timeframe != domain.D1 || !groups[0].maxTS.Equal(t3) {
		t.Fatalf("group[0] = (%s, %v), want (D1, %v)", groups[0].timeframe, groups[0].maxTS, t3)
	}
	if groups[1].timeframe != domain.M1 || !groups[1].maxTS.Equal(t2) || len(groups[1].candles) != 2 {
		t.Fatalf("group[1] = (%s, %v, len=%d), want (M1, %v, 2)", groups[1].timeframe, groups[1].maxTS, len(groups[1].candles), t2)
	}
}

func TestBuildSetBasedSaveBatch_StatementCountAndArgs(t *testing.T) {
	t1 := time.Date(2026, 11, 28, 15, 0, 0, 0, time.UTC)
	t2 := t1.Add(time.Minute)
	candles := []domain.Candle{
		{Symbol: "AAPL", Timeframe: domain.M1, Timestamp: t1, Close: 100},
		{Symbol: "AAPL", Timeframe: domain.M1, Timestamp: t2, Close: 101, ObservedAt: t2},
		{Symbol: "AAPL", Timeframe: domain.D1, Timestamp: t2, Close: 102},
	}
	groups, _ := groupCandlesBySeries(candles, map[string]int32{"AAPL": 7}, true)
	dailies := []domain.Candle{{Symbol: "AAPL", Timeframe: domain.D1, Timestamp: t2, Volume: 500}}

	batch := buildSetBasedSaveBatch(groups, dailies)
	if batch.Len() != 5 {
		t.Fatalf("batch.Len() = %d, want 5", batch.Len())
	}
	if batch.QueuedQueries[0].SQL != upsertCandleUnnestSQLCandlesHistory {
		t.Fatalf("expected D1 group to route to candles_history")
	}
	if batch.QueuedQueries[2].SQL != upsertCandleUnnestSQLCandles {
		t.Fatalf("expected M1 group to route to candles")
	}
	if batch.QueuedQueries[3].SQL != upsertWatermarkByIDSQL {
		t.Fatalf("expected watermark query after unnest")
	}
	obsArg := batch.QueuedQueries[2].Arguments[12].([]*time.Time)
	if len(obsArg) != 2 || obsArg[0] != nil || obsArg[1] == nil || !obsArg[1].Equal(t2) {
		t.Fatalf("unexpected observed_at slice: %#v", obsArg)
	}
}

func TestReadCandleBatchResults_SetBasedMultiRow(t *testing.T) {
	execer := &fakeBatchResultExecer{tags: []pgconn.CommandTag{
		pgconn.NewCommandTag("INSERT 0 5"),
		pgconn.NewCommandTag("INSERT 0 1"),
		pgconn.NewCommandTag("UPDATE 1"),
	}}
	affected, err := consumeCandleBatchResults(execer, 1, 1, true)
	if err != nil || affected != 5 {
		t.Fatalf("got (%d, %v), want (5, nil)", affected, err)
	}
}
