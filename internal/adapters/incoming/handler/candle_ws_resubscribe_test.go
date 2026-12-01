package handler

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
	"github.com/MeTradingPlat/marketdata-service/internal/core/service/livecandles"
	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v4"
)

// Regresion del bug reportado en vivo: en el grafico, M1 -> M5 -> M1 dejaba
// el grafico vacio o a medias. El cliente manda un "subscribe" por cada
// consumidor que se engancha al mismo symbol:timeframe (el grafico volviendo
// a una temporalidad que ya tenia abierta, o el ticker de precio del
// dialogo, siempre en M1), y el servidor tiene que contestar CADA uno con un
// snapshot de historial sin duplicar el forward en vivo del par.

type candleWSEnvelope struct {
	Type      string `json:"type"`
	Symbol    string `json:"symbol"`
	Timeframe string `json:"timeframe"`
	Message   string `json:"message"`
	Bar       *struct {
		Time   int64   `json:"time"`
		Close  float64 `json:"close"`
		Closed bool    `json:"closed"`
	} `json:"bar"`
}

func startCandleWSServerWithRaw(t *testing.T) (string, *fakeGetCandlesService, *livecandles.Broadcaster[domain.Candle]) {
	t.Helper()
	fake := &fakeGetCandlesService{}
	raw := livecandles.NewBroadcaster[domain.Candle]()
	h := NewCandleWSHandler(fake, nilCurrentCandleService{}, raw)
	e := echo.New()
	e.GET("/ws/candles", h.Handle)
	srv := httptest.NewServer(e)
	t.Cleanup(srv.Close)
	return "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws/candles", fake, raw
}

func dialAndWatchCandles(t *testing.T, wsURL string) (*websocket.Conn, <-chan candleWSEnvelope) {
	t.Helper()
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	t.Cleanup(func() { conn.Close() })

	// Un solo lector por conexion: gorilla deja la conexion inservible
	// despues de un deadline vencido, asi que las ventanas de "no llego
	// nada mas" se miden sobre este canal, no con ReadMessage a mano.
	messages := make(chan candleWSEnvelope, 256)
	go func() {
		for {
			_, payload, err := conn.ReadMessage()
			if err != nil {
				return
			}
			var env candleWSEnvelope
			if json.Unmarshal(payload, &env) == nil {
				messages <- env
			}
		}
	}()
	return conn, messages
}

func awaitType(t *testing.T, messages <-chan candleWSEnvelope, want, timeframe string) candleWSEnvelope {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		select {
		case env := <-messages:
			if env.Type != want {
				continue
			}
			if timeframe != "" && env.Timeframe != timeframe {
				t.Fatalf("timeframe = %q, want %q", env.Timeframe, timeframe)
			}
			return env
		case <-deadline:
			t.Fatalf("no llego ningun mensaje %q en 2s", want)
		}
	}
}

// countFormingBarsInWindow cuenta solo velas en formacion: cuando el periodo
// de la vela de prueba ya quedo en el pasado, el timer de cierre del worker
// dispara de inmediato y manda tambien la vela cerrada.
func countFormingBarsInWindow(messages <-chan candleWSEnvelope, window time.Duration) int {
	bars := 0
	deadline := time.After(window)
	for {
		select {
		case env := <-messages:
			if env.Type == "bar" && env.Bar != nil && !env.Bar.Closed {
				bars++
			}
		case <-deadline:
			return bars
		}
	}
}

func publishMinuteCandle(raw *livecandles.Broadcaster[domain.Candle], symbol string, at int64) {
	raw.Publish(symbol, domain.Candle{
		Symbol:    symbol,
		Timestamp: time.Unix(at, 0).UTC(),
		Open:      10, High: 11, Low: 9, Close: 10.5, Volume: 100,
	})
}

