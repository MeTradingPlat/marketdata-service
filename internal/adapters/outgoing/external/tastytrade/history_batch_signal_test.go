package tastytrade

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
	"github.com/gorilla/websocket"
)

func newPoolFromServer(t *testing.T, onAdd func(*websocket.Conn, int, []json.RawMessage)) *CandlePool {
	t.Helper()
	factory, _ := newTestConnFactory(t, startHistorySignalServer(t, onAdd))
	return NewCandlePool(factory, 1)
}

func TestFetchHistoryBatch_AllSignaledEvenEmpty(t *testing.T) {
	p := newPoolFromServer(t, func(conn *websocket.Conn, ch int, _ []json.RawMessage) {
		ts := time.Now().Add(-time.Hour).UnixMilli()
		sendCandleCompact(conn, ch, "AAPL{=d}", ts, eventFlagRemoveEvent|eventFlagSnapshotEnd, false)
		sendCandleCompact(conn, ch, "MSFT{=d}", ts, eventFlagRemoveEvent|eventFlagSnapshotEnd, false)
	})
	froms := map[string]time.Time{"AAPL": time.Now().Add(-time.Hour), "MSFT": time.Now().Add(-time.Hour)}
	start := time.Now()
	res, err := p.FetchHistoryBatch(context.Background(), domain.D1, froms)
	if err != nil {
		t.Fatalf("FetchHistoryBatch err = %v, want nil", err)
	}
	if len(res) != 0 {
		t.Fatalf("len(res) = %d, want 0", len(res))
	}
	if elapsed := time.Since(start); elapsed >= historyQuietPeriod {
		t.Fatalf("took %v, expected immediate settle without waiting %v", elapsed, historyQuietPeriod)
	}
}

func TestFetchHistoryBatch_OneMissingSignalReturnsPartialBatchError(t *testing.T) {
	p := newPoolFromServer(t, func(conn *websocket.Conn, ch int, _ []json.RawMessage) {
		ts := time.Now().Add(-time.Hour).UnixMilli()
		sendCandleCompact(conn, ch, "AAPL{=d}", ts, eventFlagSnapshotEnd, true)
		sendCandleCompact(conn, ch, "MSFT{=d}", ts, 0, true)
	})
	froms := map[string]time.Time{"AAPL": time.Now().Add(-time.Hour), "MSFT": time.Now().Add(-time.Hour)}
	res, err := p.FetchHistoryBatch(context.Background(), domain.D1, froms)
	if !errors.Is(err, domain.ErrPartialHistory) {
		t.Fatalf("err = %v, want ErrPartialHistory", err)
	}
	var pErr *domain.PartialBatchError
	if !errors.As(err, &pErr) || len(pErr.Incomplete) != 1 || !pErr.Incomplete["MSFT"] {
		t.Fatalf("PartialBatchError = %+v, want only MSFT", pErr)
	}
	if len(res["AAPL"]) != 1 || len(res["MSFT"]) != 1 {
		t.Fatalf("expected candles for both symbols, got %+v", res)
	}
}

func TestFetchHistoryBatch_TimeoutReturnsPartialBatchError(t *testing.T) {
	p := newPoolFromServer(t, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()
	froms := map[string]time.Time{"AAPL": time.Now().Add(-time.Hour)}
	if _, err := p.FetchHistoryBatch(ctx, domain.D1, froms); err == nil {
		t.Fatal("expected error on timeout/deadline")
	}
}
