package main

import "context"

func (g *dayVolumeGate) runRefresh(ctx context.Context, fn func(context.Context)) (bool, bool) {
	g.mu.Lock()
	g.refreshWaiting++
	ok := g.waitUntilLocked(ctx, func() bool { return !g.busy && g.priorityPending == 0 })
	g.refreshWaiting--
	if !ok {
		g.mu.Unlock()
		return false, false
	}
	fetchCtx, cancel := context.WithCancel(ctx)
	g.busy = true
	g.cancelRefresh = cancel
	g.mu.Unlock()
	defer func() {
		cancel()
		g.mu.Lock()
		g.releaseLocked(false)
		g.mu.Unlock()
	}()
	fn(fetchCtx)
	return true, fetchCtx.Err() != nil && ctx.Err() == nil
}

func (g *dayVolumeGate) runPriority(ctx context.Context, fn func(context.Context)) bool {
	g.mu.Lock()
	g.priorityPending++
	if g.cancelRefresh != nil {
		g.cancelRefresh()
	}
	if !g.waitUntilLocked(ctx, func() bool { return !g.busy }) {
		g.priorityPending--
		if g.notifyCh != nil {
			close(g.notifyCh)
			g.notifyCh = nil
		}
		g.mu.Unlock()
		return false
	}
	g.busy = true
	g.mu.Unlock()
	defer func() {
		g.mu.Lock()
		g.releaseLocked(true)
		g.mu.Unlock()
	}()
	fn(ctx)
	return true
}
