package tastytrade

import "strings"

func (c *DxLinkConn) OnSizeReject(fn func(channelID int)) {
	c.onSizeReject = fn
}

func (c *DxLinkConn) dispatchBadActionReject(channelID int, message string) {
	msg := strings.ToLower(message)
	if strings.Contains(msg, "subscription rate is too high") && c.onRateReject != nil {
		c.onRateReject(channelID)
	}
	if strings.Contains(msg, "size") && strings.Contains(msg, "is too big") && c.onSizeReject != nil {
		c.onSizeReject(channelID)
	}
}
