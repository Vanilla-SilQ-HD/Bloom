package main

import (
	"os"
	"strconv"
	"strings"
)

// Read the kernel's IPv4 main table without sending traffic, doing a DNS
// lookup or spawning a process every second. Never include the LAN table.
func defaultWAN(routes, lan string, address func(string) string) string {
	best := ""
	var metric uint64
	for _, line := range strings.Split(routes, "\n") {
		f := strings.Fields(line)
		if len(f) < 8 || f[0] == lan || f[0] == "lo" || f[1] != "00000000" || f[7] != "00000000" {
			continue
		}
		flags, err := strconv.ParseUint(f[3], 16, 32)
		if err != nil || flags&1 == 0 || flags&0x200 != 0 {
			continue
		}
		value, err := strconv.ParseUint(f[6], 10, 32)
		if err != nil || best != "" && value > metric {
			continue
		}
		src := address(f[0])
		if src == "" {
			continue
		}
		key := f[0] + "/" + f[2] + "/" + src
		if best == "" || value < metric || key < best {
			best, metric = key, value
		}
	}
	return best
}
func wanKey(lan string) (string, bool) {
	data, err := os.ReadFile("/proc/net/route")
	if err != nil {
		return "", false
	}
	return defaultWAN(string(data), lan, lanAddress), true
}

type wanWatch struct {
	current, candidate string
	down               bool
}

// A return to the same address after a link outage can also strand UDP
// associations. Require two identical samples before restarting the engine.
func (w *wanWatch) changed(key string) bool {
	if key == "" {
		w.down = w.current != ""
		w.candidate = ""
		return false
	}
	if w.current == "" || key == w.current && !w.down {
		w.current = key
		w.candidate = ""
		return false
	}
	if key != w.candidate {
		w.candidate = key
		return false
	}
	*w = wanWatch{current: key}
	return true
}
