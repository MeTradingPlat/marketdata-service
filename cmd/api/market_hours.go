package main

import (
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
	"github.com/MeTradingPlat/marketdata-service/internal/core/service/intraday"
)

// isMarketClosedAt informa si now cae fuera de la sesion extendida NYSE,
// en fin de semana o en un festivo del calendario oficial.
func isMarketClosedAt(now time.Time) bool {
	et := now.In(easternTime())
	return domain.IsNYSEHoliday(et) || intraday.PhaseAt(et) == intraday.PhaseClosed
}
