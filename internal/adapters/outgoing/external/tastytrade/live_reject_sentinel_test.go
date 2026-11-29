package tastytrade

import (
	"testing"
	"time"
)

func drainSubMsgsSentinel(t *testing.T, ch *pooledChannel, subCh <-chan recordedSubMsg) []recordedSubMsg {
	t.Helper()
	err := ch.channel.client.send(feedSubscriptionMessage{
		Type:    "FEED_SUBSCRIPTION",
		Channel: ch.channel.id,
		Add:     []feedSubscriptionItem{{Symbol: "__END__", Type: "Quote"}},
	})
	if err != nil {
		t.Fatalf("send sentinel: %v", err)
	}
	var out []recordedSubMsg
	timer := time.NewTimer(3 * time.Second)
	defer timer.Stop()
	for {
		select {
		case msg := <-subCh:
			if len(msg.Add) == 1 && msg.Add[0].Symbol == "__END__" {
				return out
			}
			out = append(out, msg)
		case <-timer.C:
			t.Fatal("timed out waiting for sentinel message")
		}
	}
}
