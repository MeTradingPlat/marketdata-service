package timescale

import "time"

func resolveCandleAnchor(before, watermark *time.Time, now time.Time) time.Time {
	if before != nil {
		return *before
	}
	if watermark != nil {
		return *watermark
	}
	return now
}
