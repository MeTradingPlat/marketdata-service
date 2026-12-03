package metadata

import (
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
	"github.com/MeTradingPlat/marketdata-service/internal/core/service/intraday"
)

func withRealSessionVolumes(tracker *intraday.DayVolumeTracker, symbol string, snapshot domain.IntradaySnapshot, now time.Time) domain.IntradaySnapshot {
	phase := intraday.PhaseAt(now)
	if phase == intraday.PhaseClosed {
		return withClosedSessionVolumes(tracker, symbol, snapshot, now)
	}
	current, known := tracker.Get(symbol)
	if !known {
		return snapshot
	}
	switch phase {
	case intraday.PhasePreMarket:
		snapshot.PreMarketVolume = current
		return snapshot
	case intraday.PhasePostMarket:
		return withPostMarketVolumes(tracker, symbol, snapshot, current)
	}
	// Extended (TradeETH.dayVolumeAsDouble en vivo) reemplaza la foto puntual
	// de preMarketEnd cuando ya esta disponible -- no se mueve durante sesion
	// regular, asi que sirve igual sin depender de haberla capturado en la
	// ventana exacta 9:26-9:28. preMarketEnd sigue de respaldo para un
	// simbolo que arranco a operar recien y todavia no tiene Extended.
	if extended, ok := tracker.Extended(symbol); ok {
		snapshot.PreMarketVolume = extended
	} else if preMarket, ok := tracker.Boundary(symbol, intraday.PreMarketEnd); ok {
		snapshot.PreMarketVolume = preMarket
	}
	return snapshot
}

func withPostMarketVolumes(tracker *intraday.DayVolumeTracker, symbol string, snapshot domain.IntradaySnapshot, current int64) domain.IntradaySnapshot {
	baseline, hasBaseline := tracker.ExtendedBaseline(symbol)
	if hasBaseline {
		snapshot.PreMarketVolume = baseline
	} else if preMarket, ok := tracker.Boundary(symbol, intraday.PreMarketEnd); ok {
		snapshot.PreMarketVolume = preMarket
	}
	if extended, ok := tracker.Extended(symbol); ok && hasBaseline {
		snapshot.PostMarketVolume = max(extended-baseline, 0)
		return snapshot
	}
	if regularEnd, ok := tracker.Boundary(symbol, intraday.RegularEnd); ok {
		snapshot.PostMarketVolume = max(current-regularEnd, 0)
	}
	return snapshot
}

func withClosedSessionVolumes(tracker *intraday.DayVolumeTracker, symbol string, snapshot domain.IntradaySnapshot, now time.Time) domain.IntradaySnapshot {
	pre, hasPre, post, hasPost, sessionDay := tracker.Session(symbol)
	et := now.In(domain.NewYorkLocation())
	y, m, d := et.Date()
	if et.Before(domain.NYSESessionHoursFor(et).PostEnd) || !sessionDay.Equal(time.Date(y, m, d, 0, 0, 0, 0, et.Location())) {
		return snapshot
	}
	if hasPre {
		snapshot.PreMarketVolume = pre
	} else if preMarket, ok := tracker.Boundary(symbol, intraday.PreMarketEnd); ok {
		snapshot.PreMarketVolume = preMarket
	}
	if hasPost {
		snapshot.PostMarketVolume = post
	} else if current, ok := tracker.Get(symbol); ok {
		if regularEnd, ok := tracker.Boundary(symbol, intraday.RegularEnd); ok {
			snapshot.PostMarketVolume = max(current-regularEnd, 0)
		}
	}
	return snapshot
}
