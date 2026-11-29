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

func TestFetchHistoryWithWait_SignalsAndFallback(t *testing.T) {
	ts := time.Now().Add(-time.Hour).UnixMilli()
	tests := []struct {
		name     string
		flags    int
		withOHLC bool
		wantErr  error
		wantLen  int
	}{
		{"signal empty", eventFlagRemoveEvent | eventFlagSnapshotEnd, false, nil, 0},
		{"no signal with candle", 0, true, domain.ErrPartialHistory, 1},
		{"snip with candle", eventFlagSnapshotSnip, true, nil, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := newPoolFromServer(t, func(conn *websocket.Conn, ch int, _ []json.RawMessage) {
				sendCandleCompact(conn, ch, "AAPL{=d}", ts, tt.flags, tt.withOHLC)
			})
			got, err := p.FetchHistoryWithWait(context.Background(), "AAPL", domain.D1, time.Now().Add(-2*time.Hour), 2*time.Second)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if len(got) != tt.wantLen {
				t.Fatalf("len(candles) = %d, want %d", len(got), tt.wantLen)
			}
		})
	}
}

func TestFetchBatchOnChannel_DeadlineReturnsPartialBatchError(t *testing.T) {
	p := newPoolFromServer(t, func(conn *websocket.Conn, ch int, _ []json.RawMessage) {
		ts := time.Now().Add(-time.Hour).UnixMilli()
		sendCandleCompact(conn, ch, "AAPL{=d}", ts, eventFlagSnapshotEnd, true)
	})
	ch, err := p.allocator.allocate(context.Background(), candleKey("AAPL", domain.D1), candleKey("MSFT", domain.D1))
	if err != nil {
		t.Fatalf("allocate: %v", err)
	}
	collector := newBatchHistoryCollector(domain.D1)
	active, dispatchIDs := p.registerBatchDispatch([]string{"AAPL", "MSFT"}, domain.D1, collector)
	collector.setRequested(active)
	res, err := p.fetchBatchOnChannel(context.Background(), ch, active, domain.D1, map[string]time.Time{"AAPL": time.Now(), "MSFT": time.Now()}, collector, dispatchIDs, &historySubReservation{})
	var pErr *domain.PartialBatchError
	if !errors.As(err, &pErr) || len(pErr.Incomplete) != 1 || !pErr.Incomplete["MSFT"] || len(res["AAPL"]) != 1 {
		t.Fatalf("got res=%v err=%v, want PartialBatchError{MSFT}", res, err)
	}
}
