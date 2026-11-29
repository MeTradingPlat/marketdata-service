package tastytrade

func (c *dxLinkChannel) unsubscribeLiveDayVolumeBatch(symbols []string) error {
	items := make([]feedSubscriptionItem, 0, 2*len(symbols))
	for _, sym := range symbols {
		items = append(items,
			feedSubscriptionItem{Symbol: sym, Type: "Trade"},
			feedSubscriptionItem{Symbol: sym, Type: "TradeETH"},
		)
	}
	return c.client.send(feedSubscriptionMessage{
		Type:    "FEED_SUBSCRIPTION",
		Channel: c.id,
		Remove:  items,
	})
}
