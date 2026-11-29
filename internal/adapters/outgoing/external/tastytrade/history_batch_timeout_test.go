package tastytrade

import (
	"context"
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
)

func TestFetchHistoryBatch_TimeoutReturnsPartialBatchError(t *testing.T) {
	p := newPoolFromServer(t, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()
	froms := map[string]time.Time{"AAPL": time.Now().Add(-time.Hour)}
	if _, err := p.FetchHistoryBatch(ctx, domain.D1, froms); err == nil {
		t.Fatal("expected error on timeout/deadline")
	}
}
