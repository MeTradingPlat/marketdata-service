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

func TestProbeMaxDepth_ReturnsPartialHistoryOnTimeout(t *testing.T) {
	wsURL := startHistorySignalServer(t, func(conn *websocket.Conn, ch int, _ []json.RawMessage) {
		ts := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC).UnixMilli()
		sendCandleCompact(conn, ch, "AAPL{=1d}", ts, 0, true)
	})

	pool := NewCandlePool(func(ctx context.Context) (*DxLinkConn, error) {
		c := NewDxLinkConn(func() string { return wsURL }, func() string { return "tok" })
		return c, c.Connect(ctx)
	}, 1)
	defer pool.CloseAllConnections()

	prev := historyDeepWait
	historyDeepWait = 500 * time.Millisecond
	t.Cleanup(func() { historyDeepWait = prev })

	gw := NewGateway(nil, pool)
	candles, err := gw.ProbeMaxDepth(context.Background(), "AAPL", domain.D1)
	if !errors.Is(err, domain.ErrPartialHistory) {
		t.Fatalf("expected ErrPartialHistory, got %v", err)
	}
	if len(candles) != 1 {
		t.Fatalf("expected 1 partial candle, got %d", len(candles))
	}
}
