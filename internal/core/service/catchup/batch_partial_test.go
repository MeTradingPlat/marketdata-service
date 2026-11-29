package catchup

import (
	"context"
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
)

func TestFetchAndSaveBatchOutcome_MixedPartialBatch(t *testing.T) {
	past := time.Now().Add(-48 * time.Hour)
	froms := map[string]time.Time{"OK": past, "EMP": past, "CUT": past, "CUTEMP": past}
	gw := &partialBatchGW{
		res: map[string][]domain.Candle{
			"OK":  {{Symbol: "OK", Timeframe: domain.D1, Timestamp: past, Open: 1, High: 1, Low: 1, Close: 1}},
			"CUT": {{Symbol: "CUT", Timeframe: domain.D1, Timestamp: past, Open: 2, High: 2, Low: 2, Close: 2}},
		},
		err: &domain.PartialBatchError{Incomplete: map[string]bool{"CUT": true, "CUTEMP": true}},
	}
	repo := &partialBatchRepo{}
	var o batchOutcome
	fetchAndSaveBatchOutcome(context.Background(), gw, repo, &partialBatchIngest{}, froms, domain.D1, &o)

	if !o.partial || o.saved != 1 || o.cut != 2 || len(o.empty) != 1 || o.empty[0] != "EMP" {
		t.Fatalf("unexpected outcome: %+v", o)
	}
	if len(repo.saves) != 2 || repo.saves[0].watermark == repo.saves[1].watermark {
		t.Fatalf("expected 2 separate Save calls (true and false), got %+v", repo.saves)
	}
}
