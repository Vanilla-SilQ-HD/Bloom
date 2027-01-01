package main

import (
	"bytes"
	"encoding/binary"
	"strings"
	"syscall"
)

// Older kernels can match the TCP/UDP destination port in the routing policy,
// even when they cannot keep an nftables table open across a ruleset flush.
// The route lookup follows DNAT, so only *untranslated* DNS hits these rules.
// They must precede the kernel's local lookup at priority zero.
const (
	dnsRuleOrigin = 197 // FRA_PROTOCOL, not the TCP/UDP number
	localLookup   = 'L'
	legacyLookup  = 'l' // OpenWrt 22.03 reports RTPROT_UNSPEC for the default rules.
	tcpDNS        = 'T'
	udpDNS        = 'U'
)

type policyDNS struct {
	families  []byte
	read      func(byte) (string, error)
	write     func(family, rule byte, add bool) error
	owned     map[byte]string
	lookup    map[byte]byte
	duplicate map[byte]string
}

func newDNSFence(lan string, ipv6 bool) dnsFence {
	families := []byte{syscall.AF_INET}
	if ipv6 {
		families = append(families, syscall.AF_INET6)
	}
	return &policyDNS{
		families: families,
		read:     func(f byte) (string, error) { return readDNSPolicy(f, lan) },
		write:    func(f, r byte, add bool) error { return writeDNSPolicy(f, lan, r, add) },
	}
}

// Require the standard kernel lookup, with no custom priority-zero rules.
// Never adopt even an identical rule on the first pass.
func (p *policyDNS) check() (bool, error) {
	first := p.owned == nil
	if first {
		p.lookup = make(map[byte]byte)
		for _, f := range p.families {
			s, err := p.read(f)
			if err != nil || len(s) != 1 || (s[0] != localLookup && s[0] != legacyLookup) {
				return false, errRoute
			}
			p.lookup[f] = s[0]
		}
		p.owned = make(map[byte]string)
		p.duplicate = make(map[byte]string)
	}
	changed := false
	for _, f := range p.families {
		if p.duplicate[f] != "" {
			if p.finishMove(f) != nil {
				return false, errRoute
			}
			changed = true
		}
		s, err := p.read(f)
		local := string(p.lookup[f])
		if err != nil || strings.Count(s, local) != 1 || strings.Trim(s, local+"TU") != "" || strings.Count(s, "T") > 1 || strings.Count(s, "U") > 1 {
			return false, errRoute
		}
		for _, r := range []byte{tcpDNS, udpDNS} {
			if strings.IndexByte(s, r) >= 0 {
				if strings.IndexByte(p.owned[f], r) < 0 {
					return false, errRoute
				}
				continue
			}
			if p.write(f, r, true) != nil {
				return false, errRoute
			}
			if strings.IndexByte(p.owned[f], r) < 0 {
				p.owned[f] += string(r)
			}
			s += string(r)
			changed = true
		}
		if !strings.HasSuffix(s, local) {
			// Equal priorities are appended. Verify both port selectors before
			// appending an identical local lookup, and BOTH lookups before removing
			// the first. Keep local delivery available throughout this change.
			if now, err := p.read(f); err != nil || now != s {
				return false, errRoute
			}
			if p.write(f, p.lookup[f], true) != nil {
				return false, errRoute
			}
			p.duplicate[f] = s + local
			if p.finishMove(f) != nil {
				return false, errRoute
			}
			changed = true
		}
	}
	return !first && changed, nil
}

// A failed read or lost ACK can interrupt the move. Never issue a second
// deletion unless the exact pair we installed is still present.
func (p *policyDNS) finishMove(f byte) error {
	pair := p.duplicate[f]
	if pair == "" {
		return nil
	}
	now, err := p.read(f)
	if err != nil {
		return errRoute
	}
	local := string(p.lookup[f])
	if now == pair {
		if p.write(f, p.lookup[f], false) != nil {
			return errRoute
		}
		now, err = p.read(f)
	}
	if err != nil || (now != "TU"+local && now != "UT"+local) {
		return errRoute
	}
	delete(p.duplicate, f)
	return nil
}

func (p *policyDNS) remove() error {
	for _, f := range p.families {
		if p.finishMove(f) != nil {
			return errRoute
		}
		for len(p.owned[f]) > 0 {
			s, err := p.read(f)
			if err != nil {
				return errRoute
			}
			r := p.owned[f][0]
			if strings.Count(s, string(r)) > 1 {
				return errRoute
			}
			if strings.IndexByte(s, r) >= 0 && p.write(f, r, false) != nil {
				return errRoute
			}
			p.owned[f] = p.owned[f][1:]
		}
	}
	return nil
}

