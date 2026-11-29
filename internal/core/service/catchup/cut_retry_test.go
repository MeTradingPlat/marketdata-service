package catchup

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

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

func TestBackfillOutcome_PartialImmediateCut(t *testing.T) {
	ingest := &cutRetryIngest{errs: map[string][]error{"AAPL": {domain.ErrPartialHistory}}}
	got := backfillOutcome(context.Background(), ingest, job{symbol: "AAPL", tf: domain.D1})
	if got != outcomeCut || ingest.calls["AAPL"] != 1 {
		t.Fatalf("got (%s, calls=%d), want (%s, calls=1)", got, ingest.calls["AAPL"], outcomeCut)
	}
}

func TestRunPhase_RetriesCutOnceAndReconcilesSummary(t *testing.T) {
	past := time.Now().Add(-48 * time.Hour)
	gw := &partialBatchGW{
		res: map[string][]domain.Candle{
			"B": {{Symbol: "B", Timeframe: domain.D1, Timestamp: past, Open: 1, High: 1, Low: 1, Close: 1}},
		},
		err: &domain.PartialBatchError{Incomplete: map[string]bool{"B": true}},
	}
	repo := &fakeSweepCandleRepo{watermarks: map[string]time.Time{"B": past}}
	ingest := &cutRetryIngest{errs: map[string][]error{
		"U": {domain.ErrPartialHistory, nil},
		"B": {domain.ErrPartialHistory},
	}}
	uncovered := []job{{symbol: "U", tf: domain.D1}}
	covered := []job{{symbol: "B", tf: domain.D1}}
	summary := newPhaseSummary(uncovered, covered)
	summary.merge(runUncoveredPhaseOutcome(context.Background(), ingest, uncovered, 2))
	runCoveredBatchesSummary(context.Background(), gw, repo, ingest, covered, domain.D1, 24*time.Hour, 2, summary)
	retryCutJobs(context.Background(), ingest, domain.D1, 2, summary)
	missing, _ := summary.missing(uncovered, covered)
	if summary.saved != 1 || summary.cut != 1 || missing != 0 || ingest.calls["U"] != 2 || ingest.calls["B"] != 1 {
		t.Fatalf("summary=%+v missing=%d calls=%v", summary, missing, ingest.calls)
	}
	var _ = errors.Is
}
