package main

import (
	"encoding/binary"
	"syscall"
)

// A second DNS drop in a normal table disappears in the very same flush.
// NFT_TABLE_F_OWNER ties these two hooks to a dedicated netlink socket.
// They cannot be flushed by a different socket and vanish on close, including
// process exit. The ordinary rules and policy routing also work on older kernels.
func holdLAN(lan, owner string) func() {
	if !ifName.MatchString(lan) || lan == "lo" || !guardID.MatchString(owner) {
		return nil
	}
	fd, err := syscall.Socket(syscall.AF_NETLINK, syscall.SOCK_RAW|syscall.SOCK_CLOEXEC, syscall.NETLINK_NETFILTER)
	if err != nil {
		return nil
	}
	release := func() { _ = syscall.Close(fd) }
	if !installHold(fd, lan, owner) {
		release()
		return nil
	}
	return release
}

// linux/netfilter/{nfnetlink,nf_tables}.h. Netlink headers are native endian,
// nftables numeric attributes are network endian (including on MIPS BE).
func nftNumber(kind uint16, n uint32) []byte {
	return netlinkAttr(kind, binary.BigEndian.AppendUint32(nil, n))
}
func nftName(kind uint16, name string) []byte      { return netlinkAttr(kind, []byte(name+"\x00")) }
func nftNest(kind uint16, fields ...[]byte) []byte { return netlinkAttr(kind|0x8000, fields...) }
func nftExpr(name string, fields ...[]byte) []byte {
	// NFTA_LIST_ELEM { NFTA_EXPR_NAME, NFTA_EXPR_DATA }
	return nftNest(1, nftName(1, name), nftNest(2, fields...))
}

func holdBatch(lan, owner string) ([]byte, uint32) {
	const (
		tables   = 10 // NFNL_SUBSYS_NFTABLES
		newTable = tables << 8
		newChain = newTable + 3
		newRule  = newTable + 6
		create   = syscall.NLM_F_CREATE | syscall.NLM_F_ACK
	)
	var data []byte
	var seq uint32
	send := func(kind, flags uint16, attrs ...[]byte) {
		header := make([]byte, 20) // nlmsghdr + nfgenmsg
		if kind < 256 {
			header[19] = tables
		} else {
			header[16] = 1 // NFPROTO_INET
			seq++
			binary.NativeEndian.PutUint32(header[8:], seq)
		}
		binary.NativeEndian.PutUint16(header[4:], kind)
		binary.NativeEndian.PutUint16(header[6:], syscall.NLM_F_REQUEST|flags)
		for _, attr := range attrs {
			header = append(header, attr...)
		}
		binary.NativeEndian.PutUint32(header, uint32(len(header)))
		data = append(data, header...)
	}
	table := nftName(1, "bloom_hold_"+owner)
	send(16, 0)                                                       // NFNL_MSG_BATCH_BEGIN
	send(newTable, create|syscall.NLM_F_EXCL, table, nftNumber(2, 2)) // NFT_TABLE_F_OWNER
	// Filter INPUT after DNAT. DNS already redirected to 19453 must pass.
	chain := func(name string, hook uint32) {
		prio := int32(-153)
		send(newChain, create|syscall.NLM_F_EXCL, table, nftName(3, name),
			nftNest(4, nftNumber(1, hook), nftNumber(2, uint32(prio))), nftName(7, "filter"))
	}
	chain("input", 1)
	chain("forward", 2)
	// Read into NFT_REG_1, compare for equality, then issue NF_DROP.
	meta := func(key uint32) []byte { return nftExpr("meta", nftNumber(1, 1), nftNumber(2, key)) }
	eq := func(value []byte) []byte {
		return nftExpr("cmp", nftNumber(1, 1), nftNumber(2, 0), nftNest(3, netlinkAttr(1, value)))
	}
	drop := nftExpr("immediate", nftNumber(1, 0), nftNest(2, nftNest(2, nftNumber(1, 0))))
	onLAN := eq([]byte(lan + "\x00"))
	send(newRule, create|syscall.NLM_F_APPEND, table, nftName(2, "forward"), nftNest(4, meta(6), onLAN, drop))
	for _, proto := range []byte{syscall.IPPROTO_TCP, syscall.IPPROTO_UDP} {
		// meta iifname, meta l4proto, two bytes at transport header offset 2.
		port := nftExpr("payload", nftNumber(1, 1), nftNumber(2, 2), nftNumber(3, 2), nftNumber(4, 2))
		send(newRule, create|syscall.NLM_F_APPEND, table, nftName(2, "input"), nftNest(4,
			meta(6), onLAN, meta(16), eq([]byte{proto}), port, eq([]byte{0, 53}), drop))
	}
	send(17, 0) // NFNL_MSG_BATCH_END
	return data, seq
}

func installHold(fd int, lan, owner string) bool {
	buf, count := holdBatch(lan, owner)
	return sendNetlink(fd, buf, count)
}
