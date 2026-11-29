package catchup

import (
	"context"
	"sync"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
	"github.com/MeTradingPlat/marketdata-service/internal/core/ports/in"
)

type cutRetryIngest struct {
	in.IngestCandlesService
	mu    sync.Mutex
	calls map[string]int
	errs  map[string][]error
}

func (i *cutRetryIngest) Backfill(_ context.Context, sym string, _ domain.Timeframe) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.calls == nil {
		i.calls = make(map[string]int)
	}
	idx := i.calls[sym]
	i.calls[sym]++
	if idx < len(i.errs[sym]) {
		return i.errs[sym][idx]
	}
	return nil
}

func (i *cutRetryIngest) RecordTodaysClosedCandles([]domain.Candle) {}
