package main

import (
	"context"
	"os"
	"strconv"
)

// Entware and older Linux routers may only have xtables. Use a private
// mangle chain; never flush built-in chains or overwrite another instance.
func (g *router) legacy(ctx context.Context) error {
	intf := " -i " + g.info.LAN
	base := "iptables -w 2 -t mangle "
	chain := "BLOOM_NEXT"
	if g.apply(ctx, base+"-N "+chain, base+"-X "+chain, "") != nil {
		return errRoute
	}
	add := func(rule string) error {
		return g.apply(ctx, base+"-A "+chain+rule, base+"-D "+chain+rule, "")
	}
	insert := func(exe, hook, rule string) error {
		args := hook + intf + " -m comment --comment bloom_next" + rule
		return g.apply(ctx, exe+"-I "+args, exe+"-D "+args, "")
	}
	protocols := []string{"tcp", "udp"}
	target := func(port int) string {
		return " -j TPROXY --on-ip 127.0.0.1 --on-port " + strconv.Itoa(port) + " --tproxy-mark " + fwMark + "/0xffffffff"
	}
	for _, proto := range protocols {
		if add(" -p "+proto+" --dport 53 -j RETURN") != nil {
			return errRoute
		}
	}
	if add(" -m addrtype --dst-type LOCAL -j RETURN") != nil {
		return errRoute
	}
	for _, network := range []string{"0.0.0.0/8", "127.0.0.0/8", "169.254.0.0/16", "224.0.0.0/4", "255.255.255.255/32"} {
		if add(" -d "+network+" -j RETURN") != nil {
			return errRoute
		}
	}
	for _, proto := range protocols {
		if add(" -p "+proto+target(proxyPort)) != nil {
			return errRoute
		}
	}
	executables := []string{"iptables -w 2 "}
	if _, err := os.Stat("/proc/net/if_inet6"); !os.IsNotExist(err) {
		executables = append(executables, "ip6tables -w 2 ")
	}
	for _, exe := range executables {
		if insert(exe, "FORWARD", " -j DROP") != nil {
			return errRoute
		}
		for _, proto := range protocols {
			rule := " -p " + proto + " --dport 53"
			if insert(exe, "INPUT", rule+" -j DROP") != nil {
				return errRoute
			}
		}
	}
	for _, proto := range protocols {
		args := "INPUT !" + intf + " -d " + g.address + " -p " + proto + " --dport " + strconv.Itoa(dnsPort) + " -m comment --comment bloom_next -j DROP"
		if g.apply(ctx, "iptables -w 2 -I "+args, "iptables -w 2 -D "+args, "") != nil {
			return errRoute
		}
		if insert("iptables -w 2 -t nat ", "PREROUTING", " -p "+proto+" --dport 53 -j DNAT --to-destination "+g.address+":"+strconv.Itoa(dnsPort)) != nil {
			return errRoute
		}
	}
	return insert(base, "PREROUTING", " -j "+chain)
}
