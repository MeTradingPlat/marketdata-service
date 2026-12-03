package main

import (
	"context"

	"github.com/MeTradingPlat/marketdata-service/internal/core/ports/out"
	"github.com/MeTradingPlat/marketdata-service/internal/core/service/intraday"
	"github.com/rs/zerolog/log"
)

func captureSessionVolumes(ctx context.Context, repo out.SessionVolumeRepository, symbols out.SymbolRepository, tracker *intraday.DayVolumeTracker) {
	syms, day, err := trackedSymbolsAndDayET(ctx, symbols)
	if err != nil {
		log.Error().Err(err).Msg("session volumes: failed to list tracked symbols")
		return
	}
	pre, post := collectSessionVolumes(tracker, syms)
	tracker.SetSession(day, pre, post)
	if err := repo.SaveSessionVolumes(ctx, day, pre, post); err != nil {
		log.Error().Err(err).Msg("session volumes: failed to save to db")
	}
	log.Info().Int("requested", len(syms)).Int("pre", len(pre)).Int("post", len(post)).Msg("session volumes captured")
}

func collectSessionVolumes(tracker *intraday.DayVolumeTracker, syms []string) (map[string]int64, map[string]int64) {
	pre := make(map[string]int64, len(syms))
	post := make(map[string]int64, len(syms))
	for _, symbol := range syms {
		extended, haveExtended := tracker.Extended(symbol)
		extendedBaseline, haveExtendedBaseline := tracker.ExtendedBaseline(symbol)
		dayVolume, haveDayVolume := tracker.Get(symbol)
		preMarketEnd, havePreMarketEnd := tracker.Boundary(symbol, intraday.PreMarketEnd)
		regularEnd, haveRegularEnd := tracker.Boundary(symbol, intraday.RegularEnd)
		preVolume, hasPre, postVolume, hasPost := sessionVolumes(
			optionalVolume(extended, haveExtended),
			optionalVolume(extendedBaseline, haveExtendedBaseline),
			optionalVolume(dayVolume, haveDayVolume),
			optionalVolume(preMarketEnd, havePreMarketEnd),
			optionalVolume(regularEnd, haveRegularEnd),
		)
		if hasPre {
			pre[symbol] = preVolume
		}
		if hasPost {
			post[symbol] = postVolume
		}
	}
	return pre, post
}

func optionalVolume(volume int64, ok bool) *int64 {
	if !ok {
		return nil
	}
	return &volume
}

func sessionVolumes(extended, extendedBaseline, dayVolume, preMarketEnd, regularEnd *int64) (pre int64, hasPre bool, post int64, hasPost bool) {
	switch {
	case extendedBaseline != nil:
		pre, hasPre = *extendedBaseline, true
	case preMarketEnd != nil:
		pre, hasPre = *preMarketEnd, true
	}
	switch {
	case extended != nil && extendedBaseline != nil:
		post, hasPost = max(*extended-*extendedBaseline, 0), true
	case dayVolume != nil && regularEnd != nil:
		post, hasPost = max(*dayVolume-*regularEnd, 0), true
	}
	return pre, hasPre, post, hasPost
}
