package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	proxyPort = 19451
	dnsPort   = 19453
	fwMark    = "0x424c"
	// BusyBox ip in stock OpenWrt only accepts 8-bit table IDs.
	routeTable = "213"
	preference = "10561"
	fencePref  = "10562"
)

type gatewayStatus struct {
	Fallbacks  []string `json:"fallbacks,omitempty"`
	Parallel   bool     `json:"parallel"`
	LastDNS    string   `json:"lastDNS,omitempty"`
	LAN        string   `json:"lan"`
	DNS        string   `json:"dns"`
	Firewall   string   `json:"firewall"`
	Guarded    bool     `json:"guarded"`
	Pending    bool     `json:"pending"`
	BootGuard  bool     `json:"bootGuard"`
	Armed      bool     `json:"armed"`
	GuardError bool     `json:"guardError,omitempty"`
	ResetGuard bool     `json:"resetGuard"`
	RouteError bool     `json:"routeError,omitempty"`
	Repairs    int      `json:"repairs"`
}

var (
	errDNSFence   = errors.New("cannot protect LAN DNS during a firewall reset")
	errRoute      = errors.New("cannot install or remove LAN routing")
	ifName        = regexp.MustCompile(`^[[:alnum:]][[:alnum:]_.-]{0,14}$`)
	reservedRoute = regexp.MustCompile(`(^|\s)(` + preference + `:|` + fencePref + `:|(?:table|lookup)\s+` + routeTable + `\b|fwmark (?:0x0*424c|16972)\b)`)
)

type firewallCommand struct {
	line, input string
}

type routeChange struct {
	group       string
	add, remove firewallCommand
}

type dnsFence interface {
	check() (repaired bool, err error)
	remove() error
}

type router struct {
	info        gatewayStatus
	run         func(context.Context, firewallCommand) (string, error)
	undo        []routeChange
	ready       bool
	address     string
	releaseHold func()
	legacyDNS   dnsFence
	owner       string
	baseline    map[string]string
	ipv6        bool
}

func validResolver(dns string) bool {
	resolver, err := netip.ParseAddr(dns)
	return err == nil && resolver.Is4() && resolver.IsGlobalUnicast() && resolver.As4()[0] != 0 && resolver.As4()[0] < 224
}
func newGateway(lan, dns, backend string, panel, socks int) (*router, error) {
	if runtime.GOOS != "linux" || !ifName.MatchString(lan) || lan == "lo" || !validResolver(dns) || backend != "nft" && backend != "iptables" ||
		panel == proxyPort || panel == dnsPort || socks == proxyPort || socks == dnsPort {
		return nil, errRoute
	}
	return &router{info: gatewayStatus{LAN: lan, DNS: dns, Firewall: backend}, run: runFirewall, ipv6: !missing("/proc/net/if_inet6")}, nil
}

func (g *router) status() *gatewayStatus {
	s := g.info
	s.Guarded = g.ready && !s.RouteError
	s.Pending = !g.ready && (len(g.undo) > 0 || g.legacyDNS != nil)
	return &s
}
func (g *router) dnsAddress() string { return net.JoinHostPort(g.address, strconv.Itoa(dnsPort)) }
func (g *router) inbounds(policy dnsPolicy) []object {
	// DNS needs conntrack's reverse NAT: the client must see the resolver
	// it originally queried as the source, including for UDP replies.
	entries := []object{
		{"tag": "lan", "listen": "127.0.0.1", "port": proxyPort, "protocol": "tunnel", "settings": object{"network": "tcp,udp", "followRedirect": true}, "streamSettings": object{"sockopt": object{"tproxy": "tproxy"}}},
	}
	if len(policy.Fallbacks) == 0 {
		entries = append(entries, object{"tag": "resolver", "listen": g.address, "port": dnsPort, "protocol": "tunnel", "settings": object{"network": "tcp,udp", "address": policy.Primary, "port": 53}})
	}
	return entries
}

func lanAddress(name string) string {
	iface, e := net.InterfaceByName(name)
	if e != nil || iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagUp == 0 {
		return ""
	}
	addrs, e := iface.Addrs()
	if e != nil {
		return ""
	}
	for _, a := range addrs {
		ip, _, e := net.ParseCIDR(a.String())
		if e == nil && ip.To4() != nil && ip.IsGlobalUnicast() {
			return ip.String()
		}
	}
	return ""
}

