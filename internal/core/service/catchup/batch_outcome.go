package catchup

import (
	"context"

	"github.com/MeTradingPlat/marketdata-service/internal/core/ports/in"
)

type batchOutcome struct {
	saved       int
	empty       []string
	cut         int
	cutJobs     []job
	upToDate    int
	skippedLive int
	errored     int
	noWatermark int
	partial     bool
	accounted   []string
}

func (o *batchOutcome) addAccounted(syms ...string) {
	o.accounted = append(o.accounted, syms...)
}

func (o *batchOutcome) recordCut(jobs ...job) {
	o.cut += len(jobs)
	o.cutJobs = append(o.cutJobs, jobs...)
}

func (o *batchOutcome) recordBackfill(ctx context.Context, ingest in.IngestCandlesService, j job) {
	switch backfillOutcome(ctx, ingest, j) {
	case outcomeSaved:
		o.saved++
	case outcomeEmpty:
		o.empty = append(o.empty, j.symbol)
	case outcomeCut:
		o.recordCut(j)
	default:
		o.errored++
	}
	o.addAccounted(j.symbol)
}
