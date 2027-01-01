package main

import (
	"encoding/binary"
	"strings"
	"syscall"
	"testing"
)

type policyFixture struct {
	rules  map[byte]string
	writes int
	fail   int
}

func (x *policyFixture) guard(t *testing.T) *policyDNS {
	return &policyDNS{families: []byte{2, 10}, read: func(f byte) (string, error) { return x.rules[f], nil },
		write: func(f, r byte, add bool) error {
			x.writes++
			if x.writes == x.fail {
				return errRoute
			}
			s := x.rules[f]
			if add {
				s += string(r)
			} else {
				if strings.IndexByte(s, r) < 0 {
					t.Fatal("removed a missing rule")
				}
				s = strings.Replace(s, string(r), "", 1)
			}
			if !strings.ContainsAny(s, "Ll") {
				t.Fatal("lost the system lookup")
			}
			x.rules[f] = s
			return nil
		}}
}

func TestDNSPolicyFallback(t *testing.T) {
	for fail := 0; fail <= 8; fail++ {
		x := policyFixture{rules: map[byte]string{2: "l", 10: "L"}, fail: fail}
		p := x.guard(t)
		if changed, err := p.check(); changed || (err == nil) != (fail == 0) {
			t.Fatalf("failure at write %d", fail)
		}
		if fail == 0 {
			if x.rules[2] != "TUl" || x.rules[10] != "TUL" {
				t.Fatal(x.rules)
			}
			x.rules[2] = "Ul"
			if ok, err := p.check(); !ok || err != nil || x.rules[2] != "UTl" {
				t.Fatal("lost UDP or local rule", x.rules)
			}
			if ok, err := p.check(); ok || err != nil {
				t.Fatal("unnecessary repair")
			}
		}
		if p.remove() != nil || x.rules[2] != "l" || x.rules[10] != "L" || p.remove() != nil {
			t.Fatal("rollback", fail, x.rules)
		}
	}
}

func TestDNSPolicyConflicts(t *testing.T) {
	for _, s := range []string{"", "?", "TUL", "LL", "L?", "lL", "TL", "LUT"} {
		x := policyFixture{rules: map[byte]string{2: "L", 10: s}}
		p := x.guard(t)
		if _, err := p.check(); err == nil || p.remove() != nil || x.writes != 0 {
			t.Fatal("modified an unfamiliar policy", s)
		}
	}
	x := policyFixture{rules: map[byte]string{2: "L", 10: "l"}}
	p := x.guard(t)
	if _, err := p.check(); err != nil {
		t.Fatal(err)
	}
	x.rules[2] = "TU?L"
	n := x.writes
	if _, err := p.check(); err == nil || x.writes != n {
		t.Fatal("unverified replacement")
	}
	if p.remove() != nil || x.rules[2] != "?L" || x.rules[10] != "l" {
		t.Fatal("removed a foreign rule", x.rules)
	}
}

func TestDNSPolicyInterruptedLookup(t *testing.T) {
	x := policyFixture{rules: map[byte]string{2: "L", 10: "L"}}
	p := x.guard(t)
	read := p.read
	p.read = func(f byte) (string, error) {
		if x.writes == 3 {
			return "", errRoute
		}
		return read(f)
	}
	if _, err := p.check(); err == nil || x.rules[2] != "LTUL" || x.writes != 3 {
		t.Fatal("removed system lookup without readback")
	}
	p.read = read
	if p.remove() != nil || x.rules[2] != "L" {
		t.Fatal("failed to unwind the duplicate", x.rules)
	}
}

func TestDNSRuleDecode(t *testing.T) {
	word := func(n uint32) []byte { return binary.NativeEndian.AppendUint32(nil, n) }
	local := []byte{2, 0, 0, 0, 255, 0, 0, 1, 0, 0, 0, 0}
	local = append(local, netlinkAttr(15, word(255))...)
	local = append(local, netlinkAttr(14, word(^uint32(0)))...)
	for _, tc := range []struct {
		origin byte
		want   byte
	}{{0, legacyLookup}, {syscall.RTPROT_KERNEL, localLookup}, {42, '?'}} {
		data := append(local, netlinkAttr(21, []byte{tc.origin})...)
		if kind, err := dnsRuleKind(data, 2, "lan0"); kind != tc.want || err != nil {
			t.Fatal(tc, kind, err)
		}
		if kind, _ := dnsRuleKind(append(data, netlinkAttr(10, word(44))...), 2, "lan0"); kind != '?' {
			t.Fatal("accepted a custom mark")
		}
	}
	if kind, _ := dnsRuleKind(local, 2, "lan0"); kind != '?' {
		t.Fatal("missing rule origin")
	}
	if _, err := dnsRuleKind(local[:len(local)-1], 2, "lan0"); err == nil {
		t.Fatal("short attribute")
	}
}
