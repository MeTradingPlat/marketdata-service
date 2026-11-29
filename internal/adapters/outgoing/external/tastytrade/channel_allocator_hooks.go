package tastytrade

import "context"

func (a *channelAllocator) attachConnectionHooks(conn *DxLinkConn, pc *pooledConnection) {
	if a.onReconnect != nil {
		conn.OnReconnect(func(rctx context.Context, _ *DxLinkConn) { a.onReconnect(rctx, pc) })
	}
	if a.onRateReject != nil {
		conn.OnRateReject(func(channelID int) { a.onRateReject(pc, channelID) })
	}
	if a.onSizeReject != nil {
		conn.OnSizeReject(func(channelID int) { a.onSizeReject(pc, channelID) })
	}
}
