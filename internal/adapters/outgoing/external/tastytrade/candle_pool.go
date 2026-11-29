package tastytrade

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/rs/zerolog/log"

	"github.com/MeTradingPlat/marketdata-service/internal/core/domain"
)

// CandlePool reparte simbolos entre canales/conexiones DxLink pooled (via
// channelAllocator) y enruta cada evento crudo que llega a la suscripcion
// (en vivo o historial) que le corresponde -- un canal pooled sirve varias
// suscripciones distintas a la vez, asi que el dispatch es un registro
// central por simbolo+temporalidad, no un callback fijo por canal.
//
// Los metodos de CandlePool estan agrupados por responsabilidad en archivos
// separados del mismo paquete: candle_dispatch.go (registro de dispatch),
// candle_live.go (ciclo de vida de suscripciones en vivo), candle_reconnect.go
// (reconexion), candle_shutdown.go (apagado masivo) y candle_history.go
// (orquestacion de fetch historico).
type CandlePool struct {
	allocator *channelAllocator

	dispatchMu  sync.RWMutex
	dispatch    map[string]dispatchEntry
	dispatchSeq uint64

	// historyLocks serializa FetchHistory por simbolo+temporalidad -- dos
	// llamadas concurrentes para la MISMA clave (confirmado en vivo: el
	// backfill en lote y el catch-up diario corren a la vez al arrancar y
	// se solapan en los mismos simbolos) se pisaban el registro de
	// dispatch, y como dxFeed fusiona varios "add" al mismo tema en una
	// sola suscripcion, el "remove" de la primera mataba tambien la de la
	// segunda sin que su handler llegara a desregistrarse -- la
	// suscripcion quedaba viva en el servidor mandando actualizaciones
	// reales para siempre, sin nadie escuchando (huerfanos que no paran de
	// crecer, a diferencia de la rafaga acotada de unsubscribeDrainPeriod).
	historyLocks sync.Map // map[string]*sync.Mutex

	liveMu       sync.Mutex
	liveStopping int
	liveEpoch    uint64
	liveSubs     map[string]func(domain.Candle)
	// liveTicks reenvia la vela M1 EN FORMACION tras cada tick -- el canal
	// que alimenta la vela en formacion de los graficos (M1 directo, H1/D1
	// por agregacion en candle_ws_session.go). Nil para simbolos sin
	// suscripcion en vivo.
	liveTicks map[string]func(domain.Candle)

	currentMu sync.Mutex
	current   map[string]domain.Candle
	// lastClosed guarda la ULTIMA vela ya cerrada por simbolo (un solo
	// slot, no historia completa) -- base para fusionar una correccion
	// tardia que llega en formato COMPACT (solo trae los campos que
	// cambiaron): sin esta base, un campo que dxLink no reenvio se pierde
	// en vez de conservar el ultimo valor conocido. Protegido por currentMu,
	// no un mutex aparte -- ambos mapas cambian juntos en el mismo evento.
	lastClosed map[string]domain.Candle

	// lastLiveEventAtUnixNano: se toca en CADA evento M1 en vivo que procesa
	// handleLiveEvent, sin importar el simbolo -- LiveDataWatchdog lo usa
	// para medir "hace cuanto no llega NINGUNA vela nueva de NINGUN simbolo",
	// la unica señal que de verdad importa (ver live_data_watchdog.go). A
	// diferencia de lastMessageAtUnixNano de cada DxLinkConn (que se toca con
	// CUALQUIER mensaje, KEEPALIVE incluido), esta se toca solo con datos
	// reales -- confirmado en vivo el 2026-08-31: el socket seguia
	// respondiendo KEEPALIVE con normalidad 3+ horas despues de que la
	// suscripcion de datos se murio en silencio, asi que lastMessageAtUnixNano
	// nunca lo detecto.
	lastLiveEventAtUnixNano atomic.Int64

	// orphanEvents cuenta eventos que llegan para un simbolo+temporalidad
	// que ya no tiene handler registrado -- si esto crece SIN PARAR con el
	// tiempo, confirma una fuga de suscripcion server-side (lo que se vio y
	// se corrigio antes con el formato normalizado del simbolo). Una rafaga
	// acotada que no sigue creciendo es la condicion de carrera esperada
	// del unsubscribe (ver unsubscribeDrainPeriod), no una fuga.
	orphanEvents int64

	lateEvents             int64
	retired                retiredDispatch
	futureLiveDiscards     sampledDiscardCounter
	incompleteLiveDiscards sampledDiscardCounter
	lateUnchangedDiscards  sampledDiscardCounter

	// liveDayVolume: ver day_volume_live.go -- volumen del dia mantenido en
	// memoria por Trade/TradeETH en vivo, sobre el mismo canal que el M1 de
	// cada simbolo.
	liveDayVolumeMu sync.RWMutex
	liveDayVolume   map[string]liveDayVolumeEntry
	liveTrades      liveTradeRegistry

	activityMu        sync.Mutex
	lastEventAt       map[string]time.Time
	pendingRevive     map[string]reviveState
	orphanSince       map[string]time.Time
	lastRoutedAt      map[string]time.Time
	lastTradeAt       map[string]time.Time
	lastNewBarAt      map[string]time.Time
	lastBarTS         map[string]time.Time
	subscribedAt      map[string]time.Time
	silentHealHistory map[string][]time.Time

	resumeMu       sync.Mutex
	resume         map[string]resumeState
	reviveRunning  atomic.Bool
	movingSymbols  sync.Map
	historyLimiter *historySubLimiter
	rateReject     rateRejectTracker
}

