package tastytrade

import (
	"encoding/json"
	"testing"
)

func TestDxLinkConn_FeedConfigPreservesAndReadiesChannel(t *testing.T) {
	conn := &DxLinkConn{channels: make(map[int]*dxLinkChannel)}
	ch := newDxLinkChannel(3, conn)
	conn.channels[3] = ch

	accepted := []string{"eventSymbol", "time", "open", "high", "low", "close", "volume", "eventFlags"}
	rawAccepted, _ := json.Marshal(map[string][]string{"Candle": accepted})
	conn.handleFeedConfigMessage(inboundEnvelope{Type: "FEED_CONFIG", Channel: 3, EventFields: rawAccepted})

	conn.handleFeedConfigMessage(inboundEnvelope{Type: "FEED_CONFIG", Channel: 3})
	rawProfile, _ := json.Marshal(map[string][]string{"Profile": {"eventSymbol", "shares"}})
	conn.handleFeedConfigMessage(inboundEnvelope{Type: "FEED_CONFIG", Channel: 3, EventFields: rawProfile})

	got := ch.effectiveCandleFields()
	if len(got) != len(accepted) || got[7] != "eventFlags" {
		t.Fatalf("previous accepted fields overwritten: got %v, want %v", got, accepted)
	}
}

func TestDxLinkConn_FeedConfigUnexpectedShapeStillReadiesChannel(t *testing.T) {
	conn := &DxLinkConn{channels: make(map[int]*dxLinkChannel)}
	ch := newDxLinkChannel(5, conn)
	conn.channels[5] = ch

	var env inboundEnvelope
	msg := `{"type":"FEED_CONFIG","channel":5,"eventFields":["unexpected","array"]}`
	if err := json.Unmarshal([]byte(msg), &env); err != nil {
		t.Fatalf("inboundEnvelope failed on unexpected eventFields: %v", err)
	}
	conn.handleFeedConfigMessage(env)

	select {
	case <-ch.ready:
	default:
		t.Fatal("expected channel to be ready even with unexpected eventFields shape")
	}

	badOrder, _ := json.Marshal(map[string][]string{"Candle": {"time", "eventSymbol", "close"}})
	conn.handleFeedConfigMessage(inboundEnvelope{Type: "FEED_CONFIG", Channel: 5, EventFields: badOrder})
	if got := ch.effectiveCandleFields(); got[0] != "eventSymbol" {
		t.Fatalf("expected non-eventSymbol-first list to be ignored, got %v", got)
	}
}
