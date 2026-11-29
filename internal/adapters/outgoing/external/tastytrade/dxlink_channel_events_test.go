package tastytrade

import (
	"encoding/json"
	"testing"
)

func TestDxLinkChannel_HandleDataTypesAndMalformed(t *testing.T) {
	ch := newDxLinkChannel(1, &DxLinkConn{})
	var candles, profiles, trades, eths int
	ch.setOnCandle(func(rawCandleEvent) { candles++ })
	ch.setOnProfile(func(rawProfileEvent) { profiles++ })
	ch.setOnTrade(func(rawTradeEvent) { trades++ })
	ch.setOnTradeETH(func(rawTradeETHEvent) { eths++ })

	ch.handleData([]interface{}{
		123,
		"Candle", "not-a-slice",
		"Candle", []interface{}{"SPY{=1m}", float64(1700000000000), 1.0, 2.0, 0.5, 1.5, 10.0, 1.2, 0.2, float64(8)},
		"Profile", []interface{}{"SPY", 100.0},
		"Trade", []interface{}{"SPY", 50.0},
		"TradeETH", []interface{}{"SPY", 25.0},
		"Candle",
	})
	if candles != 1 || profiles != 1 || trades != 1 || eths != 1 {
		t.Fatalf("counts=(%d,%d,%d,%d), want (1,1,1,1)", candles, profiles, trades, eths)
	}
}

func TestDxLinkConn_FeedConfigWithoutVWAPThenFeedData9Fields(t *testing.T) {
	conn := &DxLinkConn{channels: make(map[int]*dxLinkChannel)}
	ch := newDxLinkChannel(3, conn)
	conn.channels[3] = ch

	var got rawCandleEvent
	ch.setOnCandle(func(ev rawCandleEvent) { got = ev })

	fields, _ := json.Marshal(map[string][]string{"Candle": {"eventSymbol", "time", "open", "high", "low", "close", "volume", "impVolatility", "eventFlags"}})
	conn.handleFeedConfigMessage(inboundEnvelope{Type: "FEED_CONFIG", Channel: 3, EventFields: fields})

	var env inboundEnvelope
	rawMsg, _ := json.Marshal(map[string]any{
		"type":    "FEED_DATA",
		"channel": 3,
		"data":    []any{"Candle", []any{"AAPL{=1m}", float64(1700000000000), 10.0, 11.0, 9.0, 10.5, 500.0, 0.3, float64(8)}},
	})
	if err := json.Unmarshal(rawMsg, &env); err != nil {
		t.Fatalf("unmarshal FEED_DATA: %v", err)
	}
	conn.handleFeedDataMessage(env)

	if got.Symbol != "AAPL{=1m}" || got.EventFlags != 8 || !got.snapshotDone() {
		t.Fatalf("got=%+v, want Symbol=AAPL{=1m} EventFlags=8", got)
	}
}
