package main

import (
	"encoding/binary"
	"syscall"
)

func netlinkAttr(kind uint16, data ...[]byte) []byte {
	buf := make([]byte, 4)
	for _, field := range data {
		buf = append(buf, field...)
	}
	binary.NativeEndian.PutUint16(buf, uint16(len(buf)))
	binary.NativeEndian.PutUint16(buf[2:], kind)
	for len(buf)%4 != 0 {
		buf = append(buf, 0)
	}
	return buf
}

func sendNetlink(fd int, buf []byte, count uint32) bool {
	peer := &syscall.SockaddrNetlink{Family: syscall.AF_NETLINK}
	timeout := syscall.Timeval{Sec: 1}
	if syscall.SetsockoptTimeval(fd, syscall.SOL_SOCKET, syscall.SO_RCVTIMEO, &timeout) != nil ||
		syscall.Bind(fd, peer) != nil || syscall.Sendto(fd, buf, 0, peer) != nil {
		return false
	}
	// Require an ACK from the kernel for every operation in the transaction.
	reply := make([]byte, 8192)
	for next := uint32(1); next <= count; {
		n, source, err := syscall.Recvfrom(fd, reply, 0)
		from, ok := source.(*syscall.SockaddrNetlink)
		if err != nil || !ok || from.Pid != 0 || n == 0 {
			return false
		}
		messages, err := syscall.ParseNetlinkMessage(reply[:n])
		if err != nil || len(messages) == 0 {
			return false
		}
		for _, m := range messages {
			if m.Header.Type != syscall.NLMSG_ERROR || m.Header.Seq != next || len(m.Data) < 4 || binary.NativeEndian.Uint32(m.Data) != 0 {
				return false
			}
			next++
		}
	}
	return true
}
