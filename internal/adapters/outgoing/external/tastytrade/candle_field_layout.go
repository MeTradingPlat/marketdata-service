package tastytrade

import "time"

type candleFieldLayout struct {
	cols map[string]int
}

func newCandleFieldLayout(fields []string) candleFieldLayout {
	if len(fields) == 0 {
		fields = candleEventFields
	}
	cols := make(map[string]int, len(fields))
	for i, name := range fields {
		if _, exists := cols[name]; !exists {
			cols[name] = i
		}
	}
	return candleFieldLayout{cols: cols}
}

func (l candleFieldLayout) index(name string) int {
	if i, ok := l.cols[name]; ok {
		return i
	}
	return -1
}

func parseCandleBatchWithFields(data []interface{}, fields []string) []rawCandleEvent {
	return parseCandleBatchLayout(data, newCandleFieldLayout(fields))
}

func parseCandleRecordWithLayout(record []interface{}, layout candleFieldLayout) (rawCandleEvent, bool) {
	symbol, ok := record[0].(string)
	if !ok || symbol == "" {
		return rawCandleEvent{}, false
	}
	ms, _ := fieldFloat(record, layout.index("time"))
	flags, _ := fieldFloat(record, layout.index("eventFlags"))
	return rawCandleEvent{
		Symbol:     symbol,
		Timestamp:  time.UnixMilli(int64(ms)),
		Open:       fieldNullableFloat(record, layout.index("open")),
		High:       fieldNullableFloat(record, layout.index("high")),
		Low:        fieldNullableFloat(record, layout.index("low")),
		Close:      fieldNullableFloat(record, layout.index("close")),
		Volume:     fieldNullableFloat(record, layout.index("volume")),
		VWAP:       fieldNullableFloat(record, layout.index("vwap")),
		EventFlags: int(flags),
		ObservedAt: time.Now(),
	}, true
}
