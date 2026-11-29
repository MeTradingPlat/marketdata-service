package catchup

import (
	"context"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
	"github.com/MeTradingPlat/marketdata-service/internal/core/ports/in"
	"github.com/MeTradingPlat/marketdata-service/internal/core/ports/out"
)

type partialBatchGW struct {
	out.MarketDataGateway
	res map[string][]domain.Candle
	err error
}

func (g *partialBatchGW) GetCandlesBatch(context.Context, domain.Timeframe, map[string]time.Time) (map[string][]domain.Candle, error) {
	return g.res, g.err
}

type saveCall struct {
	symbols   map[string]bool
	watermark bool
}

type partialBatchRepo struct {
	out.CandleRepository
	saves []saveCall
}

func (r *partialBatchRepo) Save(_ context.Context, candles []domain.Candle, withWatermark bool) error {
	syms := make(map[string]bool)
	for _, c := range candles {
		syms[c.Symbol] = true
	}
	r.saves = append(r.saves, saveCall{symbols: syms, watermark: withWatermark})
	return nil
}

type partialBatchIngest struct {
	in.IngestCandlesService
}

func (i *partialBatchIngest) RecordTodaysClosedCandles([]domain.Candle) {}
