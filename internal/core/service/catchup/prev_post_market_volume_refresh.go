package catchup

import (
	"context"
	"fmt"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
	"github.com/MeTradingPlat/marketdata-service/internal/core/ports/out"
	fundamentalscache "github.com/MeTradingPlat/marketdata-service/internal/core/service/fundamentals"
	"github.com/rs/zerolog/log"
)

// RefreshPrevPostMarketVolume calcula el postmarket de la sesion anterior
// (Close-PostEnd ET del ultimo dia habil) SOLO para los simbolos cuyo
// prev_post_market_volume_updated_at quedo fuera de la ventana de
// mantenimiento actual -- mismo guard y mismo motivo que RefreshPrevClose.
// Sin este dato, un escaner que corre en premarket nunca ve un
// postMarketVolume real para TIPO_VOLUMEN=AMBOS (ver domain.Fundamentals.
// PrevPostMarketVolume). Lectura y escritura son cada una UN SOLO round
// trip para todo el lote stale.
func RefreshPrevPostMarketVolume(ctx context.Context, candles out.CandleRepository, sessionVolumes out.SessionVolumeRepository, fundamentals out.FundamentalsRepository, fundamentalsCache *fundamentalscache.FundamentalsCache, windowStart time.Time) error {
	stale, err := fundamentals.GetSymbolsWithStalePrevPostMarketVolume(ctx, windowStart)
	if err != nil {
		return fmt.Errorf("listing symbols with stale prev post market volume: %w", err)
	}
	if len(stale) == 0 {
		log.Info().Msg("prev post market volume refresh: all symbols already done for this maintenance window, skipping")
		return nil
	}

	start := time.Now()
	session := postMarketSessionDay(start)
	volumes, err := loadConsolidatedPostMarketVolumes(ctx, sessionVolumes, stale, session)
	if err != nil {
		return err
	}
	consolidated := len(volumes)
	missing := symbolsWithout(stale, volumes)
	candleVolumes := map[string]int64{}
	if len(missing) > 0 {
		candleVolumes, err = candles.GetPreviousPostMarketVolumeBatch(ctx, missing, start)
		if err != nil {
			return fmt.Errorf("loading previous post market volume batch: %w", err)
		}
	}
	for symbol, volume := range candleVolumes {
		volumes[symbol] = volume
	}

	attemptedOnly := symbolsWithout(stale, volumes)
	if err := fundamentals.UpsertPrevPostMarketVolumeBatch(ctx, volumes, attemptedOnly); err != nil {
		return fmt.Errorf("upserting prev post market volume batch: %w", err)
	}
	fundamentalsCache.MergePrevPostMarketVolume(volumes, attemptedOnly)

	log.Info().Int("found", len(volumes)).Int("attempted_only", len(attemptedOnly)).Int("consolidated", consolidated).
		Int("fallback_candles", len(candleVolumes)).Dur("elapsed", time.Since(start)).Msg("prev post market volume refresh finished")
	return nil
}

func postMarketSessionDay(now time.Time) time.Time {
	et := now.In(domain.NewYorkLocation())
	y, m, d := et.Date()
	day := time.Date(y, m, d, 0, 0, 0, 0, et.Location())
	weekday := et.Weekday() != time.Saturday && et.Weekday() != time.Sunday
	if weekday && !domain.IsNYSEHoliday(et) && !et.Before(domain.NYSESessionHoursFor(et).PostEnd) {
		return day
	}
	return domain.PreviousNYSESessionDay(day)
}

func loadConsolidatedPostMarketVolumes(ctx context.Context, repo out.SessionVolumeRepository, symbols []string, session time.Time) (map[string]int64, error) {
	volumes, err := repo.GetPostMarketVolumesForDay(ctx, symbols, session)
	if err != nil {
		return nil, fmt.Errorf("loading consolidated session volumes of %s: %w", session.Format(time.DateOnly), err)
	}
	if volumes == nil {
		return map[string]int64{}, nil
	}
	return volumes, nil
}

func symbolsWithout(symbols []string, volumes map[string]int64) []string {
	missing := make([]string, 0, len(symbols))
	for _, symbol := range symbols {
		if _, ok := volumes[symbol]; !ok {
			missing = append(missing, symbol)
		}
	}
	return missing
}
