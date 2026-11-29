package tastytrade

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
	"github.com/gorilla/websocket"
)

type recordedSubMsg struct {
	Add    []feedSubscriptionItem `json:"add"`
	Remove []feedSubscriptionItem `json:"remove"`
}

func newRateRejectTestPool(t *testing.T, wsURL string) (*CandlePool, *pooledConnection, *pooledChannel) {
	t.Helper()
	factory, _ := newTestConnFactory(t, wsURL)
	p := newTestPool()
	p.dispatch = make(map[string]dispatchEntry)
	p.liveDayVolume = make(map[string]liveDayVolumeEntry)
	p.allocator = newChannelAllocator(factory, p.wireChannel, p.handleConnectionReconnect, 1)
	p.allocator.onRateReject = p.handleChannelRateReject
	p.allocator.onSizeReject = p.handleChannelSizeReject
	if err := p.SubscribeLive(context.Background(), "AAA", time.Now(), func(domain.Candle) {}, nil); err != nil {
		t.Fatalf("SubscribeLive AAA: %v", err)
	}
	pc := p.allocator.connections[0]
	ch := pc.channels[0]
	return p, pc, ch
}

func startRateRejectFakeServer(t *testing.T) (string, <-chan recordedSubMsg) {
	t.Helper()
	subCh := make(chan recordedSubMsg, 64)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				return
			}
			handleFakeDxLinkMsg(conn, msg, subCh)
		}
	}))
	t.Cleanup(srv.Close)
	return "ws" + strings.TrimPrefix(srv.URL, "http"), subCh
}
