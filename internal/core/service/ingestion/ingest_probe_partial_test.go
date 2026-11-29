package ingestion_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
	"github.com/MeTradingPlat/marketdata-service/internal/core/service/ingestion"
	"github.com/MeTradingPlat/marketdata-service/internal/core/service/intraday"
	"github.com/MeTradingPlat/marketdata-service/internal/core/service/livecandles"
)

func TestBackfill_ProbeMaxDepthPartialSavesWithoutWatermark(t *testing.T) {
	candle := domain.Candle{
		Symbol:    "AAPL",
		Timeframe: domain.D1,
		Timestamp: time.Now().Add(-48 * time.Hour),
		Open:      10, High: 12, Low: 9, Close: 11, Volume: 500,
	}
	gw := &fakeGateway{
		probeResult: []domain.Candle{candle},
		probeErr:    domain.ErrPartialHistory,
	}
	repo := &fakeRepo{}
	svc := ingestion.NewIngestCandlesService(
		gw, repo,
		livecandles.NewBroadcaster[domain.Candle](),
		livecandles.NewBroadcaster[domain.IntradaySnapshot](),
		intraday.NewSnapshotTracker(),
		livecandles.NewDefaultRecentCache(),
		nil,
	)

	err := svc.Backfill(context.Background(), "AAPL", domain.D1)
	if !errors.Is(err, domain.ErrPartialHistory) {
		t.Fatalf("expected ErrPartialHistory, got %v", err)
	}
	if len(repo.saved) != 1 {
		t.Fatalf("expected 1 Save call, got %d", len(repo.saved))
	}
	if len(repo.savedWithWatermark) != 1 || repo.savedWithWatermark[0] {
		t.Fatalf("expected withWatermark=false, got %v", repo.savedWithWatermark)
	}
}