func TestHandleSubscribe_ReSuscribirElMismoParReenviaElHistorial(t *testing.T) {
	wsURL, fake, _ := startCandleWSServerWithRaw(t)
	conn, messages := dialAndWatchCandles(t, wsURL)

	req := candleSubscribeRequest{Action: "subscribe", Symbol: "AAPL", Timeframe: "M1"}
	if err := conn.WriteJSON(req); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	awaitType(t, messages, "history", "M1")

	if err := conn.WriteJSON(req); err != nil {
		t.Fatalf("re-subscribe write failed: %v", err)
	}
	awaitType(t, messages, "history", "M1")

	fake.mu.Lock()
	singleCalls := fake.singleCalls
	fake.mu.Unlock()
	if singleCalls != 2 {
		t.Fatalf("singleCalls = %d, want 2 (un snapshot por cada subscribe)", singleCalls)
	}
}

func TestHandleSubscribe_ReSuscribirNoDuplicaElForwardEnVivo(t *testing.T) {
	wsURL, _, raw := startCandleWSServerWithRaw(t)
	conn, messages := dialAndWatchCandles(t, wsURL)

	req := candleSubscribeRequest{Action: "subscribe", Symbol: "AAPL", Timeframe: "M1"}
	if err := conn.WriteJSON(req); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	awaitType(t, messages, "history", "M1")
	if err := conn.WriteJSON(req); err != nil {
		t.Fatalf("re-subscribe write failed: %v", err)
	}
	awaitType(t, messages, "history", "M1")

	publishMinuteCandle(raw, "AAPL", 1_700_000_060)
	if got := countFormingBarsInWindow(messages, 300*time.Millisecond); got != 1 {
		t.Fatalf("velas en formacion = %d, want 1 (el segundo subscribe no debe registrar otro forward)", got)
	}
}

func TestHandleSubscribe_DosSuscribesSimultaneosRegistranUnSoloForward(t *testing.T) {
	wsURL, _, raw := startCandleWSServerWithRaw(t)
	conn, messages := dialAndWatchCandles(t, wsURL)

	req := candleSubscribeRequest{Action: "subscribe", Symbol: "MSFT", Timeframe: "M1"}
	if err := conn.WriteJSON(req); err != nil {
		t.Fatalf("first write failed: %v", err)
	}
	if err := conn.WriteJSON(req); err != nil {
		t.Fatalf("second write failed: %v", err)
	}
	awaitType(t, messages, "history", "M1")
	time.Sleep(150 * time.Millisecond)

	publishMinuteCandle(raw, "MSFT", 1_700_000_120)
	if got := countFormingBarsInWindow(messages, 300*time.Millisecond); got != 1 {
		t.Fatalf("velas en formacion = %d, want 1 (dos consumidores, un solo forward)", got)
	}
}

func TestHandleSubscribe_UnsubscribeYReSuscribirVuelveAEntregarEnVivo(t *testing.T) {
	wsURL, _, raw := startCandleWSServerWithRaw(t)
	conn, messages := dialAndWatchCandles(t, wsURL)

	if err := conn.WriteJSON(candleSubscribeRequest{Action: "subscribe", Symbol: "TSLA", Timeframe: "M1"}); err != nil {
		t.Fatalf("subscribe failed: %v", err)
	}
	awaitType(t, messages, "history", "M1")

	if err := conn.WriteJSON(candleSubscribeRequest{Action: "unsubscribe", Symbol: "TSLA", Timeframe: "M1"}); err != nil {
		t.Fatalf("unsubscribe failed: %v", err)
	}
	time.Sleep(100 * time.Millisecond)
	publishMinuteCandle(raw, "TSLA", 1_700_000_180)
	if got := countFormingBarsInWindow(messages, 200*time.Millisecond); got != 0 {
		t.Fatalf("velas tras unsubscribe = %d, want 0", got)
	}

	if err := conn.WriteJSON(candleSubscribeRequest{Action: "subscribe", Symbol: "TSLA", Timeframe: "M1"}); err != nil {
		t.Fatalf("re-subscribe failed: %v", err)
	}
	awaitType(t, messages, "history", "M1")
	publishMinuteCandle(raw, "TSLA", 1_700_000_240)
	if got := countFormingBarsInWindow(messages, 300*time.Millisecond); got != 1 {
		t.Fatalf("velas tras re-suscribir = %d, want 1", got)
	}
}
