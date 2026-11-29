package tastytrade

import (
	"sync"
	"time"
)

const maxChannelsPerConnection = 8

type pooledConnection struct {
	conn *DxLinkConn

	mu                      sync.Mutex
	channels                []*pooledChannel
	consecutiveOpenTimeouts int
	quarantineStrikes       int
	quarantinedUntil        time.Time
}

func newPooledConnection(conn *DxLinkConn) *pooledConnection {
	return &pooledConnection{conn: conn}
}

// channelWithRoom nunca devuelve un canal de una conexion caida/reconectando
// -- ambos chequeos de "hay lugar" (por simbolo y por cantidad de canales,
// ver hasRoomForNewChannel) solo contaban simbolos/canales, nunca si el
// socket de abajo seguia vivo. Con una conexion en medio de reconnectLoop
// (puede tardar hasta 15 min si el rechazo fue por limite de sesiones, ver
// session_breaker.go), allocate() la seguia devolviendo como "con lugar" una
// y otra vez: cada intento de suscribir un simbolo nuevo fallaba contra ESA
// MISMA conexion muerta en vez de abrir una conexion nueva con las otras
// ~39 disponibles, dejando simbolos completos sin poder engancharse hasta
// que esa conexion en particular terminara de reconectar por su cuenta -- o,
// si eso nunca pasaba, hasta un reinicio manual del contenedor.
func (p *pooledConnection) channelWithRoom(exclude *pooledChannel, keys ...string) *pooledChannel {
	if !p.conn.Connected() {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, ch := range p.channels {
		if ch != exclude && !ch.isRetired() && ch.reserve(keys...) {
			return ch
		}
	}
	return nil
}

func (p *pooledConnection) channelFitting(exclude *pooledChannel, keys ...string) *pooledChannel {
	if !p.conn.Connected() {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, ch := range p.channels {
		if ch != exclude && !ch.isRetired() && ch.canFit(keys...) {
			return ch
		}
	}
	return nil
}

func (p *pooledConnection) hasRoomForNewChannel(maxChannels int) bool {
	if maxChannels <= 0 {
		maxChannels = maxChannelsPerConnection
	}
	if !p.conn.Connected() {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	active := 0
	for _, ch := range p.channels {
		if !ch.isRetired() {
			active++
		}
	}
	return active < maxChannels
}

func (p *pooledConnection) addChannel(ch *pooledChannel) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.channels = append(p.channels, ch)
}

func (p *pooledConnection) owns(ch *pooledChannel) bool {
	if ch.isRetired() {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, c := range p.channels {
		if c == ch {
			return true
		}
	}
	return false
}

func (p *pooledConnection) removeChannel(ch *pooledChannel) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	for i, c := range p.channels {
		if c == ch {
			p.channels = append(p.channels[:i], p.channels[i+1:]...)
			return true
		}
	}
	return false
}

func (p *pooledConnection) channelByID(id int) *pooledChannel {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, ch := range p.channels {
		if ch.channel != nil && ch.channel.id == id {
			return ch
		}
	}
	return nil
}

func (p *pooledConnection) takeRetiredSymbols() []string {
	p.mu.Lock()
	var kept, retired []*pooledChannel
	for _, ch := range p.channels {
		if ch.isRetired() {
			retired = append(retired, ch)
			continue
		}
		kept = append(kept, ch)
	}
	p.channels = kept
	p.mu.Unlock()

	var symbols []string
	for _, ch := range retired {
		symbols = append(symbols, ch.liveSymbols()...)
	}
	return symbols
}
