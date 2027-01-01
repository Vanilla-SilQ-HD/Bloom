package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"net"
	"net/netip"
	"slices"
	"sync/atomic"
	"time"
)

// A single resolver uses the regular Xray tunnel. With backups the relay
// shares that listener's address and DNAT rules. Its only outbound socket
// is the loopback SOCKS5 listener of this instance.
type dnsPolicy struct {
	Primary   string   `json:"primary"`
	Fallbacks []string `json:"fallbacks,omitempty"`
	Parallel  bool     `json:"parallel"`
}

func (p dnsPolicy) empty() bool { return p.Primary == "" && len(p.Fallbacks) == 0 && !p.Parallel }
func (p dnsPolicy) equal(q dnsPolicy) bool {
	return p.Primary == q.Primary && p.Parallel == q.Parallel && slices.Equal(p.Fallbacks, q.Fallbacks)
}
func (p dnsPolicy) valid() bool {
	if !validResolver(p.Primary) || len(p.Fallbacks) > 3 || p.Parallel && len(p.Fallbacks) == 0 {
		return false
	}
	for i, s := range p.Fallbacks {
		if !validResolver(s) || s == p.Primary || slices.Contains(p.Fallbacks[:i], s) {
			return false
		}
	}
	return true
}
func (m *manager) dnsSettings() dnsPolicy {
	if !m.book.dns.empty() {
		return m.book.dns
	}
	return dnsPolicy{Primary: m.gate.status().DNS}
}

type dnsRelay struct {
	ctx      context.Context
	cancel   context.CancelFunc
	tcp      net.Listener
	udp      net.PacketConn
	slots    chan struct{}
	targets  []string
	port     int
	parallel bool
	last     atomic.Uint32
}

