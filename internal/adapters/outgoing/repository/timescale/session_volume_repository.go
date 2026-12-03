package timescale

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SessionVolumeRepository struct {
	pool *pgxpool.Pool
}

func NewSessionVolumeRepository(pool *pgxpool.Pool) *SessionVolumeRepository {
	return &SessionVolumeRepository{pool: pool}
}

const sessionVolumeRetentionDays = 30

const upsertSessionVolumeSQL = `
	INSERT INTO session_volumes (symbol_id, day, pre_market_volume, post_market_volume, updated_at)
	SELECT symbol_id, $2, $3, $4, now() FROM tracked_symbols WHERE symbol = $1
	ON CONFLICT (symbol_id, day) DO UPDATE
	SET pre_market_volume = COALESCE(EXCLUDED.pre_market_volume, session_volumes.pre_market_volume),
		post_market_volume = COALESCE(EXCLUDED.post_market_volume, session_volumes.post_market_volume),
		updated_at = now()`

const deleteOldSessionVolumesSQL = `DELETE FROM session_volumes WHERE day < $1`

func (r *SessionVolumeRepository) SaveSessionVolumes(ctx context.Context, day time.Time, pre, post map[string]int64) error {
	symbols := sessionVolumeSymbols(pre, post)
	if len(symbols) == 0 {
		return nil
	}
	batch := sessionVolumeBatch(day, symbols, pre, post)
	results := r.pool.SendBatch(ctx, batch)
	defer results.Close()
	for range symbols {
		if _, err := results.Exec(); err != nil {
			return fmt.Errorf("upserting session volume batch: %w", err)
		}
	}
	_, err := r.pool.Exec(ctx, deleteOldSessionVolumesSQL, day.AddDate(0, 0, -sessionVolumeRetentionDays))
	return err
}

func sessionVolumeSymbols(pre, post map[string]int64) map[string]struct{} {
	symbols := make(map[string]struct{}, len(pre)+len(post))
	for symbol := range pre {
		symbols[symbol] = struct{}{}
	}
	for symbol := range post {
		symbols[symbol] = struct{}{}
	}
	return symbols
}

func sessionVolumeBatch(day time.Time, symbols map[string]struct{}, pre, post map[string]int64) *pgx.Batch {
	batch := &pgx.Batch{}
	for symbol := range symbols {
		batch.Queue(upsertSessionVolumeSQL, symbol, day, nullableVolume(pre, symbol), nullableVolume(post, symbol))
	}
	return batch
}

func nullableVolume(volumes map[string]int64, symbol string) *int64 {
	volume, ok := volumes[symbol]
	if !ok {
		return nil
	}
	return &volume
}

const getSessionVolumesSQL = `
	SELECT s.symbol, v.pre_market_volume, v.post_market_volume
	FROM session_volumes v JOIN tracked_symbols s ON s.symbol_id = v.symbol_id
	WHERE s.symbol = ANY($1) AND v.day = $2`

func (r *SessionVolumeRepository) GetSessionVolumes(ctx context.Context, symbols []string, day time.Time) (map[string]int64, map[string]int64, error) {
	pre := make(map[string]int64)
	post := make(map[string]int64)
	rows, err := r.pool.Query(ctx, getSessionVolumesSQL, symbols, day)
	if err != nil {
		return pre, post, fmt.Errorf("loading session volumes for %d symbols: %w", len(symbols), err)
	}
	defer rows.Close()
	for rows.Next() {
		var symbol string
		var preMarket, postMarket *int64
		if err := rows.Scan(&symbol, &preMarket, &postMarket); err != nil {
			return pre, post, fmt.Errorf("scanning session volume: %w", err)
		}
		if preMarket != nil {
			pre[symbol] = *preMarket
		}
		if postMarket != nil {
			post[symbol] = *postMarket
		}
	}
	return pre, post, rows.Err()
}

const getPostMarketVolumesForDaySQL = `
	SELECT s.symbol, v.post_market_volume
	FROM session_volumes v JOIN tracked_symbols s ON s.symbol_id = v.symbol_id
	WHERE s.symbol = ANY($1) AND v.day = $2 AND v.post_market_volume IS NOT NULL`

func (r *SessionVolumeRepository) GetPostMarketVolumesForDay(ctx context.Context, symbols []string, day time.Time) (map[string]int64, error) {
	result := make(map[string]int64, len(symbols))
	rows, err := r.pool.Query(ctx, getPostMarketVolumesForDaySQL, symbols, day)
	if err != nil {
		return nil, fmt.Errorf("loading post market volumes for %d symbols: %w", len(symbols), err)
	}
	defer rows.Close()
	for rows.Next() {
		var symbol string
		var volume int64
		if err := rows.Scan(&symbol, &volume); err != nil {
			return nil, fmt.Errorf("scanning post market volume: %w", err)
		}
		result[symbol] = volume
	}
	return result, rows.Err()
}
