package main

import (
	"context"
	"sync"
)

var dayVolumeGateInstance dayVolumeGate

type dayVolumeGate struct {
	mu              sync.Mutex
	busy            bool
	priorityPending int
	refreshWaiting  int
	cancelRefresh   context.CancelFunc
	notifyCh        chan struct{}
}

func (g *dayVolumeGate) releaseLocked(priority bool) {
	g.busy = false
	if priority {
		g.priorityPending--
	} else {
		g.cancelRefresh = nil
	}
	if g.notifyCh != nil {
		close(g.notifyCh)
		g.notifyCh = nil
	}
}

func (g *dayVolumeGate) waitUntilLocked(ctx context.Context, ready func() bool) bool {
	for !ready() {
		if ctx.Err() != nil {
			return false
		}
		if g.notifyCh == nil {
			g.notifyCh = make(chan struct{})
		}
		waitCh := g.notifyCh
		g.mu.Unlock()
		select {
		case <-ctx.Done():
			g.mu.Lock()
			return false
		case <-waitCh:
		}
		g.mu.Lock()
	}
	return true
}
