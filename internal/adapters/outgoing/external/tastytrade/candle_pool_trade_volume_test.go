package tastytrade

import (
	"context"
	"encoding/json"
	"github.com/MeTradingPlat/marketdata-service/internal/core/ports/out"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// startFakeDxLinkServerWithTrade es startFakeDxLinkServer (ver
// dxlink_fake_server_test.go) mas el envio de un FEED_DATA "Trade" apenas
// llega la FEED_SUBSCRIPTION -- el snapshot en vivo que confirmamos el
// 2026-09-22 contra el pool real (dayVolume llega apenas se suscribe, sin
// esperar un tick nuevo).
func startFakeDxLinkServerWithTrade(t *testing.T, dayVolumes map[string]float64) string {
	t.Helper()
	upgrader := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				return
			}
			var env struct {
				Type    string                 `json:"type"`
				Channel int                    `json:"channel"`
				Add     []feedSubscriptionItem `json:"add"`
			}
			if err := json.Unmarshal(msg, &env); err != nil {
				continue
			}
			switch env.Type {
			case "SETUP":
				_ = conn.WriteJSON(map[string]any{"type": "SETUP", "channel": 0})
			case "AUTH":
				_ = conn.WriteJSON(map[string]any{"type": "AUTH_STATE", "channel": 0, "state": "AUTHORIZED"})
			case "CHANNEL_REQUEST":
				_ = conn.WriteJSON(map[string]any{"type": "CHANNEL_OPENED", "channel": env.Channel, "service": "FEED"})
			case "FEED_SETUP":
				_ = conn.WriteJSON(map[string]any{"type": "FEED_CONFIG", "channel": env.Channel})
			case "FEED_SUBSCRIPTION":
				if len(env.Add) == 0 || env.Add[0].Type != "Trade" {
					continue
				}
				var data []interface{}
				for _, item := range env.Add {
					v, ok := dayVolumes[item.Symbol]
					if !ok {
						continue
					}
					data = append(data, "Trade", []interface{}{item.Symbol, v})
				}
				_ = conn.WriteJSON(map[string]any{"type": "FEED_DATA", "channel": env.Channel, "data": data})
			}
		}
	}))
	t.Cleanup(srv.Close)
	return "ws" + strings.TrimPrefix(srv.URL, "http")
}

func TestFetchDayVolumes_ReturnsTheDayVolumeOfEachSymbolThatHasOne(t *testing.T) {
	useFastTradePasses(t)
	wsURL := startFakeDxLinkServerWithTrade(t, map[string]float64{"SPY": 5_468_232, "AAPL": 9_491_383})
	connFactory := func(ctx context.Context) (*DxLinkConn, error) {
		c := NewDxLinkConn(func() string { return wsURL }, func() string { return "token" })
		if err := c.Connect(ctx); err != nil {
			return nil, err
		}
		return c, nil
	}
	pool := NewCandlePool(connFactory, defaultMaxConnections)

	got := pool.FetchDayVolumes(context.Background(), []string{"SPY", "AAPL", "MDXH"})

	if got["SPY"] != 5_468_232 {
		t.Errorf("SPY = %d, want 5468232", got["SPY"])
	}
	if got["AAPL"] != 9_491_383 {
		t.Errorf("AAPL = %d, want 9491383", got["AAPL"])
	}
	if _, ok := got["MDXH"]; ok {
		t.Errorf("MDXH should be absent (the fake server has no dayVolume for it), got %v", got["MDXH"])
	}
}

func TestFetchDayVolumes_UsesTheLiveValueWithoutDialingWhenEveryoneHasOne(t *testing.T) {
	dialed := false
	connFactory := func(ctx context.Context) (*DxLinkConn, error) {
		dialed = true
		return nil, nil
	}
	pool := NewCandlePool(connFactory, defaultMaxConnections)
	spyVolume := 100.0
	ch := newDxLinkChannel(1, nil)
	pool.liveTrades.register("SPY", ch)
	pool.liveTrades.markReceived("SPY", ch)
	pool.handleLiveTradeVolume(rawTradeEvent{Symbol: "SPY", DayVolume: &spyVolume})

	got := pool.FetchDayVolumes(context.Background(), []string{"SPY"})

	if got["SPY"] != 100 {
		t.Fatalf("SPY = %d, want 100 from the live value", got["SPY"])
	}
	if dialed {
		t.Fatal("a symbol already resolved live must not fall back to the batch fetch")
	}
}

