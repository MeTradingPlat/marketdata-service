package tastytrade

func splitSubMsgsByType(msgs []recordedSubMsg) (candleMsgs, tradeMsgs []recordedSubMsg) {
	for _, m := range msgs {
		if m.Add[0].Type == "Candle" {
			candleMsgs = append(candleMsgs, m)
		} else {
			tradeMsgs = append(tradeMsgs, m)
		}
	}
	return candleMsgs, tradeMsgs
}
