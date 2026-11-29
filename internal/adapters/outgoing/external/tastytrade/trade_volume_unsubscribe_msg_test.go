package tastytrade

import (
	"encoding/json"
	"sync"

	"github.com/gorilla/websocket"
)

func handleTradeUnsubscribeMsg(conn *websocket.Conn, msg []byte, mu *sync.Mutex, removed *[]string, once *sync.Once, removedCh chan struct{}) {
	var env struct {
		Type    string                 `json:"type"`
		Channel int                    `json:"channel"`
		Add     []feedSubscriptionItem `json:"add"`
		Remove  []feedSubscriptionItem `json:"remove"`
	}
	if json.Unmarshal(msg, &env) != nil {
		return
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
		if len(env.Add) > 0 && env.Add[0].Type == "Trade" {
			_ = conn.WriteJSON(map[string]any{"type": "FEED_DATA", "channel": env.Channel, "data": []any{"Trade", []any{"LIVE", 10.0, "NONLIVE", 20.0}}})
		}
		if len(env.Remove) > 0 {
			mu.Lock()
			for _, item := range env.Remove {
				if item.Type == "Trade" {
					*removed = append(*removed, item.Symbol)
				}
			}
			mu.Unlock()
			once.Do(func() { close(removedCh) })
		}
	}
}
