package tastytrade

import (
	"context"
	"sync"
	"time"
)

const (
	rateRejectRetryDelay   = 30 * time.Second
	rateRejectMaxAttempts  = 3
	rateRejectResetAfter   = 10 * time.Minute
	rateRejectRetryTimeout = 5 * time.Minute
)

type rateRejectState struct {
	pending       bool
	again         bool
	replace       bool
	passStarted   bool
	attempts      int
	lastRejectAt  time.Time
	exhaustedLogs int
}

type rateRejectTracker struct {
	mu          sync.Mutex
	states      map[*pooledChannel]*rateRejectState
	nowFn       func() time.Time
	waitFn      func(context.Context, time.Duration) error
	onChunkFn   func([]string)
	sendTimeout time.Duration
}
