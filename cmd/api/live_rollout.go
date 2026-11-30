package main

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
	"github.com/MeTradingPlat/marketdata-service/internal/core/ports/in"
	"github.com/MeTradingPlat/marketdata-service/internal/infrastructure/configs"
	"github.com/rs/zerolog/log"
)

// runLiveRollout espera el periodo de gracia opcional y suscribe M1 en vivo
// para los simbolos elegibles de tracked, marcando liveRolloutDone al terminar.
func runLiveRollout(ctx context.Context, cfg *configs.Config, packer channelPacker, ingest in.IngestCandlesService, tracked []domain.Symbol, liveRolloutDone *atomic.Bool, grace time.Duration) bool {
	if grace > 0 {
		select {
		case <-time.After(grace):
		case <-ctx.Done():
			return false
		}
	}
	eligibleLive := liveEligible(tracked)
	log.Info().Int("eligible", len(eligibleLive)).Int("excluded", len(tracked)-len(eligibleLive)).Msg("live rollout symbols eligibility")
	packer.SetMaxChannelsPerConn(cfg.LiveMaxChannelsPerConn)
	startLiveUniverse(ctx, ingest, eligibleLive)
	// A partir de aca un simbolo que siga sin IsAttempted ya no esta
	// "esperando su turno": el reconciler lo trata como cualquier caido.
	liveRolloutDone.Store(true)
	return true
}