func openRelay(addr string, port int, p dnsPolicy) (*dnsRelay, error) {
	if !p.valid() || len(p.Fallbacks) == 0 {
		return nil, errState
	}
	tcp, err := net.Listen("tcp4", addr)
	if err != nil {
		return nil, err
	}
	udp, err := net.ListenPacket("udp4", addr)
	if err != nil {
		tcp.Close()
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &dnsRelay{ctx: ctx, cancel: cancel, tcp: tcp, udp: udp, slots: make(chan struct{}, 32), port: port, targets: append([]string{p.Primary}, p.Fallbacks...), parallel: p.Parallel}, nil
}

func (r *dnsRelay) close() {
	if r == nil {
		return
	}
	r.cancel()
	r.tcp.Close()
	r.udp.Close()
}

func (r *dnsRelay) lastReply() string {
	if n := r.last.Load(); n > 0 {
		return r.targets[n-1]
	}
	return ""
}

func (r *dnsRelay) serve() {
	go func() {
		buf := make([]byte, 4097)
		for {
			n, addr, err := r.udp.ReadFrom(buf)
			if err != nil {
				return
			}
			if n > 4096 {
				continue
			}
			select {
			case r.slots <- struct{}{}:
				q := bytes.Clone(buf[:n])
				go func() {
					defer func() { <-r.slots }()
					if reply := r.answer(q, true); len(reply) > 0 {
						r.udp.WriteTo(reply, addr)
					}
				}()
			default:
			}
		}
	}()
	go func() {
		for {
			c, err := r.tcp.Accept()
			if err != nil {
				return
			}
			select {
			case r.slots <- struct{}{}:
				go r.handleTCP(c)
			default:
				c.Close()
			}
		}
	}()
}

func (r *dnsRelay) handleTCP(c net.Conn) {
	defer func() { c.Close(); <-r.slots }()
	stop := context.AfterFunc(r.ctx, func() { c.Close() })
	defer stop()
	for {
		c.SetDeadline(time.Now().Add(12 * time.Second))
		q := readDNS(c, 4096)
		if q == nil {
			return
		}
		result := r.answer(q, false)
		if len(result) == 0 || !writeDNS(c, result) {
			return
		}
	}
}

func readDNS(r io.Reader, limit int) []byte {
	var header [2]byte
	if _, e := io.ReadFull(r, header[:]); e != nil {
		return nil
	}
	n := int(binary.BigEndian.Uint16(header[:]))
	if n < 12 || n > limit {
		return nil
	}
	data := make([]byte, n)
	if _, e := io.ReadFull(r, data); e != nil {
		return nil
	}
	return data
}
func writeDNS(w io.Writer, data []byte) bool {
	if len(data) < 12 || len(data) > 65535 {
		return false
	}
	framed := binary.BigEndian.AppendUint16(nil, uint16(len(data)))
	n, err := w.Write(append(framed, data...))
	return err == nil && n == len(data)+2
}

// One standard query with an uncompressed question. Return the end of the
// question and an EDNS-aware UDP ceiling. Never fragment a larger TCP reply.
func dnsQuestion(q []byte) (int, int) {
	if len(q) < 17 || q[2]&0xf8 != 0 || binary.BigEndian.Uint16(q[4:]) != 1 || binary.BigEndian.Uint32(q[6:]) != 0 {
		return 0, 0
	}
	i := 12
	for {
		if i >= len(q) || i-12 >= 255 {
			return 0, 0
		}
		n := int(q[i])
		if n > 63 {
			return 0, 0
		}
		i++
		if n == 0 {
			break
		}
		i += n
	}
	end := i + 4
	if end > len(q) {
		return 0, 0
	}
	limit := 512
	if binary.BigEndian.Uint16(q[10:]) > 0 && len(q) >= end+11 && q[end] == 0 && binary.BigEndian.Uint16(q[end+1:]) == 41 {
		limit = min(1232, max(512, int(binary.BigEndian.Uint16(q[end+3:]))))
	}
	return end, limit
}

func (r *dnsRelay) answer(q []byte, udp bool) []byte {
	end, limit := dnsQuestion(q)
	if end == 0 {
		return nil
	}
	ctx, cancel := context.WithCancel(r.ctx)
	defer cancel()
	type response struct {
		i    int
		data []byte
	}
	answers := make(chan response, len(r.targets))
	for i := 0; i < len(r.targets); {
		count := 1
		if i == 0 && r.parallel {
			count = 2
		}
		for n := i; n < i+count; n++ {
			go func() {
				answers <- response{n, queryVPN(ctx, r.port, r.targets[n], q, end)}
			}()
		}
		for range count {
			a := <-answers
			if len(a.data) == 0 {
				continue
			}
			r.last.Store(uint32(a.i + 1))
			if !udp || len(a.data) <= limit {
				return a.data
			}
			// RFC 1035 TC. The client can retry over TCP using the same LAN address.
			return dnsError(q, end, true)
		}
		if ctx.Err() != nil {
			return nil
		}
		i += count
	}
	// No fallback to the system or an unprotected upstream.
	return dnsError(q, end, false)
}

func dnsError(q []byte, end int, truncated bool) []byte {
	out := bytes.Clone(q[:end])
	out[2] = 0x80 | q[2]&1
	out[3] = 0x82 // RA + SERVFAIL
	clear(out[6:12])
	if truncated {
		out[2] |= 2
		out[3] = 0x80
	}
	return out
}

// RFC 1928 CONNECT to a numeric IPv4 address, port 53. DNS over TCP keeps
// each reply on its own tunnel stream, including for a UDP client query.
func queryVPN(parent context.Context, port int, upstream string, q []byte, end int) []byte {
	ctx, cancel := context.WithTimeout(parent, 1800*time.Millisecond)
	defer cancel()
	ip, err := netip.ParseAddr(upstream)
	if err != nil || !ip.Is4() {
		return nil
	}
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp4", local(port))
	if err != nil {
		return nil
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	var buf [22]byte
	if _, err = conn.Write([]byte{5, 1, 0}); err != nil {
		return nil
	}
	if _, err = io.ReadFull(conn, buf[:2]); err != nil || buf[0] != 5 || buf[1] != 0 {
		return nil
	}
	dst := append([]byte{5, 1, 0, 1}, ip.AsSlice()...)
	if _, err = conn.Write(append(dst, 0, 53)); err != nil {
		return nil
	}
	if _, err = io.ReadFull(conn, buf[:4]); err != nil || buf[0] != 5 || buf[1] != 0 || buf[2] != 0 {
		return nil
	}
	size := map[byte]int{1: 6, 4: 18}[buf[3]]
	if size == 0 {
		return nil
	}
	if _, err = io.ReadFull(conn, buf[:size]); err != nil || !writeDNS(conn, q) {
		return nil
	}
	reply := readDNS(conn, 65535)
	if !acceptedAnswer(q, reply, end) {
		return nil
	}
	return reply
}

func acceptedAnswer(q, reply []byte, end int) bool {
	if end < 17 || len(q) < end || len(reply) < end || !bytes.Equal(q[:2], reply[:2]) || reply[2]&0xfa != 0x80 || !bytes.Equal(reply[4:6], q[4:6]) || !bytes.Equal(reply[12:end], q[12:end]) {
		return false
	}
	switch reply[3] & 15 {
	case 0, 3:
		return true // A negative DNS answer also ends the search.
	}
	return false
}
