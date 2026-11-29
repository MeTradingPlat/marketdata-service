package catchup

import (
	"context"
	"errors"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
	"github.com/MeTradingPlat/marketdata-service/internal/core/ports/in"
	"github.com/MeTradingPlat/marketdata-service/internal/core/ports/out"
	"github.com/rs/zerolog/log"
)

func fetchAndSaveBatchOutcome(ctx context.Context, gateway out.MarketDataGateway, candles out.CandleRepository, ingest in.IngestCandlesService, froms map[string]time.Time, tf domain.Timeframe, o *batchOutcome) {
	result, err := gateway.GetCandlesBatch(ctx, tf, froms)
	if err == nil || errors.Is(err, domain.ErrPartialHistory) {
		incomplete := incompleteBatchSymbols(froms, err)
		if len(incomplete) > 0 {
			log.Warn().Str("timeframe", string(tf)).Int("symbols", len(froms)).Int("incomplete", len(incomplete)).Msg("universe sweep batch cut by timeout, saving without watermark")
			o.partial = true
		}
		completeRes, cutRes := splitBatchByCompleteness(froms, result, incomplete, tf, o)
		saveBatchOutcome(ctx, candles, ingest, completeRes, tf, true, o)
		saveBatchOutcome(ctx, candles, ingest, cutRes, tf, false, o)
		return
	}
	log.Warn().Err(err).Str("timeframe", string(tf)).Int("symbols", len(froms)).Msg("universe sweep batch fetch failed, falling back to per-symbol backfill")
	for symbol := range froms {
		o.recordBackfill(ctx, ingest, job{symbol: symbol, tf: tf})
	}
}

func incompleteBatchSymbols(froms map[string]time.Time, err error) map[string]bool {
	if err == nil {
		return nil
	}
	var pbe *domain.PartialBatchError
	if errors.As(err, &pbe) && pbe != nil {
		return pbe.Incomplete
	}
	all := make(map[string]bool, len(froms))
	for sym := range froms {
		all[sym] = true
	}
	return all
}

func splitBatchByCompleteness(froms map[string]time.Time, result map[string][]domain.Candle, incomplete map[string]bool, tf domain.Timeframe, o *batchOutcome) (complete, cut map[string][]domain.Candle) {
	complete = make(map[string][]domain.Candle)
	cut = make(map[string][]domain.Candle)
	for sym := range froms {
		bars := result[sym]
		if len(bars) == 0 {
			recordEmptyOrCut(sym, tf, incomplete[sym], o)
			continue
		}
		if incomplete[sym] {
			cut[sym] = bars
		} else {
			complete[sym] = bars
		}
	}
	return complete, cut
}

func recordEmptyOrCut(sym string, tf domain.Timeframe, isCut bool, o *batchOutcome) {
	if isCut {
		o.recordCut(job{symbol: sym, tf: tf})
	} else {
		o.empty = append(o.empty, sym)
	}
	o.addAccounted(sym)
}

func saveBatchOutcome(ctx context.Context, candles out.CandleRepository, ingest in.IngestCandlesService, result map[string][]domain.Candle, tf domain.Timeframe, withWatermark bool, o *batchOutcome) {
	if len(result) == 0 {
		return
	}
	merged, bySymbol, emptyClosed := collectClosedBatch(result)
	for _, sym := range emptyClosed {
		recordEmptyOrCut(sym, tf, !withWatermark, o)
	}
	if len(merged) == 0 {
		return
	}
	if err := candles.Save(ctx, merged, withWatermark); err != nil {
		log.Warn().Err(err).Str("timeframe", string(tf)).Int("symbols", len(bySymbol)).Msg("universe sweep batch save failed, falling back to per-symbol backfill")
		for symbol := range bySymbol {
			o.recordBackfill(ctx, ingest, job{symbol: symbol, tf: tf})
		}
		return
	}
	ingest.RecordTodaysClosedCandles(merged)
	if withWatermark {
		o.saved += len(bySymbol)
	} else {
		for symbol := range bySymbol {
			o.recordCut(job{symbol: symbol, tf: tf})
		}
	}
	for symbol := range bySymbol {
		o.addAccounted(symbol)
	}
}
