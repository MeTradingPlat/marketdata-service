package main

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
	"github.com/MeTradingPlat/marketdata-service/internal/core/ports/in"
	"github.com/MeTradingPlat/marketdata-service/internal/infrastructure/configs"
)

type fakeRolloutIngest struct {
	in.IngestCandlesService
	mu       sync.Mutex
	streamed map[string]bool
}

func (f *fakeRolloutIngest) PendingSaves() int { return 0 }

func (f *fakeRolloutIngest) StreamLive(_ context.Context, symbol string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.streamed == nil {
		f.streamed = make(map[string]bool)
	}
	f.streamed[symbol] = true
	return nil
}

type fakePacker struct {
	channels int
}

func (f *fakePacker) SetMaxChannelsPerConn(n int) { f.channels = n }

func TestRunLiveRollout_SubscribesTrackedAndMarksDone(t *testing.T) {
	packer := &fakePacker{}
	ingest := &fakeRolloutIngest{}
	done := &atomic.Bool{}
	tracked := []domain.Symbol{{Symbol: "AAPL"}, {Symbol: "MSFT"}}

	if ok := runLiveRollout(context.Background(), &configs.Config{LiveMaxChannelsPerConn: 7}, packer, ingest, tracked, done, 0); !ok {
		t.Fatal("expected runLiveRollout to return true")
	}
	if !done.Load() {
		t.Fatal("expected done to be true")
	}
	if packer.channels != 7 {
		t.Fatalf("expected packer channels 7, got %d", packer.channels)
	}
	for _, sym := range []string{"AAPL", "MSFT"} {
		if !ingest.streamed[sym] {
			t.Fatalf("expected %s to be streamed", sym)
		}
	}
}

func TestRunLiveRollout_GraceAbortsOnCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	packer := &fakePacker{}
	ingest := &fakeRolloutIngest{}
	done := &atomic.Bool{}

	if ok := runLiveRollout(ctx, &configs.Config{LiveMaxChannelsPerConn: 7}, packer, ingest, []domain.Symbol{{Symbol: "AAPL"}}, done, time.Minute); ok {
		t.Fatal("expected runLiveRollout to return false")
	}
	if done.Load() || packer.channels != 0 || len(ingest.streamed) != 0 {
		t.Fatal("expected no side effects when context is cancelled during grace")
	}
}
