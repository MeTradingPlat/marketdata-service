package main

import (
	"context"
	"errors"
	"sync/atomic"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
	"github.com/MeTradingPlat/marketdata-service/internal/core/ports/in"
	"github.com/MeTradingPlat/marketdata-service/internal/core/ports/out"
	"github.com/MeTradingPlat/marketdata-service/internal/core/service/catchup"
	fundamentals2 "github.com/MeTradingPlat/marketdata-service/internal/core/service/fundamentals"
	"github.com/MeTradingPlat/marketdata-service/internal/core/service/intraday"
	"github.com/MeTradingPlat/marketdata-service/internal/core/service/metadata"
	"github.com/MeTradingPlat/marketdata-service/internal/infrastructure/configs"
	"github.com/rs/zerolog/log"
)

// StartUniverseCycle corre el ciclo completo del universo una vez al
// arrancar y despues en cada ventana de mantenimiento (mercado cerrado).
//
// Orden del ciclo: reconciliar universo -> rollout vivo M1 -> D1 -> beta ->
// H1 -> M1 -> prevClose/volumen. El vivo queda arriba durante los barridos
// (keepLive: RunSweepPhase no cierra conexiones); los barridos usan el
// allocator y el freno de ritmo existentes, y el M1 historico salta los
// simbolos ya en vivo. Cada simbolo retoma desde su propio watermark.
//
// Los fundamentales que son REST puro (trading status, market metrics,
// earnings history, y en background el externo de SEC/FINRA) van ANTES de
// las velas: no compiten por conexiones DxLink. Solo beta (D1) y
// prevClose/prevPostMarketVolume (M1) quedan despues de su fase, porque
// dependen de velas propias recien sembradas (ver runUniverseCycle).
func StartUniverseCycle(ctx context.Context, cfg *configs.Config, gateway out.MarketDataGateway, symbols out.SymbolRepository, candles out.CandleRepository, fundamentals out.FundamentalsRepository, volumeProfiles out.VolumeProfileRepository, ingest in.IngestCandlesService, edgar out.SharesOutstandingGateway, insiders out.InsiderOwnershipGateway, finra out.ShortInterestGateway, profile out.ProfileSharesGateway, backfilling *atomic.Bool, tracker *intraday.SnapshotTracker, fundamentalsCache *fundamentals2.FundamentalsCache, symbolsCache *metadata.SymbolsCache, liveRolloutDone *atomic.Bool, packer channelPacker) {
	go func() {
		runUniverseCycle(ctx, cfg, gateway, symbols, candles, fundamentals, volumeProfiles, ingest, edgar, insiders, finra, profile, backfilling, tracker, fundamentalsCache, symbolsCache, liveRolloutDone, true, packer)
		for {
			wait := time.Until(catchup.NextMaintenanceWindowAt(time.Now()))
			select {
			case <-ctx.Done():
				return
			case <-time.After(wait):
				runUniverseCycle(ctx, cfg, gateway, symbols, candles, fundamentals, volumeProfiles, ingest, edgar, insiders, finra, profile, backfilling, tracker, fundamentalsCache, symbolsCache, liveRolloutDone, false, packer)
			}
		}
	}()
}

