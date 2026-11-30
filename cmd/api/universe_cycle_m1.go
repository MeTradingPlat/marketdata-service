package main

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
	"github.com/MeTradingPlat/marketdata-service/internal/core/ports/in"
	"github.com/MeTradingPlat/marketdata-service/internal/core/ports/out"
	"github.com/MeTradingPlat/marketdata-service/internal/core/service/catchup"
	"github.com/MeTradingPlat/marketdata-service/internal/infrastructure/configs"
	"github.com/rs/zerolog/log"
)

// sweepM1 barre M1 manteniendo el vivo si el mercado esta abierto; cuando esta
// cerrado cierra las conexiones en vivo para re-verificar velas provisionales
// y avanzar watermarks, y vuelve a levantar el vivo al terminar.
func sweepM1(ctx context.Context, cfg *configs.Config, gateway out.MarketDataGateway, candles out.CandleRepository, ingest in.IngestCandlesService, tracked []domain.Symbol, packer channelPacker, liveRolloutDone *atomic.Bool, now time.Time) int {
	if !isMarketClosedAt(now) {
		return catchup.RunSweepPhase(ctx, gateway, candles, ingest, tracked, domain.M1, cfg.SweepWorkers, true)
	}
	gateway.ResetLiveConnections()
	log.Info().Msg("market closed: M1 sweep with live connections closed for verification")
	saved := catchup.RunSweepPhase(ctx, gateway, candles, ingest, tracked, domain.M1, cfg.SweepWorkers, false)
	runLiveRollout(ctx, cfg, packer, ingest, tracked, liveRolloutDone, liveRolloutSessionGrace)
	return saved
}
