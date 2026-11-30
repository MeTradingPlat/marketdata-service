package catchup

import (
	"context"
	"testing"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
)

type resetCountGateway struct {
	fakeBatchGateway
	resets int
}

func (g *resetCountGateway) ResetLiveConnections() { g.resets++ }

func TestRunSweepPhase_KeepLiveSkipsReset(t *testing.T) {
	tracked := []domain.Symbol{{Symbol: "AAPL"}}
	for _, tc := range []struct {
		keepLive bool
		resets   int
	}{{true, 0}, {false, 1}} {
		gw := &resetCountGateway{}
		RunSweepPhase(context.Background(), gw, &fakeSweepCandleRepo{}, &fakeSweepIngest{}, tracked, domain.M1, 1, tc.keepLive)
		if gw.resets != tc.resets {
			t.Fatalf("keepLive=%v resets = %d, want %d", tc.keepLive, gw.resets, tc.resets)
		}
	}
}
