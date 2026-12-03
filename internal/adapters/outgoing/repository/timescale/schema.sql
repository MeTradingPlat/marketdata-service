CREATE EXTENSION IF NOT EXISTS timescaledb;

CREATE TABLE IF NOT EXISTS tracked_symbols (
    symbol_id     SERIAL PRIMARY KEY,
    symbol        VARCHAR(20) NOT NULL UNIQUE,
    market        VARCHAR(10) NOT NULL,
    is_active     BOOLEAN NOT NULL DEFAULT TRUE,
    is_etf        BOOLEAN NOT NULL DEFAULT FALSE,
    description   VARCHAR(500) NOT NULL DEFAULT '',
    first_seen_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ALTERs separados del CREATE de arriba: la tabla ya existia en produccion
-- desde antes de que estas columnas existieran, CREATE TABLE IF NOT EXISTS
-- no la toca en un despliegue sobre una BD ya inicializada.
ALTER TABLE tracked_symbols ADD COLUMN IF NOT EXISTS is_etf BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE tracked_symbols ADD COLUMN IF NOT EXISTS description VARCHAR(500) NOT NULL DEFAULT '';

-- last_volume/last_volume_ts denormalizan el volumen del D1 mas reciente de
-- cada simbolo directo en tracked_symbols -- para ordenar /symbols/search
-- por volumen (mas relevante que alfabetico para un screener) sin tocar el
-- hypertable candles en cada busqueda. Se actualiza en Save() solo con
-- velas D1, comparando contra last_volume_ts para no dejar que un
-- re-fetch nocturno mas viejo (ver incrementalMargin) pise el valor mas
-- reciente si llega en otro orden dentro del mismo batch.
ALTER TABLE tracked_symbols ADD COLUMN IF NOT EXISTS last_volume BIGINT NOT NULL DEFAULT 0;
ALTER TABLE tracked_symbols ADD COLUMN IF NOT EXISTS last_volume_ts TIMESTAMPTZ;
CREATE INDEX IF NOT EXISTS idx_tracked_symbols_volume ON tracked_symbols (last_volume DESC);

-- OHLC/VWAP en DOUBLE PRECISION, no NUMERIC(18,6) -- mismo tipo que Go ya
-- usa internamente (float64), y algunos penny stocks reportan barras
-- historicas pre-reverse-split con valores que exceden el rango de
-- NUMERIC(18,6) (confirmado en vivo: overflow real en XXII/GWAV). Guardar
-- el valor real tal cual que reportar el feed es preferible a recortarlo o
-- descartar la barra entera.
CREATE TABLE IF NOT EXISTS candles (
    symbol_id   INT NOT NULL REFERENCES tracked_symbols(symbol_id),
    timeframe   VARCHAR(6) NOT NULL,
    ts          TIMESTAMPTZ NOT NULL,
    open        DOUBLE PRECISION NOT NULL,
    high        DOUBLE PRECISION NOT NULL,
    low         DOUBLE PRECISION NOT NULL,
    close       DOUBLE PRECISION NOT NULL,
    volume      BIGINT NOT NULL DEFAULT 0,
    trade_count INT,
    vwap        DOUBLE PRECISION,
    source      VARCHAR(16) NOT NULL DEFAULT 'tastytrade',
    PRIMARY KEY (symbol_id, timeframe, ts)
);

-- Mismo patron probado en historical-data-service: hypertable comprimida
-- por serie (symbol_id+timeframe). chunk_time_interval bajado de 7 a 2 dias
-- el 2026-08-23, y de 2 a 1 dia el 2026-09-02: compress_after de TimescaleDB
-- cuenta desde el FINAL del rango del chunk, no desde que se escribe cada
-- fila -- con chunks de 7 dias, un chunk recien era candidato a comprimirse
-- 7+2=9 dias despues de su primera vela (confirmado en vivo: el chunk activo
-- pesaba 640MB sin comprimir y seguia creciendo). Con chunks de 2 dias el
-- retraso bajo a ~4 dias, pero "hoy" y "ayer" seguian cayendo en el MISMO
-- chunk todavia abierto -- el barrido nocturno de compresion (22-23hs UTC,
-- ver docs de compresion) nunca llegaba a comprimir nada reciente por mas
-- que corriera todas las noches, porque el chunk de 2 dias de ancho no
-- terminaba de cerrar. Con chunks de 1 dia, cada dia calendario cierra su
-- propio chunk y el barrido nocturno SI lo alcanza esa misma noche.
-- set_chunk_time_interval() (mas abajo) solo afecta chunks NUEVOS, no
-- migra los ya creados con el ancho viejo -- sin downtime ni reproceso.
SELECT create_hypertable('candles', 'ts', chunk_time_interval => INTERVAL '1 day', if_not_exists => TRUE);
SELECT set_chunk_time_interval('candles', INTERVAL '1 day');

ALTER TABLE candles SET (
    timescaledb.compress,
    timescaledb.compress_segmentby = 'symbol_id, timeframe',
    timescaledb.compress_orderby = 'ts DESC'
);

-- compress_after bajado de 2 a 1 dia el 2026-09-02 junto con el chunk de
-- arriba -- con chunks de 1 dia esto da un buffer real de ~2 dias (1+1)
-- antes de que un chunk sea candidato a comprimirse, la misma proporcion
-- chunk:buffer que el esquema anterior (2:2), solo que a la mitad de
-- tamaño. Sigue siendo tiempo de sobra para que Save() reciba UPSERTs de
-- velas recien cerradas. Desde que Save() distingue velas verificadas
-- (verified=TRUE, las que avanzan watermark = vienen del refill/backfill)
-- de las provisionales en vivo (verified=FALSE, sin watermark -- un
-- reinicio las re-pide y reemplaza), las velas viejas nunca se re-escriben:
-- el refill solo pide hacia adelante desde el watermark y el replay en vivo
-- toca minutos recientes. El margen incremental se redujo a 1 barra
-- (IncrementalMargin) para que ningun re-fetch atrasado intente upsertear
-- un chunk ya comprimido.
-- initial_start en 02:30 UTC: vivia sin versionar en el servidor a las
-- 23:26 UTC (perdido si se recrea el volumen) -- ANTES de que arranque el
-- barrido nocturno (20:05 ET = 00:05 UTC en horario de verano, 01:05 UTC en
-- invierno, ver NextMaintenanceWindowAt), asi que corria todas las noches
-- sin comprimir nunca nada reciente. 02:30 UTC da margen real sobre el fin
-- del barrido observado en vivo (~00:34 UTC en verano) incluso en horario
-- de invierno (~01:45 UTC estimado).
SELECT add_compression_policy('candles', INTERVAL '1 day', if_not_exists => TRUE, initial_start => '2026-01-01 02:30:00+00'::timestamptz);

-- Mismo tuning de historical-data-service: evita la pasada de vacuum de
-- 30+ min vista en produccion con esta tabla bajo escritura constante.
ALTER TABLE candles SET (
    autovacuum_vacuum_scale_factor = 0.02,
    autovacuum_analyze_scale_factor = 0.02,
    autovacuum_vacuum_cost_limit = 1000
);

-- D1/H1 en hypertable propia con chunks de 30 dias: 26 anos de D1 en chunks de 1 dia eran ~6750 chunks (planes y locks gigantes).
CREATE TABLE IF NOT EXISTS candles_history (
    symbol_id INT NOT NULL REFERENCES tracked_symbols(symbol_id),
    timeframe VARCHAR(6) NOT NULL,
    ts TIMESTAMPTZ NOT NULL,
    open DOUBLE PRECISION NOT NULL,
    high DOUBLE PRECISION NOT NULL,
    low DOUBLE PRECISION NOT NULL,
    close DOUBLE PRECISION NOT NULL,
    volume BIGINT NOT NULL DEFAULT 0,
    trade_count INT,
    vwap DOUBLE PRECISION,
    source VARCHAR(16) NOT NULL DEFAULT 'tastytrade',
    verified BOOLEAN NOT NULL DEFAULT FALSE,
    last_written_at TIMESTAMPTZ,
    PRIMARY KEY (symbol_id, timeframe, ts)
);
SELECT create_hypertable('candles_history', 'ts', chunk_time_interval => INTERVAL '30 days', if_not_exists => TRUE);
ALTER TABLE candles_history SET (timescaledb.compress, timescaledb.compress_segmentby = 'symbol_id, timeframe', timescaledb.compress_orderby = 'ts DESC');
SELECT add_compression_policy('candles_history', INTERVAL '35 days', if_not_exists => TRUE, initial_start => '2026-01-01 02:30:00+00'::timestamptz);
ALTER TABLE candles_history SET (autovacuum_vacuum_scale_factor = 0.02, autovacuum_analyze_scale_factor = 0.02, autovacuum_vacuum_cost_limit = 1000);
ALTER TABLE candles_history ADD COLUMN IF NOT EXISTS observed_at TIMESTAMPTZ;

-- last_ts refleja hasta donde llega la data real por simbolo+temporalidad,
-- actualizado en cada Save() (incluye M1 en vivo) y en cada agregacion
-- H1/D1 de medianoche -- consulta barata sin escanear candles.
CREATE TABLE IF NOT EXISTS watermarks (
    symbol_id  INT NOT NULL REFERENCES tracked_symbols(symbol_id),
    timeframe  VARCHAR(6) NOT NULL,
    last_ts    TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (symbol_id, timeframe)
);

-- dividend_amount/dividend_frequency de /market-data/by-type, refrescados en
-- el barrido nocturno (ver catchup.RefreshDividends). 0 significa "el emisor
-- no reparte dividendo" (SPAC, warrant, ETN, ETF apalancado sin
-- distribucion) -- confirmado con muestra real, no una ausencia de datos.
CREATE TABLE IF NOT EXISTS dividends (
    symbol_id          INT NOT NULL PRIMARY KEY REFERENCES tracked_symbols(symbol_id),
    dividend_amount    DOUBLE PRECISION NOT NULL DEFAULT 0,
    dividend_frequency DOUBLE PRECISION NOT NULL DEFAULT 0,
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Resto de fundamentales de TastyTrade (/market-data/by-type +
-- /market-metrics, ver tastytrade/market_metrics.go), agregadas a la misma
-- tabla en vez de crear una nueva -- mismo symbol_id, mismo ciclo de vida.
-- Columnas separadas por endpoint de origen para que cada refresco solo
-- toque las suyas via UPSERT (ver FundamentalsRepository).
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS trading_status TEXT;
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS halt_start_time BIGINT;
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS halt_end_time BIGINT;
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS market_data_updated_at TIMESTAMPTZ;

ALTER TABLE dividends ADD COLUMN IF NOT EXISTS market_cap DOUBLE PRECISION;
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS eps DOUBLE PRECISION;
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS beta DOUBLE PRECISION;
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS lendability TEXT;
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS borrow_rate DOUBLE PRECISION;
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS liquidity DOUBLE PRECISION;
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS liquidity_rating INT;
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS implied_volatility_index DOUBLE PRECISION;
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS implied_volatility_rank DOUBLE PRECISION;
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS implied_volatility_percentile DOUBLE PRECISION;
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS next_earnings_date TEXT;
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS metrics_updated_at TIMESTAMPTZ;

-- shares_outstanding/float_shares/short_interest/short_ratio no vienen de
-- TastyTrade (confirmado contra /market-metrics, /market-data/by-type e
-- /instruments/equities reales, ninguna los trae) -- vienen de SEC EDGAR
-- (companyfacts.zip + insider/institutional ownership bulk data) y FINRA
-- (CSV quincenal de interes en corto). external_updated_at es NULL hasta
-- que ese refresco corre por primera vez para el simbolo -- distinto de
-- "corrio y no encontro dato" (que deja la columna en NULL tambien, pero
-- external_updated_at si queda seteado -- la app distingue por esa fecha,
-- no por si el valor es NULL).
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS shares_outstanding BIGINT;
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS float_shares BIGINT;
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS short_interest DOUBLE PRECISION;
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS short_ratio DOUBLE PRECISION;
-- short_interest_shares es el dato CRUDO de FINRA (acciones en corto); el
-- porcentaje se calcula al momento de leer contra el float vigente, para
-- que nunca quede desincronizado cuando el float cambia despues (ver
-- domain.ShortInterestPercent). short_interest_settlement permite
-- descartar releases de FINRA demasiado viejas (publicacion quincenal,
-- con mas de ~5 semanas de atraso no es dato util).
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS short_interest_shares BIGINT;
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS short_interest_settlement TEXT;
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS external_updated_at TIMESTAMPTZ;
-- insider_shares/insider_ciks son intermedios de RefreshExternalFundamentals
-- (Form 3/4/5 bulk) que RefreshBeneficialOwners lee despues para calcular
-- floatShares real sin restar dos veces la posicion de un insider que
-- tambien sea holder 5%+. float_updated_at solo se toca cuando floatShares
-- pasa de heuristico (90% de sharesOutstanding) a real, para poder rotar
-- por "el que hace mas tiempo no se refresca de verdad" (ver
-- GetSymbolsDueForFloatRefresh).
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS insider_shares BIGINT;
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS insider_ciks TEXT[];
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS float_updated_at TIMESTAMPTZ;
-- occurred_date es la fecha del ultimo reporte de earnings REAL (con EPS
-- ya publicado) -- viene de un endpoint separado de TastyTrade
-- (historic-corporate-events/earnings-reports), por-simbolo, sin batch.
-- earnings_updated_at marca cuando corrio ese refresco por ultima vez.
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS occurred_date TEXT;
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS earnings_updated_at TIMESTAMPTZ;

-- Log de cuando se calculo cada refresh diario de fundamentales (beta,
-- earnings, market metrics, externos) -- un paso se salta en reinicios
-- dentro de la misma ventana de mantenimiento (cierre de mercado +
-- postCloseDelay, ver daily_catchup.NextMaintenanceWindowAt): el done_at
-- persiste en postgres, asi un redeploy a mitad de dia no recalcula lo que
-- ya se calculo tras el cierre. Solo se registra un paso que termino OK.
CREATE TABLE IF NOT EXISTS fundamental_refresh_log (
    step TEXT PRIMARY KEY,
    done_at TIMESTAMPTZ NOT NULL
);

-- Guard por-simbolo para el beta y el prevClose calculados en el backfill:
-- cada simbolo lleva su propia fecha de calculo (el refresh solo recalcula
-- los vencidos o nunca calculados dentro de la ventana de mantenimiento
-- actual, ver refreshFundamentalsOnce y RefreshPrevClose).
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS beta_updated_at TIMESTAMPTZ;
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS prev_close NUMERIC;
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS prev_close_updated_at TIMESTAMPTZ;

-- Volumen post-market de la sesion anterior -- ver domain.Fundamentals.
-- PrevPostMarketVolume. Mismo guard por-simbolo que prev_close.
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS prev_post_market_volume BIGINT;
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS prev_post_market_volume_updated_at TIMESTAMPTZ;

-- Open interest y guard por-simbolo para refresco diario
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS open_interest DOUBLE PRECISION;
ALTER TABLE dividends ADD COLUMN IF NOT EXISTS open_interest_updated_at TIMESTAMPTZ;

-- verified: las velas guardadas por el refill/backfill (Save withWatermark
-- = TRUE) son verificadas (vienen de TastyTrade pedidas expresamente) --
-- las del live en vivo (sin watermark) son provisionales y un reinicio las
-- re-pide. La compresion puede ser agresiva porque las verificadas nunca
-- se re-escriben.
ALTER TABLE candles ADD COLUMN IF NOT EXISTS verified BOOLEAN NOT NULL DEFAULT FALSE;

-- last_written_at: hora real (reloj de Postgres) de la ULTIMA escritura de
-- esta fila -- distinta de "ts" (el minuto de mercado que representa). Se
-- actualiza en cada upsert (Save() la fuerza siempre, no solo al crear la
-- fila), asi que compararla contra ts+timeframe mide cuanto tarda una vela
-- en verse "quieta" (dejar de recibir revisiones) despues de su cierre real
-- -- confirmado en vivo el 2026-08-27 con EMAT: un pico de volumen en un M1
-- parecia tardar varios minutos en reflejarse completo rio abajo, sin forma
-- de medirlo directo hasta ahora.
--
-- NULLABLE, sin DEFAULT: TimescaleDB rechaza agregar una columna con
-- default no constante (now()) a una hypertable con columnstore activado
-- -- confirmado en vivo el 2026-08-28, tumbo TODOS los guardados de velas
-- (sweep y en vivo) hasta que se corrigio. Las filas viejas ya comprimidas
-- se quedan en NULL para siempre (no se pueden backfillear sin
-- descomprimir); Save() ya manda now() explicito en cada INSERT/UPDATE, asi
-- que toda fila nueva o tocada de aca en adelante si la tiene.
ALTER TABLE candles ADD COLUMN IF NOT EXISTS last_written_at TIMESTAMPTZ;
ALTER TABLE candles ADD COLUMN IF NOT EXISTS observed_at TIMESTAMPTZ;

-- candles_m5/candles_m15 (continuous aggregates de TimescaleDB sobre M1)
-- RETIRADOS el 2026-08-23: GetSeriesAggregatedBatch/getAggregatedCandles ya
-- no leen ninguna vista propia, agregan M1 cruda on-the-fly para TODOS los
-- timeframes derivados (ver candle_aggregation.go) -- el refresh policy de
-- estas vistas solo mantenia una ventana reciente (start_offset de 1 dia) y
-- nunca hizo backfill de historia vieja, dejando un hueco real de datos
-- confirmado en vivo (M5 sin nada antes del 17 de agosto). Sin este DROP
-- los jobs de refresco (job_id 1002/1003) seguirian corriendo cada 5/15 min
-- releyendo M1 y escribiendo en las hypertables materializadas sin que
-- ningun caller las lea mas -- puro gasto de CPU/IO en el VAIO.
DROP MATERIALIZED VIEW IF EXISTS candles_m5 CASCADE;
DROP MATERIALIZED VIEW IF EXISTS candles_m15 CASCADE;

-- Perfil de volumen acumulado por franja de la sesion extendida (04:00-20:00
-- ET, 960 slots M1): promedio, sobre las ultimas N sesiones, del volumen
-- acumulado del dia hasta el cierre de cada minuto. Un array por simbolo,
-- recalculado una vez por ventana de mantenimiento (ver
-- catchup.RefreshVolumeProfile); sessions=0 y array vacio marcan "se intento
-- y no hay datos" para no recalcularlo en cada reinicio.
CREATE TABLE IF NOT EXISTS volume_profiles (
    symbol_id   INT PRIMARY KEY REFERENCES tracked_symbols(symbol_id),
    sessions    SMALLINT NOT NULL,
    cumulative  REAL[] NOT NULL,
    computed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- day_volumes: volumen real del dia por simbolo, resuelto via el evento
-- Trade de DxLink (dayVolume) -- reemplaza la suma de Candle.volume, que
-- solo trae 40-60% del consolidado real (confirmado en vivo 2026-09-22).
-- Se pisa entero en cada refresco (StartDayVolumeRefreshLoop, cada 5 min);
-- day filtra un valor de ayer que quedo sin refrescar todavia hoy.
CREATE TABLE IF NOT EXISTS day_volumes (
    symbol_id  INT PRIMARY KEY REFERENCES tracked_symbols(symbol_id),
    day        DATE NOT NULL,
    volume     BIGINT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- Volumen acumulado (Trade.dayVolume) al cierre del pre-market (~9:29 ET) y de
-- la sesion regular (~16:01 ET): pre-market = pre_market_end_volume, post-
-- market = volumen actual - regular_end_volume (ver real_session_volumes.go).
ALTER TABLE day_volumes ADD COLUMN IF NOT EXISTS pre_market_end_volume BIGINT;
ALTER TABLE day_volumes ADD COLUMN IF NOT EXISTS regular_end_volume BIGINT;

-- session_volumes: pre y post-market consolidados de cada sesion (Trade.dayVolume),
-- capturados al fin del post y leidos por la API en fase Closed y por el
-- refresco nocturno de prev_post_market_volume (una fila por simbolo y dia,
-- a diferencia de day_volumes). 30 dias de retencion.
CREATE TABLE IF NOT EXISTS session_volumes (
    symbol_id          INT NOT NULL REFERENCES tracked_symbols(symbol_id),
    day                DATE NOT NULL,
    pre_market_volume  BIGINT,
    post_market_volume BIGINT,
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (symbol_id, day)
);
