package tastytrade

import (
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
)

func TestHistoryCollector_SettledWithAcceptedFields(t *testing.T) {
	fields := []string{"eventSymbol", "time", "open", "high", "low", "close", "volume", "impVolatility", "eventFlags"}
	h := newHistoryCollector("AAPL", domain.M1)
	evs := parseCandleBatchWithFields([]interface{}{
		"AAPL{=1m}", float64(1700000000000), 10.0, 11.0, 9.0, 10.5, 50.0, 0.2, float64(eventFlagSnapshotEnd | eventFlagTxPending),
	}, fields)
	h.onCandle(evs[0])
	if h.settled() {
		t.Fatal("expected not settled when TX_PENDING is set")
	}
	evs2 := parseCandleBatchWithFields([]interface{}{
		"AAPL{=1m}", float64(1700000000000), 10.0, 11.0, 9.0, 10.5, 50.0, 0.2, float64(eventFlagSnapshotEnd),
	}, fields)
	h.onCandle(evs2[0])
	if !h.settled() {
		t.Fatal("expected settled on SNAPSHOT_END without TX_PENDING")
	}
}

func TestRemoveEvent_NoCandleCreatedAndCollectorsRecordSignal(t *testing.T) {
	now := time.Now()
	rm := rawCandleEvent{Symbol: "AAPL{=1m}", Timestamp: now, EventFlags: eventFlagRemoveEvent | eventFlagSnapshotEnd}

	hc := newHistoryCollector("AAPL", domain.M1)
	hc.onCandle(rm)
	if len(hc.data) != 0 || !hc.settled() || hc.lastUpdate.IsZero() {
		t.Fatalf("historyCollector: len=%d settled=%v lastUpdate=%v", len(hc.data), hc.settled(), hc.lastUpdate)
	}

	bc := newBatchHistoryCollector(domain.M1)
	bc.onCandle("AAPL", rm)
	if len(bc.data) != 0 || !bc.signaled["AAPL"] || bc.lastUpdate.IsZero() {
		t.Fatalf("batchHistoryCollector: len=%d signaled=%v lastUpdate=%v", len(bc.data), bc.signaled["AAPL"], bc.lastUpdate)
	}

	p := newTestPool()
	price := 10.0
	rm.Close = &price
	p.handleLiveEventAt("AAPL", rm, now)
	p.currentMu.Lock()
	currLen := len(p.current)
	p.currentMu.Unlock()
	if currLen != 0 {
		t.Fatalf("live pool created candle on REMOVE_EVENT: len=%d", currLen)
	}
}
