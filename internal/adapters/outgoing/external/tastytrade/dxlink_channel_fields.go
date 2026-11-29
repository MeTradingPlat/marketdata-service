package tastytrade

import (
	"encoding/json"
	"slices"
	"sync"

	"github.com/rs/zerolog/log"
)

var acceptedCandleFieldsOnce sync.Once

func (c *dxLinkChannel) applyFeedConfig(raw json.RawMessage) {
	if len(raw) == 0 || string(raw) == "null" {
		return
	}
	var eventFields map[string][]string
	if err := json.Unmarshal(raw, &eventFields); err != nil {
		log.Warn().Err(err).Int("channel", c.id).Msg("dxlink FEED_CONFIG unexpected eventFields")
		return
	}
	fields, ok := eventFields["Candle"]
	if !ok || len(fields) == 0 {
		return
	}
	if fields[0] != "eventSymbol" {
		log.Warn().Int("channel", c.id).Strs("fields", fields).Msg("dxlink FEED_CONFIG Candle fields missing leading eventSymbol")
		return
	}
	copied := slices.Clone(fields)
	c.mu.Lock()
	c.candleFields = copied
	c.mu.Unlock()
	logAcceptedCandleFieldsOnce(copied)
}

func (c *dxLinkChannel) effectiveCandleFields() []string {
	c.mu.RLock()
	fields := c.candleFields
	c.mu.RUnlock()
	if len(fields) == 0 {
		return candleEventFields
	}
	return fields
}

func logAcceptedCandleFieldsOnce(fields []string) {
	acceptedCandleFieldsOnce.Do(func() {
		log.Info().Strs("fields", fields).Msg("dxlink accepted Candle eventFields")
		hasVWAP := slices.Contains(fields, "vwap")
		hasFlags := slices.Contains(fields, "eventFlags")
		if !hasVWAP || !hasFlags {
			log.Warn().Bool("has_vwap", hasVWAP).Bool("has_eventFlags", hasFlags).Strs("fields", fields).
				Msg("dxlink accepted Candle eventFields missing expected fields")
		}
	})
}