func TestFetchDayVolumes_OnlyBatchFetchesSymbolsMissingALiveValue(t *testing.T) {
	useFastTradePasses(t)
	wsURL := startFakeDxLinkServerWithTrade(t, map[string]float64{"AAPL": 9_491_383})
	connFactory := func(ctx context.Context) (*DxLinkConn, error) {
		c := NewDxLinkConn(func() string { return wsURL }, func() string { return "token" })
		if err := c.Connect(ctx); err != nil {
			return nil, err
		}
		return c, nil
	}
	pool := NewCandlePool(connFactory, defaultMaxConnections)
	spyVolume := 5_468_232.0
	ch := newDxLinkChannel(1, nil)
	pool.liveTrades.register("SPY", ch)
	pool.liveTrades.markReceived("SPY", ch)
	pool.handleLiveTradeVolume(rawTradeEvent{Symbol: "SPY", DayVolume: &spyVolume})

	got := pool.FetchDayVolumes(context.Background(), []string{"SPY", "AAPL"})

	if got["SPY"] != 5_468_232 {
		t.Errorf("SPY = %d, want the live value 5468232", got["SPY"])
	}
	if got["AAPL"] != 9_491_383 {
		t.Errorf("AAPL = %d, want the batch-fetched value 9491383", got["AAPL"])
	}
}

func TestFetchDayVolumes_EmptyInputReturnsEmptyWithoutDialing(t *testing.T) {
	dialed := false
	connFactory := func(ctx context.Context) (*DxLinkConn, error) {
		dialed = true
		return nil, nil
	}
	pool := NewCandlePool(connFactory, defaultMaxConnections)

	got := pool.FetchDayVolumes(context.Background(), nil)

	if len(got) != 0 {
		t.Fatalf("got %v, want empty", got)
	}
	if dialed {
		t.Fatal("should not open any connection for an empty symbol list")
	}
}

func useFastTradePasses(t *testing.T) {
	t.Helper()
	previous := tradePasses
	tradePasses = []tradePass{{quiet: 150 * time.Millisecond, maxWait: 500 * time.Millisecond}, {quiet: 150 * time.Millisecond, maxWait: 500 * time.Millisecond}}
	t.Cleanup(func() { tradePasses = previous })
}

func TestUnresolvedSymbols_ReturnsOnlyTheOnesWithoutAVolume(t *testing.T) {
	got := unresolvedSymbols([]string{"SPY", "AAPL", "MDXH"}, map[string]int64{"SPY": 1})

	if len(got) != 2 || got[0] != "AAPL" || got[1] != "MDXH" {
		t.Fatalf("unresolved = %v, want [AAPL MDXH]", got)
	}
}

func TestFetchDayVolumes_AFastFetchStopsAfterTheFirstPass(t *testing.T) {
	previous := tradePasses
	tradePasses = []tradePass{{quiet: 100 * time.Millisecond, maxWait: 300 * time.Millisecond}, {quiet: 100 * time.Millisecond, maxWait: 2 * time.Second}}
	t.Cleanup(func() { tradePasses = previous })
	wsURL := startFakeDxLinkServerWithTrade(t, map[string]float64{"SPY": 100})
	connFactory := func(ctx context.Context) (*DxLinkConn, error) {
		c := NewDxLinkConn(func() string { return wsURL }, func() string { return "token" })
		if err := c.Connect(ctx); err != nil {
			return nil, err
		}
		return c, nil
	}
	pool := NewCandlePool(connFactory, defaultMaxConnections)

	start := time.Now()
	got := pool.FetchDayVolumes(out.WithFastFetch(context.Background()), []string{"SPY", "MDXH"})

	if elapsed := time.Since(start); elapsed > 1500*time.Millisecond {
		t.Fatalf("a fast fetch took %v, it must not run the patient second pass", elapsed)
	}
	if got["SPY"] != 100 {
		t.Fatalf("SPY = %d, want 100", got["SPY"])
	}
}
