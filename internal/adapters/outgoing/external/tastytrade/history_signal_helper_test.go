package tastytrade

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
)

func startHistorySignalServer(t *testing.T, onAdd func(conn *websocket.Conn, ch int, adds []json.RawMessage)) string {
	t.Helper()
	upgrader := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil { return }
		defer conn.Close()
		for {
			_, msg, err := conn.ReadMessage()
			if err != nil { return }
			handleSignalServerMsg(conn, msg, onAdd)
		}
	}))
	t.Cleanup(srv.Close)
	return "ws" + strings.TrimPrefix(srv.URL, "http")
}

func handleSignalServerMsg(conn *websocket.Conn, msg []byte, onAdd func(*websocket.Conn, int, []json.RawMessage)) {
	var env struct { Type string `json:"type"`; Channel int `json:"channel"`; Add []json.RawMessage `json:"add"` }
	if json.Unmarshal(msg, &env) != nil { return }
	replies := map[string]map[string]any{
		"SETUP":           {"type": "SETUP", "channel": 0},
		"AUTH":            {"type": "AUTH_STATE", "channel": 0, "state": "AUTHORIZED"},
		"CHANNEL_REQUEST": {"type": "CHANNEL_OPENED", "channel": env.Channel, "service": "FEED"},
		"FEED_SETUP":      {"type": "FEED_CONFIG", "channel": env.Channel, "eventFields": map[string]any{"Candle": candleEventFields}},
	}
	if reply, ok := replies[env.Type]; ok {
		_ = conn.WriteJSON(reply)
		return
	}
	if env.Type == "FEED_SUBSCRIPTION" && len(env.Add) > 0 && onAdd != nil {
		onAdd(conn, env.Channel, env.Add)
	}
}

func sendCandleCompact(conn *websocket.Conn, ch int, sym string, tsMs int64, flags int, withOHLC bool) {
	rec := []any{sym, tsMs, nil, nil, nil, nil, nil, nil, nil, flags}
	if withOHLC {
		rec = []any{sym, tsMs, 10.0, 11.0, 9.0, 10.5, 100.0, 10.2, 0.2, flags}
	}
	_ = conn.WriteJSON(map[string]any{"type": "FEED_DATA", "channel": ch, "data": []any{"Candle", rec}})
}