// linux/fib_rules.h. Priority 0 is omitted from dumps. Refuse an unfamiliar
// selector or protocol instead of treating a custom rule as the default.
func dnsRuleKind(data []byte, family byte, lan string) (byte, error) {
	if len(data) < 12 || data[0] != family {
		return 0, errRoute
	}
	fields := map[uint16][]byte{}
	for b := data[12:]; len(b) > 0; {
		if len(b) < 4 {
			return 0, errRoute
		}
		size := int(binary.NativeEndian.Uint16(b))
		key := binary.NativeEndian.Uint16(b[2:])
		step := (size + 3) &^ 3
		if size < 4 || step > len(b) || fields[key] != nil {
			return 0, errRoute
		}
		fields[key] = b[4:size]
		b = b[step:]
	}
	word := func(b []byte, n uint32) bool { return len(b) == 4 && binary.NativeEndian.Uint32(b) == n }
	if pref, ok := fields[6]; ok {
		if len(pref) != 4 {
			return 0, errRoute
		}
		if !word(pref, 0) {
			return 0, nil
		}
		delete(fields, 6)
	}
	if !word(fields[15], uint32(data[4])) || !word(fields[14], ^uint32(0)) || !bytes.Equal(data[1:4], []byte{0, 0, 0}) || !bytes.Equal(data[5:7], []byte{0, 0}) || !word(data[8:12], 0) {
		return '?', nil
	}
	if data[4] == 255 && data[7] == 1 && len(fields) == 3 && len(fields[21]) == 1 {
		switch fields[21][0] {
		case syscall.RTPROT_KERNEL:
			return localLookup, nil
		case syscall.RTPROT_UNSPEC:
			return legacyLookup, nil
		}
		return '?', nil
	}
	if mask, ok := fields[29]; ok { // FRA_DPORT_MASK on newer kernels
		if !bytes.Equal(mask, []byte{255, 255}) {
			return '?', nil
		}
		delete(fields, 29)
	}
	if data[4] != 0 || data[7] != 6 || len(fields) != 6 || string(fields[3]) != lan+"\x00" || !bytes.Equal(fields[21], []byte{dnsRuleOrigin}) || !word(fields[24], 53<<16|53) || len(fields[22]) != 1 {
		return '?', nil
	}
	switch fields[22][0] {
	case syscall.IPPROTO_TCP:
		return tcpDNS, nil
	case syscall.IPPROTO_UDP:
		return udpDNS, nil
	}
	return '?', nil
}

func readDNSPolicy(family byte, lan string) (string, error) {
	raw, err := syscall.NetlinkRIB(syscall.RTM_GETRULE, int(family))
	if err != nil {
		return "", err
	}
	messages, err := syscall.ParseNetlinkMessage(raw)
	if err != nil {
		return "", err
	}
	var rules strings.Builder
	for _, m := range messages {
		if m.Header.Flags&0x10 != 0 {
			return "", errRoute
		} // NLM_F_DUMP_INTR
		if m.Header.Type == syscall.NLMSG_DONE {
			if len(m.Data) > 0 && (len(m.Data) < 4 || binary.NativeEndian.Uint32(m.Data) != 0) {
				return "", errRoute
			}
			return rules.String(), nil
		}
		if m.Header.Type != syscall.RTM_NEWRULE {
			return "", errRoute
		}
		r, err := dnsRuleKind(m.Data, family, lan)
		if err != nil {
			return "", err
		}
		if r != 0 {
			rules.WriteByte(r)
		}
	}
	return "", errRoute
}

func writeDNSPolicy(family byte, lan string, rule byte, add bool) error {
	if !ifName.MatchString(lan) || lan == "lo" {
		return errRoute
	}
	cmd, flags := uint16(syscall.RTM_DELRULE), uint16(syscall.NLM_F_REQUEST|syscall.NLM_F_ACK)
	if add {
		cmd = syscall.RTM_NEWRULE
		flags |= syscall.NLM_F_CREATE
	}
	buf := make([]byte, 28) // nlmsghdr + fib_rule_hdr
	buf[16] = family
	attr := func(k uint16, v []byte) { buf = append(buf, netlinkAttr(k, v)...) }
	attr(6, make([]byte, 4)) // FRA_PRIORITY = 0, including on deletion
	switch rule {
	case localLookup, legacyLookup:
		buf[20], buf[23] = 255, 1 // RT_TABLE_LOCAL, FR_ACT_TO_TBL
		proto := byte(syscall.RTPROT_KERNEL)
		if rule == legacyLookup {
			proto = syscall.RTPROT_UNSPEC
		}
		attr(21, []byte{proto})
	case tcpDNS, udpDNS:
		if add {
			flags |= syscall.NLM_F_EXCL
		}
		buf[23] = 6 // FR_ACT_BLACKHOLE
		proto := byte(syscall.IPPROTO_TCP)
		if rule == udpDNS {
			proto = syscall.IPPROTO_UDP
		}
		attr(3, []byte(lan+"\x00"))
		attr(21, []byte{dnsRuleOrigin})
		attr(22, []byte{proto})
		attr(24, binary.NativeEndian.AppendUint32(nil, 53<<16|53))
	default:
		return errRoute
	}
	binary.NativeEndian.PutUint32(buf, uint32(len(buf)))
	binary.NativeEndian.PutUint16(buf[4:], cmd)
	binary.NativeEndian.PutUint16(buf[6:], flags)
	binary.NativeEndian.PutUint32(buf[8:], 1)
	fd, err := syscall.Socket(syscall.AF_NETLINK, syscall.SOCK_RAW|syscall.SOCK_CLOEXEC, syscall.NETLINK_ROUTE)
	if err != nil {
		return err
	}
	defer syscall.Close(fd)
	if !sendNetlink(fd, buf, 1) {
		return errRoute
	}
	return nil
}
