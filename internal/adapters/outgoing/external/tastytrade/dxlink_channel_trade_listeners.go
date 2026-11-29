package tastytrade

func (c *dxLinkChannel) addTradeListener(fn func(rawTradeEvent)) func() {
	c.mu.Lock()
	if c.tradeListeners == nil {
		c.tradeListeners = make(map[uint64]func(rawTradeEvent))
	}
	c.tradeListenerSeq++
	id := c.tradeListenerSeq
	c.tradeListeners[id] = fn
	c.mu.Unlock()
	return func() {
		c.mu.Lock()
		delete(c.tradeListeners, id)
		c.mu.Unlock()
	}
}

func (c *dxLinkChannel) snapshotTradeListeners() (func(rawTradeEvent), []func(rawTradeEvent)) {
	c.mu.RLock()
	fn := c.onTrade
	var listeners []func(rawTradeEvent)
	if len(c.tradeListeners) > 0 {
		listeners = make([]func(rawTradeEvent), 0, len(c.tradeListeners))
		for _, l := range c.tradeListeners {
			listeners = append(listeners, l)
		}
	}
	c.mu.RUnlock()
	return fn, listeners
}
