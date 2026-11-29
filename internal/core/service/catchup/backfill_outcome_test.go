package catchup

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
	"github.com/MeTradingPlat/marketdata-service/internal/core/service/ingestion"
)

func TestBackfillOutcome_EmptyAndErrored(t *testing.T) {
	prev := backfillRetryDelay
	backfillRetryDelay = time.Millisecond
	t.Cleanup(func() { backfillRetryDelay = prev })

	boom := errors.New("boom")
	ingest := &cutRetryIngest{errs: map[string][]error{
		"EMP": {ingestion.ErrEmptyBackfill, ingestion.ErrEmptyBackfill, ingestion.ErrEmptyBackfill},
		"ERR": {boom, boom, boom},
	}}
	if got := backfillOutcome(context.Background(), ingest, job{symbol: "EMP", tf: domain.D1}); got != outcomeEmpty {
		t.Fatalf("EMP got %s, want %s", got, outcomeEmpty)
	}
	if got := backfillOutcome(context.Background(), ingest, job{symbol: "ERR", tf: domain.D1}); got != outcomeErrored {
		t.Fatalf("ERR got %s, want %s", got, outcomeErrored)
	}
}
