package timescale

import (
	"fmt"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
)

const candleUpsertConflictClause = `
	ON CONFLICT (symbol_id, timeframe, ts) DO UPDATE SET
		open = EXCLUDED.open, high = EXCLUDED.high, low = EXCLUDED.low, close = EXCLUDED.close,
		volume = EXCLUDED.volume, trade_count = EXCLUDED.trade_count, vwap = EXCLUDED.vwap,
		verified = %[1]s.verified OR EXCLUDED.verified, last_written_at = now(), observed_at = EXCLUDED.observed_at
	WHERE (EXCLUDED.verified AND NOT %[1]s.verified) OR (EXCLUDED.verified = %[1]s.verified AND (%[1]s.observed_at IS NULL OR EXCLUDED.observed_at >= %[1]s.observed_at))`

const upsertCandleSQL = `
	INSERT INTO %[1]s (symbol_id, timeframe, ts, open, high, low, close, volume, trade_count, vwap, source, verified, last_written_at, observed_at)
	SELECT symbol_id, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, now(), COALESCE($13::timestamptz, now()) FROM tracked_symbols WHERE symbol = $1` + candleUpsertConflictClause

const upsertCandleUnnestSQL = `
	INSERT INTO %[1]s (symbol_id, timeframe, ts, open, high, low, close, volume, trade_count, vwap, source, verified, last_written_at, observed_at)
	SELECT u.symbol_id, u.timeframe, u.ts, u.open, u.high, u.low, u.close, u.volume, u.trade_count, u.vwap, u.source, u.verified, now(), COALESCE(u.observed_at, now())
	FROM unnest(
		$1::int[], $2::text[], $3::timestamptz[],
		$4::double precision[], $5::double precision[], $6::double precision[], $7::double precision[],
		$8::bigint[], $9::int[], $10::double precision[], $11::text[], $12::boolean[], $13::timestamptz[]
	) AS u(symbol_id, timeframe, ts, open, high, low, close, volume, trade_count, vwap, source, verified, observed_at)` + candleUpsertConflictClause

const upsertWatermarkByIDSQL = `
	INSERT INTO watermarks (symbol_id, timeframe, last_ts, updated_at)
	VALUES ($1, $2, $3, now())
	ON CONFLICT (symbol_id, timeframe) DO UPDATE SET
		last_ts = GREATEST(watermarks.last_ts, EXCLUDED.last_ts), updated_at = now()`

const resolveSymbolIDsSQL = `SELECT symbol, symbol_id FROM tracked_symbols WHERE symbol = ANY($1::text[])`

var (
	upsertCandleSQLCandles              = fmt.Sprintf(upsertCandleSQL, "candles")
	upsertCandleSQLCandlesHistory       = fmt.Sprintf(upsertCandleSQL, "candles_history")
	upsertCandleUnnestSQLCandles        = fmt.Sprintf(upsertCandleUnnestSQL, "candles")
	upsertCandleUnnestSQLCandlesHistory = fmt.Sprintf(upsertCandleUnnestSQL, "candles_history")
)

func selectCandleQuery(tf domain.Timeframe, candlesSQL, historySQL string) string {
	if candleTable(tf) == "candles_history" {
		return historySQL
	}
	return candlesSQL
}

func upsertCandleQuery(tf domain.Timeframe) string {
	return selectCandleQuery(tf, upsertCandleSQLCandles, upsertCandleSQLCandlesHistory)
}

func upsertCandleUnnestQuery(tf domain.Timeframe) string {
	return selectCandleQuery(tf, upsertCandleUnnestSQLCandles, upsertCandleUnnestSQLCandlesHistory)
}
