package server

import (
	"net"
	"net/netip"
	"sync"
)

// LimitListener drops connections above a number, in all and per address: a stranger must not
// fill the memory. Each application and each open page holds one. perAddress is 0 behind a
// proxy, where every connection has the same address.
func LimitListener(l net.Listener, total, perAddress int) net.Listener {
	return &limited{Listener: l, total: total, per: perAddress, open: map[netip.Addr]int{}}
}

type limited struct {
	net.Listener
	total, per int

	mu    sync.Mutex
	count int
	open  map[netip.Addr]int
}

func (l *limited) Accept() (net.Conn, error) {
	for {
		c, err := l.Listener.Accept()
		if err != nil {
			return nil, err
		}
		ap, _ := netip.ParseAddrPort(c.RemoteAddr().String())
		ip := ap.Addr().Unmap()
		if l.take(ip) {
			return &limitedConn{Conn: c, done: sync.OnceFunc(func() { l.release(ip) })}, nil
		}
		c.Close()
	}
}

func (l *limited) take(ip netip.Addr) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.count >= l.total || (l.per > 0 && l.open[ip] >= l.per) {
		return false
	}
	l.count++
	l.open[ip]++
	return true
}

func (l *limited) release(ip netip.Addr) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.count--
	if l.open[ip]--; l.open[ip] == 0 {
		delete(l.open, ip)
	}
}

type limitedConn struct {
	net.Conn
	done func()
}

func (c *limitedConn) Close() error {
	defer c.done()
	return c.Conn.Close()
}
