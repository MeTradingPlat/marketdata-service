package tastytrade

func (h *batchHistoryCollector) setRequested(requested []string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.requested = append([]string(nil), requested...)
}

func (h *batchHistoryCollector) allSignaledLocked() bool {
	if len(h.requested) == 0 {
		return false
	}
	for _, sym := range h.requested {
		if !h.signaled[sym] {
			return false
		}
	}
	return true
}

func (h *batchHistoryCollector) incomplete(requested []string) map[string]bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	missing := make(map[string]bool)
	for _, sym := range requested {
		if !h.signaled[sym] {
			missing[sym] = true
		}
	}
	return missing
}