func runUniverseCycle(ctx context.Context, cfg *configs.Config, gateway out.MarketDataGateway, symbols out.SymbolRepository, candles out.CandleRepository, fundamentals out.FundamentalsRepository, volumeProfiles out.VolumeProfileRepository, ingest in.IngestCandlesService, edgar out.SharesOutstandingGateway, insiders out.InsiderOwnershipGateway, finra out.ShortInterestGateway, profile out.ProfileSharesGateway, backfilling *atomic.Bool, tracker *intraday.SnapshotTracker, fundamentalsCache *fundamentals2.FundamentalsCache, symbolsCache *metadata.SymbolsCache, liveRolloutDone *atomic.Bool, firstRun bool, packer channelPacker) {
	// Pipeline del backfill: D1 primero, se cierran las conexiones, se calcula
	// beta (D1), luego H1 (se cierra, backfill nativo propio), y por ultimo
	// M1 que se queda suscrito. backfilling bloquea SOLO las rutas de
	// signal-processing-service mientras dura (ver router.go/BackfillGate).
	// Las rutas del frontend NO se bloquean.
	backfilling.Store(true)
	defer backfilling.Store(false)

	tracked := catchup.ReconcileAndTracked(ctx, gateway, symbols)
	if len(tracked) == 0 {
		log.Error().Msg("universe sweep returned no symbols, skipping live M1 rollout")
		return
	}
	// Justo despues de reconciliar (unico punto que escribe Upsert/Deactivate
	// en tracked_symbols) -- asi SymbolsCache siempre refleja el universo
	// recien reconciliado antes de que arranque el barrido.
	symbolsCache.ReloadAll(ctx)
	// fundamentalsCache tambien se carga ACA, antes de que arranque el
	// barrido -- sin este reload temprano, un arranque en frio (proceso
	// recien iniciado, cache vacio) serviria fundamentales vacios/en cero
	// durante TODO el ciclo (hasta 20+ min), en vez de los ultimos datos
	// buenos que ya estan en Postgres de la ventana anterior. El reload de
	// mas abajo (al terminar el ciclo) sigue refrescandolo con lo nuevo.
	fundamentalsCache.ReloadAll(ctx)
	// Mismo motivo para el SnapshotTracker: sin este seed temprano, Search() rankearia por el volumen de AYER hasta el sweep M1.
	seedSnapshotTracker(ctx, candles, tracker, tracked)

	windowStart := catchup.LastMaintenanceWindowStart(time.Now())

	// Fundamentales que NO dependen de velas propias (REST puro a
	// TastyTrade/SEC/FINRA) van ANTES del barrido de velas, no despues --
	// pedido explicito del usuario: un redeploy no deberia dejar
	// market-cap/beta-del-proveedor/earnings/dividendos desactualizados
	// durante los 20-30 min que tarda D1+M1, cuando nada de esto necesita
	// esperar a esas fases. Solo quedan DESPUES del barrido los que si
	// dependen de velas propias: RefreshBeta (D1) y RefreshPrevClose/
	// RefreshPrevPostMarketVolume (M1), ver mas abajo.
	if last := lastTradingStatusAtUnix.Load(); time.Since(time.Unix(last, 0)) > 10*time.Minute {
		refreshTradingStatusStep(ctx, gateway, symbols, fundamentals, fundamentalsCache)
	}
	refreshFundamentalsOnce(ctx, fundamentals, "market metrics", windowStart, func() error {
		catchup.RefreshMarketMetrics(ctx, gateway, symbols, fundamentals, fundamentalsCache)
		return nil
	})
	// RefreshEarningsHistory va DESPUES de RefreshMarketMetrics: este es el
	// que pisa next_earnings_date con el dato vigente de TastyTrade, asi que
	// el lote de "vencidos o nunca buscados" que queda despues es chico (solo
	// emisores cuyo earnings ya paso o que TastyTrade no cubre) -- el
	// COALESCE del upsert nunca pisa una fecha vigente con una prediccion.
	refreshFundamentalsOnce(ctx, fundamentals, "earnings history", windowStart, func() error {
		return catchup.RefreshEarningsHistory(ctx, gateway, fundamentals, fundamentalsCache)
	})
	// El cache ya quedo al dia con lo de arriba (MergeMarketMetrics/
	// MergeEarningsHistory corren DENTRO de cada Refresh*, ver
	// fundamentals_cache.go) -- no hace falta un ReloadAll aca.

	// En background: descarga+parseo del companyfacts.zip de SEC EDGAR
	// (~1.5GB, hasta 20 min la primera vez del dia) y de los ZIPs
	// trimestrales de insiders no deben demorar el arranque del barrido de
	// velas ni bloquear la siguiente vuelta del ciclo. Mismo motivo que
	// arriba: MergeExternalFundamentals ya deja el cache al dia, sin
	// esperar a este goroutine para releer todo de Postgres.
	go func() {
		refreshFundamentalsOnce(ctx, fundamentals, "external fundamentals", windowStart, func() error {
			return catchup.RefreshExternalFundamentals(ctx, edgar, insiders, finra, profile, symbols, fundamentals, fundamentalsCache)
		})
	}()

	// Open interest de opciones via TastyTrade (por simbolo, sin batch): se
	// corre en background para no demorar las fases de velas y mantiene
	// el cache al dia para responder GetSymbolDetails en 0ms.
	go func() {
		refreshFundamentalsOnce(ctx, fundamentals, "open interest", windowStart, func() error {
			oiGateway, ok := gateway.(out.OpenInterestGateway)
			if !ok {
				log.Error().Msg("market data gateway does not implement OpenInterestGateway, skipping open interest refresh")
				return errors.New("gateway does not implement OpenInterestGateway")
			}
			return catchup.RefreshOpenInterest(ctx, oiGateway, fundamentals, fundamentalsCache, windowStart)
		})
	}()

	if !firstRun {
		gateway.ResetLiveConnections()
	}

	// En falso durante TODO el rollout de esta ventana -- ver
	// shouldSkipReconcileRetry: mientras este en falso, el reconciler deja
	// en paz a los simbolos nunca intentados en vez de pelear con este mismo
	// rollout por su turno.
	liveRolloutDone.Store(false)

	// El replay inicial del vivo sin watermark se acota; la profundidad la trae el barrido.
	if w, ok := gateway.(interface{ SetLiveStartWindow(time.Duration) }); ok {
		w.SetLiveStartWindow(time.Duration(cfg.LiveStartWindowHours) * time.Hour)
	}

	// Simbolos sin D1 nuevo hace demasiado (fusion de SPAC, deslistado, nota
	// vencida -- TastyTrade los sigue listando "activos" pero dxFeed no manda
	// mas dato) no pagan H1/M1/suscripcion en vivo (ver FilterStaleSymbols).
	// Con el vivo primero se filtra con el D1 de la ventana anterior.
	activeTracked := catchup.FilterStaleSymbols(ctx, candles, tracked, time.Now())

	// Reanuda la compresion al final del ciclo, tambien ante un return anticipado.
	defer pauseCompressionScoped(ctx, candles)()

	// Vivo primero y arriba durante los barridos (keepLive): D1 -> beta -> H1 -> M1.
	runSweepOrder(sweepOrderSteps{
		liveRollout: func() bool {
			select {
			case <-time.After(liveRolloutSessionGrace):
			case <-ctx.Done():
				return false
			}
			eligibleLive := liveEligible(activeTracked)
			log.Info().Int("eligible", len(eligibleLive)).Int("excluded", len(activeTracked)-len(eligibleLive)).Msg("live rollout symbols eligibility")
			packer.SetMaxChannelsPerConn(cfg.LiveMaxChannelsPerConn)
			startLiveUniverse(ctx, ingest, eligibleLive)
			// A partir de aca un simbolo que siga sin IsAttempted ya no esta
			// "esperando su turno": el reconciler lo trata como cualquier caido.
			liveRolloutDone.Store(true)
			return true
		},
		d1: func() {
			catchup.RunSweepPhase(ctx, gateway, candles, ingest, tracked, domain.D1, cfg.SweepWorkers, true)
		},
		// RefreshBeta usa el guard por-simbolo beta_updated_at (ver beta_refresh.go).
		beta: func() {
			refreshWithRetry("beta", func() error {
				return catchup.RefreshBeta(ctx, candles, fundamentals, fundamentalsCache, windowStart)
			})
		},
		h1: func() {
			catchup.RunSweepPhase(ctx, gateway, candles, ingest, activeTracked, domain.H1, cfg.SweepWorkers, true)
		},
		m1: func() int {
			return catchup.RunSweepPhase(ctx, gateway, candles, ingest, activeTracked, domain.M1, cfg.SweepWorkers, true)
		},
		prices: func(m1Saved int) {
			seedSnapshotTracker(ctx, candles, tracker, activeTracked)
			refreshWithRetry("prev close", func() error {
				return catchup.RefreshPrevClose(ctx, candles, fundamentals, fundamentalsCache, windowStart)
			})
			refreshWithRetry("prev post market volume", func() error {
				return catchup.RefreshPrevPostMarketVolume(ctx, candles, fundamentals, fundamentalsCache, windowStart)
			})
			if !shouldRefreshVolumeProfile(cfg.SkipVolumeProfile, m1Saved) {
				log.Info().Bool("skip_config", cfg.SkipVolumeProfile).Int("m1_saved", m1Saved).Msg("volume profile refresh skipped")
				return
			}
			refreshWithRetry("volume profile", func() error {
				return catchup.RefreshVolumeProfile(ctx, volumeProfiles, windowStart, time.Now())
			})
		},
	})
}
