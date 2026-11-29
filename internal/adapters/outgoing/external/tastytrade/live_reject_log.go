package tastytrade

import (
	"context"
	"errors"

	"github.com/rs/zerolog/log"
)

func (p *CandlePool) logRateRejectStepFailed(ch *pooledChannel, epoch uint64, stage string, syms []string, err error) {
	if errors.Is(err, context.Canceled) && (ch.isRetired() || !p.isLiveEpochActive(epoch)) {
		return
	}
	log.Warn().Int("channel", ch.channel.id).Str("stage", stage).
		Int("symbols", len(syms)).Strs("sample", sampleUpTo10(syms)).Err(err).
		Msg("dxlink rate rejection retry step failed")
}

func (p *CandlePool) logRateRejectQuotaFailed(ch *pooledChannel, epoch uint64, stage string, candles, trades []string, err error) {
	syms := append(append([]string(nil), candles...), trades...)
	p.logRateRejectStepFailed(ch, epoch, stage, syms, err)
}

func logRateRejectAborted(channelID, attempt int, reason string) {
	log.Info().Int("channel", channelID).Int("attempt", attempt).Str("reason", reason).
		Msg("dxlink rate rejection retry aborted")
}

func logRateRejectReplaceAborted(channelID int, reason string, removed int) {
	log.Info().Int("channel", channelID).Int("attempt", 0).Str("reason", reason).Int("removed", removed).
		Msg("dxlink rate rejection retry aborted")
}

func (p *CandlePool) logRateRejectInactive(ch *pooledChannel, epoch uint64, attempt int) bool {
	if ch.isRetired() || !p.isLiveEpochActive(epoch) {
		logRateRejectAborted(ch.channel.id, attempt, "channel_inactive")
		return true
	}
	return false
}

func logRateRejectNothingPending(channelID, attempt int) {
	log.Info().Int("channel", channelID).Int("attempt", attempt).
		Msg("dxlink rate rejection retry nothing pending")
}

func logRateRejectFinished(channelID, attempt int, candles, trades []string, result string, replace bool) {
	log.Info().Int("channel", channelID).Int("attempt", attempt).Bool("replace", replace).
		Int("candles", len(candles)).Strs("candle_sample", sampleUpTo10(candles)).
		Int("trades", len(trades)).Str("result", result).
		Msg("dxlink rate rejection retry finished")
}

func logRateRejectReplaceFinished(channelID, removedCandles, removedTrades int, removeStatus, addStatus string) {
	log.Info().Int("channel", channelID).Int("removed_candles", removedCandles).Int("removed_trades", removedTrades).
		Str("remove_status", removeStatus).Str("add_status", addStatus).
		Msg("dxlink rate rejection replace finished")
}
