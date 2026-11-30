package timescale

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CandleRepository struct {
	pool *pgxpool.Pool
	// writePool es un pool chico DEDICADO a Save() para que el streaming M1 no compita por slots con las lecturas de charts.
	writePool *pgxpool.Pool
	// snapshotPool es un pool chico DEDICADO a fundamentals/realtime en
	// lote (GetIntradaySessionsBatch/GetPreviousSessionCloseBatch) -- ver
	// storage.snapshotPoolConns: aisla esas dos consultas de las
	// agregaciones time_bucket de H1/D1 que compiten por el pool general.
	snapshotPool *pgxpool.Pool
	loadPool     *pgxpool.Pool
}

func NewCandleRepository(pool, writePool, snapshotPool, loadPool *pgxpool.Pool) *CandleRepository {
	if loadPool == nil {
		loadPool = writePool
	}
	return &CandleRepository{pool: pool, writePool: writePool, snapshotPool: snapshotPool, loadPool: loadPool}
}

const deadlockRetries = 5

// execWithDeadlockRetry reintenta ante un deadlock de Postgres (40P01); reintentar es seguro porque todo es UPSERT.
func execWithDeadlockRetry(ctx context.Context, exec func(context.Context) error) error {
	var err error
	for attempt := 0; attempt < deadlockRetries; attempt++ {
		err = exec(ctx)
		var pgErr *pgconn.PgError
		if err == nil || !errors.As(err, &pgErr) || pgErr.Code != "40P01" {
			return err
		}
		time.Sleep(time.Duration(attempt+1) * 200 * time.Millisecond)
	}
	return err
}

// updateLastVolumeSQL solo se encola para velas D1 -- la comparacion contra
// last_volume_ts evita que el re-fetch defensivo del catch-up nocturno
// (10 dias hacia atras, ver ingestion.IncrementalMargin) pise el volumen mas
// reciente con uno mas viejo si llega despues en el mismo batch.
const updateLastVolumeSQL = `
	UPDATE tracked_symbols SET last_volume = $2, last_volume_ts = $3
	WHERE symbol = $1 AND (last_volume_ts IS NULL OR last_volume_ts < $3)
`

// Todo timeframe deja watermark aqui; watermarks es una tabla chica que se lee por clave primaria sin tocar la hypertable.
func (r *CandleRepository) Save(ctx context.Context, candles []domain.Candle, withWatermark bool) error {
	if len(candles) == 0 {
		return nil
	}
	latestDailies := latestDailyBySymbol(candles)
	if withWatermark {
		return r.saveSetBased(ctx, candles, latestDailies)
	}
	return execWithDeadlockRetry(ctx, func(ctx context.Context) error {
		batch := buildCandleSaveBatch(candles, latestDailies)
		results := r.writePool.SendBatch(ctx, batch)
		affected, err := consumeCandleBatchResults(results, len(candles), len(latestDailies), false)
		if err != nil {
			return err
		}
		checkBatchRowsAffected(int64(len(candles)), affected, false)
		return nil
	})
}

func (r *CandleRepository) saveSetBased(ctx context.Context, candles, latestDailies []domain.Candle) error {
	symbolIDs, err := r.resolveSymbolIDs(ctx, candles)
	if err != nil {
		return err
	}
	groups, dedupedCount := groupCandlesBySeries(candles, symbolIDs, true)
	if len(groups) == 0 {
		return nil
	}
	return execWithDeadlockRetry(ctx, func(ctx context.Context) error {
		batch := buildSetBasedSaveBatch(groups, latestDailies)
		results := r.loadPool.SendBatch(ctx, batch)
		affected, err := consumeCandleBatchResults(results, len(groups), len(latestDailies), true)
		if err != nil {
			return err
		}
		checkBatchRowsAffected(int64(dedupedCount), affected, true)
		return nil
	})
}

func (r *CandleRepository) resolveSymbolIDs(ctx context.Context, candles []domain.Candle) (map[string]int32, error) {
	seen := make(map[string]struct{}, len(candles))
	symbols := make([]string, 0, len(candles))
	for _, c := range candles {
		if _, ok := seen[c.Symbol]; ok {
			continue
		}
		seen[c.Symbol] = struct{}{}
		symbols = append(symbols, c.Symbol)
	}
	rows, err := r.loadPool.Query(ctx, resolveSymbolIDsSQL, symbols)
	if err != nil {
		return nil, fmt.Errorf("resolving symbol IDs: %w", err)
	}
	defer rows.Close()
	ids := make(map[string]int32, len(symbols))
	for rows.Next() {
		var sym string
		var id int32
		if err := rows.Scan(&sym, &id); err != nil {
			return nil, fmt.Errorf("scanning symbol ID: %w", err)
		}
		ids[sym] = id
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating symbol IDs: %w", err)
	}
	return ids, nil
}
