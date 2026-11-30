package tastytrade

import (
	"context"
	"errors"
	"sync/atomic"
	"time"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
	"github.com/MeTradingPlat/marketdata-service/internal/core/ports/out"
)

var ProbeFromTime = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

var _ out.MarketDataGateway = (*Gateway)(nil)
var _ out.OpenInterestGateway = (*Gateway)(nil)

type Gateway struct {
	oauth *OAuth
	pool  *CandlePool

	openInterestCache openInterestCache

	liveStartWindow atomic.Int64
}

func NewGateway(oauth *OAuth, pool *CandlePool) *Gateway {
	return &Gateway{oauth: oauth, pool: pool, openInterestCache: openInterestCache{entries: make(map[string]openInterestEntry)}}
}

func (g *Gateway) GetCandles(ctx context.Context, symbol string, timeframe domain.Timeframe, from time.Time) ([]domain.Candle, error) {
	return g.pool.FetchHistory(ctx, symbol, timeframe, from)
}

func (g *Gateway) GetCandlesBatch(ctx context.Context, timeframe domain.Timeframe, froms map[string]time.Time) (map[string][]domain.Candle, error) {
	return g.pool.FetchHistoryBatch(ctx, timeframe, froms)
}

// ProbeMaxDepth pide toda la profundidad real que TastyTrade entregue, sin
// el tope de 2000 velas que tenia el CandleCacheStore del servicio Java --
// confirmado que ese tope truncaba D1/M1 antes de la profundidad real.
// Usa FetchHistoryDeep: sin watermark que acote, la rafaga historica de un
// simbolo profundo puede superar la espera (ver historyDeepWait en
// candle_history.go); en ese caso devuelve las velas recibidas junto con
// ErrPartialHistory para que el llamador las guarde sin marca de avance.
func (g *Gateway) ProbeMaxDepth(ctx context.Context, symbol string, timeframe domain.Timeframe) ([]domain.Candle, error) {
	return g.pool.FetchHistoryDeep(ctx, symbol, timeframe, ProbeFromTime)
}

// ProbeMaxDepthWithWait es ProbeMaxDepth con un wait a eleccion -- solo para
// el diagnostico de profundidad (ver debug_probe_handler.go). NO forma
// parte de out.MarketDataGateway a proposito: agregarla ahi obligaria a
// implementarla en cada fake de test de ese puerto para una funcion que
// ningun flujo de produccion real necesita, solo este diagnostico puntual.
func (g *Gateway) ProbeMaxDepthWithWait(ctx context.Context, symbol string, timeframe domain.Timeframe, wait time.Duration) ([]domain.Candle, error) {
	candles, err := g.pool.FetchHistoryWithWait(ctx, symbol, timeframe, ProbeFromTime, wait)
	if errors.Is(err, domain.ErrPartialHistory) {
		return candles, nil
	}
	return candles, err
}

// SubscribeLiveCandles trata "from" en cero (sin watermark todavia, simbolo
// nuevo) con un replay acotado a liveStartWindow (por defecto 24 h) en vez de
// ProbeFromTime: la profundidad completa la trae el barrido, no el vivo. Es
// solo el punto de arranque de la suscripcion; no escribe watermark.
// onClosed recibe cada vela M1 al cerrar; onTick recibe la
// vela en formacion despues de CADA tick (la que dibuja el grafico en vivo).
func (g *Gateway) SubscribeLiveCandles(ctx context.Context, symbol string, from time.Time, onClosed func(domain.Candle), onTick func(domain.Candle)) error {
	from = liveStartFrom(from, time.Now(), time.Duration(g.liveStartWindow.Load()))
	return g.pool.SubscribeLive(ctx, symbol, from, onClosed, onTick)
}

func liveStartFrom(from, now time.Time, window time.Duration) time.Time {
	if !from.IsZero() {
		return from
	}
	if window <= 0 {
		return ProbeFromTime
	}
	return now.Add(-window)
}

func (g *Gateway) SetLiveStartWindow(window time.Duration) {
	g.liveStartWindow.Store(int64(window))
}

func (g *Gateway) CurrentCandle(symbol string) (domain.Candle, bool) {
	return g.pool.CurrentCandle(symbol)
}

func (g *Gateway) LiveSubscribed(symbol string) bool {
	return g.pool.LiveSubscribed(symbol)
}

func (g *Gateway) ResetLiveConnections() {
	g.pool.CloseAllConnections()
}
