package tastytrade

func (c *dxLinkChannel) handleData(data []interface{}) {
	for i := 0; i+1 < len(data); i += 2 {
		typeName, ok := data[i].(string)
		if !ok {
			i--
			continue
		}
		if batch, ok := data[i+1].([]interface{}); ok {
			c.dispatchDataBatch(typeName, batch)
		}
	}
}

func (c *dxLinkChannel) dispatchDataBatch(typeName string, batch []interface{}) {
	switch typeName {
	case "Candle":
		dispatchEvents(batch, func(b []interface{}) []rawCandleEvent {
			return parseCandleBatchWithFields(b, c.effectiveCandleFields())
		}, c.dispatchCandle)
	case "Profile":
		dispatchEvents(batch, parseProfileBatch, c.dispatchProfile)
	case "Trade":
		dispatchEvents(batch, parseTradeBatch, c.dispatchTrade)
	case "TradeETH":
		dispatchEvents(batch, parseTradeETHBatch, c.dispatchTradeETH)
	}
}

func dispatchEvents[T any](batch []interface{}, parse func([]interface{}) []T, dispatch func(T)) {
	for _, ev := range parse(batch) {
		dispatch(ev)
	}
}

func (c *dxLinkChannel) setOnCandle(fn func(rawCandleEvent)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.onCandle = fn
}

func (c *dxLinkChannel) dispatchCandle(ev rawCandleEvent) {
	c.mu.RLock()
	fn := c.onCandle
	c.mu.RUnlock()
	if fn != nil {
		fn(ev)
	}
}

func (c *dxLinkChannel) setOnProfile(fn func(rawProfileEvent)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.onProfile = fn
}

func (c *dxLinkChannel) dispatchProfile(ev rawProfileEvent) {
	c.mu.RLock()
	fn := c.onProfile
	c.mu.RUnlock()
	if fn != nil {
		fn(ev)
	}
}

func (c *dxLinkChannel) setOnTrade(fn func(rawTradeEvent)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.onTrade = fn
}

func (c *dxLinkChannel) dispatchTrade(ev rawTradeEvent) {
	fn, listeners := c.snapshotTradeListeners()
	if fn != nil {
		fn(ev)
	}
	for _, l := range listeners {
		l(ev)
	}
}

func (c *dxLinkChannel) setOnTradeETH(fn func(rawTradeETHEvent)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.onTradeETH = fn
}

func (c *dxLinkChannel) dispatchTradeETH(ev rawTradeETHEvent) {
	c.mu.RLock()
	fn := c.onTradeETH
	c.mu.RUnlock()
	if fn != nil {
		fn(ev)
	}
}
