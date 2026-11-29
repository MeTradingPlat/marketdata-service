package tastytrade

import (
	"encoding/json"

	"github.com/gorilla/websocket"
)

func handleFakeDxLinkMsg(conn *websocket.Conn, msg []byte, subCh chan<- recordedSubMsg) {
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
		if len(env.Add) > 0 || len(env.Remove) > 0 {
			subCh <- recordedSubMsg{Add: env.Add, Remove: env.Remove}
		}
	}
}
