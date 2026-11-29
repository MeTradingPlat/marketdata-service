package tastytrade

func (p *CandlePool) handleChannelRateReject(pc *pooledConnection, channelID int) {
	if pc == nil {
		return
	}
	ch := pc.channelByID(channelID)
	if ch == nil || ch.isRetired() || len(p.filterRateRejectLiveSymbols(ch, ch.liveSymbols())) == 0 {
		return
	}
	p.liveMu.Lock()
	stopping := p.liveStopping > 0
	epoch := p.liveEpoch
	p.liveMu.Unlock()
	if stopping {
		return
	}
	attempt, start, cooldown, logExhausted := p.rateReject.begin(ch)
	if logExhausted {
		logRateRejectExhausted(channelID)
	}
	if cooldown {
		go p.runRateRejectCooldown(ch, epoch)
		return
	}
	if !start {
		return
	}
	go p.runRateRejectRetry(ch, epoch, attempt)
}

func (p *CandlePool) runRateRejectRetry(ch *pooledChannel, epoch uint64, attempt int) {
	for {
		result, aborted := p.runRateRejectPass(ch, epoch, attempt)
		if aborted {
			p.rateReject.finish(ch)
			return
		}
		failed := result == "quota_error" || result == "error" || result == "busy"
		nextAttempt, retry, cooldown, logExhausted := p.rateReject.completePass(ch, failed)
		if logExhausted {
			logRateRejectExhausted(ch.channel.id)
		}
		if cooldown {
			var ok bool
			if nextAttempt, ok = p.waitRateRejectCooldown(ch, epoch); !ok {
				return
			}
			attempt = nextAttempt
			continue
		}
		if !retry {
			return
		}
		attempt = nextAttempt
	}
}
