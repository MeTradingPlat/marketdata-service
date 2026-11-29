package tastytrade

import "testing"

func TestParseCandleBatch_NineFieldsWithoutVWAP(t *testing.T) {
	fields := []string{"eventSymbol", "time", "open", "high", "low", "close", "volume", "impVolatility", "eventFlags"}
	data := []interface{}{
		"AAPL{=1d}", float64(1700000000000),
		10.0, 12.0, 9.0, 11.0, 100.0, 0.25, float64(4),
	}
	events := parseCandleBatchWithFields(data, fields)
	if len(events) != 1 || events[0].EventFlags != 4 || events[0].VWAP != nil {
		t.Fatalf("got %+v, want EventFlags=4 and VWAP=nil", events)
	}
}

func TestParseCandleBatch_FullTenFieldsAndMissingField(t *testing.T) {
	full := []string{"eventSymbol", "time", "open", "high", "low", "close", "volume", "vwap", "impVolatility", "eventFlags"}
	data := []interface{}{
		"MSFT{=1d}", float64(1700000000000),
		20.0, 22.0, 19.0, 21.0, 50.0, 20.5, 0.3, float64(eventFlagSnapshotEnd),
	}
	events := parseCandleBatchWithFields(data, full)
	if len(events) != 1 || events[0].VWAP == nil || *events[0].VWAP != 20.5 || events[0].EventFlags != eventFlagSnapshotEnd {
		t.Fatalf("got %+v, want VWAP=20.5 and SNAPSHOT_END", events)
	}

	partial := []string{"eventSymbol", "time", "close"}
	pEvents := parseCandleBatchWithFields([]interface{}{"NVDA{=1d}", float64(1700000000000), 50.0}, partial)
	if len(pEvents) != 1 || pEvents[0].Open != nil || pEvents[0].VWAP != nil || pEvents[0].Close == nil || *pEvents[0].Close != 50.0 {
		t.Fatalf("got %+v, want Open=nil VWAP=nil Close=50", pEvents)
	}
}

func TestDxLinkChannel_EffectiveCandleFieldsDefaultsToRequested(t *testing.T) {
	ch := newDxLinkChannel(1, nil)
	got := ch.effectiveCandleFields()
	if len(got) != len(candleEventFields) || got[7] != "vwap" {
		t.Fatalf("got %v, want requested candleEventFields with vwap", got)
	}
}