// Only fixed command names, numeric constants and a validated interface name.
// No shell, no application config, no changes to OUTPUT or default routes.
func runFirewall(ctx context.Context, c firewallCommand) (string, error) {
	args := strings.Fields(c.line)
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	proc := exec.CommandContext(ctx, args[0], args[1:]...)
	proc.Stdin = strings.NewReader(c.input)
	out, err := proc.Output()
	return string(out), err
}
func (g *router) check(ctx context.Context, line string) (string, error) {
	return g.run(ctx, firewallCommand{line: line})
}
func (g *router) apply(ctx context.Context, group, add, remove string, stdin string) error {
	cmd := firewallCommand{line: add, input: stdin}
	if _, err := g.run(ctx, cmd); err != nil {
		return errRoute
	}
	g.undo = append(g.undo, routeChange{group, cmd, firewallCommand{line: remove}})
	return nil
}
func (g *router) enable(ctx context.Context) error {
	if g.ready {
		return nil
	}
	if len(g.undo) != 0 || g.legacyDNS != nil {
		return errRoute
	}
	g.address = lanAddress(g.info.LAN)
	if g.address == "" {
		return errRoute
	}
	// Avoid directing clients into an unrelated service on a reserved port.
	for _, addr := range []string{local(proxyPort), net.JoinHostPort(g.address, strconv.Itoa(dnsPort))} {
		tcp, e := net.Listen("tcp4", addr)
		if e != nil {
			return errRoute
		}
		tcp.Close()
		udp, e := net.ListenPacket("udp4", addr)
		if e != nil {
			return errRoute
		}
		udp.Close()
	}
	g.owner = guardToken()
	g.ipv6 = !missing("/proc/net/if_inet6")
	if err := g.install(ctx); err != nil {
		return err
	}
	g.releaseHold = holdLAN(g.info.LAN, g.owner)
	if g.releaseHold == nil {
		g.legacyDNS = newDNSFence(g.info.LAN, g.ipv6)
		if _, err := g.legacyDNS.check(); err != nil {
			_ = g.disable()
			return errDNSFence
		}
	}
	g.info.ResetGuard = true
	g.baseline = make(map[string]string)
	return nil
}
func (g *router) install(ctx context.Context) error {
	for _, cmd := range []string{"ip -4 rule show", "ip -4 route show table all"} {
		out, err := g.check(ctx, cmd)
		if err != nil || reservedRoute.MatchString(out) {
			return errRoute
		}
	}
	if g.ipv6 {
		out, err := g.check(ctx, "ip -6 rule show")
		if err != nil || hasPriority(out, fencePref) {
			return errRoute
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	defer func() {
		if !g.ready {
			_ = g.disable()
		}
	}()
	// Policy routing survives a netfilter reset. Local destinations and the
	// marked TPROXY route are resolved first. Only packets arriving from the
	// selected LAN reach this fallback, never Xray's own outgoing sockets.
	for _, family := range g.families() {
		base := "ip -" + family + " rule "
		fence := " pref " + fencePref + " iif " + g.info.LAN + " type blackhole"
		if g.apply(ctx, base+"show", base+"add"+fence, base+"del"+fence, "") != nil {
			return errRoute
		}
	}
	route := " local 0.0.0.0/0 dev lo table " + routeTable
	rule := " pref " + preference + " fwmark " + fwMark + " lookup " + routeTable
	if g.apply(ctx, routes4, "ip -4 route add"+route, "ip -4 route del"+route, "") != nil ||
		g.apply(ctx, rules4, "ip -4 rule add"+rule, "ip -4 rule del"+rule, "") != nil {
		return errRoute
	}
	if g.info.Firewall == "nft" {
		if err := g.apply(ctx, mainTable, "nft -f -", "nft delete table inet bloom_next", g.ruleset()); err != nil {
			return err
		}
	} else if err := g.legacy(ctx); err != nil {
		return err
	}
	g.ready = true
	return nil
}

// Stop at the first failure. A later Disconnect retries the remaining inverse
// operations instead of deleting foreign rules or flushing a shared chain.
func (g *router) disable() error {
	g.ready = false
	ctx, cancel := context.WithTimeout(context.Background(), 9*time.Second)
	defer cancel()
	for len(g.undo) > 0 {
		n := len(g.undo) - 1
		if err := g.remove(ctx, g.undo[n]); err != nil {
			return errRoute
		}
		g.undo = g.undo[:n]
	}
	if g.legacyDNS != nil {
		if err := g.legacyDNS.remove(); err != nil {
			return errRoute
		}
		g.legacyDNS = nil
	}
	g.info.ResetGuard = false
	if g.releaseHold != nil {
		g.releaseHold()
		g.releaseHold = nil
	}
	g.baseline = nil
	g.info.RouteError = false
	return nil
}

func (g *router) ruleset() string {
	return fmt.Sprintf(`create table inet bloom_next
table inet bloom_next {
 chain owner_%[6]s {
 }
 chain guard {
  type filter hook forward priority -152; policy accept;
  iifname "%[1]s" counter drop
 }
 chain local_dns {
  type filter hook input priority -152; policy accept;
  iifname "%[1]s" meta l4proto { tcp, udp } th dport 53 counter drop
  iifname != "%[1]s" ip daddr %[5]s meta l4proto { tcp, udp } th dport %[3]d counter drop
 }
 chain dns {
  type nat hook prerouting priority -101; policy accept;
  iifname "%[1]s" meta l4proto { tcp, udp } th dport 53 dnat ip to %[5]s:%[3]d
 }
 chain intercept {
  type filter hook prerouting priority -151; policy accept;
  iifname != "%[1]s" return
  meta nfproto != ipv4 return
  meta l4proto { tcp, udp } th dport 53 return
  fib daddr type local return
  ip daddr { 0.0.0.0/8, 127.0.0.0/8, 169.254.0.0/16, 224.0.0.0/4, 255.255.255.255 } return
  meta l4proto { tcp, udp } tproxy ip to 127.0.0.1:%[4]d meta mark set %[2]s accept
 }
}
`, g.info.LAN, fwMark, dnsPort, proxyPort, g.address, g.owner)
}
