package tastytrade

import (
	"encoding/json"
	"sync"

	"github.com/gorilla/websocket"
)

func handleTradeRemoveServerMsg(conn *websocket.Conn, msg []byte, mu *sync.Mutex, removed map[int][]string, notify chan<- struct{}) {
	var env struct {
		Type    string                 `json:"type"`
		Channel int                    `json:"channel"`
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
		mu.Lock()
		for _, item := range env.Remove {
			if item.Type == "Trade" {
				removed[env.Channel] = append(removed[env.Channel], item.Symbol)
			}
		}
		mu.Unlock()
		if len(env.Remove) > 0 && notify != nil {
			select {
			case notify <- struct{}{}:
			default:
			}
		}
	}
}
