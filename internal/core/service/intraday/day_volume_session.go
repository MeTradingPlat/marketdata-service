package intraday

import "time"

func (t *DayVolumeTracker) SetSession(day time.Time, pre, post map[string]int64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.resetForDayLocked(day)
	mergeVolumes(t.sessionPre, pre)
	mergeVolumes(t.sessionPost, post)
}

func mergeVolumes(target, source map[string]int64) {
	for symbol, volume := range source {
		target[symbol] = volume
	}
}

func (t *DayVolumeTracker) Session(symbol string) (pre int64, hasPre bool, post int64, hasPost bool, day time.Time) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	pre, hasPre = t.sessionPre[symbol]
	post, hasPost = t.sessionPost[symbol]
	return pre, hasPre, post, hasPost, t.day
}