func NewCandlePool(connFactory func(ctx context.Context) (*DxLinkConn, error), maxConnections int) *CandlePool {
	return NewCandlePoolWithChannels(connFactory, maxConnections, maxChannelsPerConnection)
}

func NewCandlePoolWithChannels(connFactory func(ctx context.Context) (*DxLinkConn, error), maxConnections, maxChannelsPerConn int) *CandlePool {
	p := &CandlePool{
		dispatch:          make(map[string]dispatchEntry),
		liveSubs:          make(map[string]func(domain.Candle)),
		liveTicks:         make(map[string]func(domain.Candle)),
		current:           make(map[string]domain.Candle),
		lastClosed:        make(map[string]domain.Candle),
		liveDayVolume:     make(map[string]liveDayVolumeEntry),
		lastEventAt:       make(map[string]time.Time),
		pendingRevive:     make(map[string]reviveState),
		orphanSince:       make(map[string]time.Time),
		lastRoutedAt:      make(map[string]time.Time),
		lastTradeAt:       make(map[string]time.Time),
		lastNewBarAt:      make(map[string]time.Time),
		lastBarTS:         make(map[string]time.Time),
		subscribedAt:      make(map[string]time.Time),
		silentHealHistory: make(map[string][]time.Time),
		historyLimiter:    newHistorySubLimiter(defaultHistorySubChangesPerMinute),
	}
	p.allocator = newChannelAllocator(connFactory, p.wireChannel, p.handleConnectionReconnect, maxConnections)
	p.allocator.onRateReject = p.handleChannelRateReject
	p.allocator.onSizeReject = p.handleChannelSizeReject
	p.allocator.setMaxChannelsPerConn(maxChannelsPerConn)
	log.Info().Int("max_connections", p.allocator.maxConnections).Int("max_channels_per_conn", p.allocator.maxChannelsPerConn).Msg("candle pool limits")
	return p
}

func (p *CandlePool) Connected() bool {
	connected, _ := p.allocator.stats()
	return connected > 0
}

func (p *CandlePool) SetMaxChannelsPerConn(n int) {
	p.allocator.setMaxChannelsPerConn(n)
	log.Info().Int("max_channels_per_conn", n).Msg("candle pool max channels per conn updated")
}

func (p *CandlePool) SetHistorySubChangesPerMinute(n int) {
	p.historyLimiter.setQuota(n)
}

// WarmUp abre la primera conexion/canal por adelantado -- sin esto, la
// primera peticion real (o el health check) paga el costo del handshake
// DxLink completo, y un fallo de credenciales/red recien se descubre en
// produccion sirviendo trafico en vez de al arrancar.
func (p *CandlePool) WarmUp(ctx context.Context) error {
	_, err := p.allocator.allocate(ctx)
	return err
}
