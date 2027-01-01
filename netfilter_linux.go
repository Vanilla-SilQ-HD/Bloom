package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"syscall"
)

// A notification is only a wakeup. Always read back the actual rules before
// making a change. Some router kernels have no notification support.
func netfilterEvents(ctx context.Context) <-chan struct{} {
	const nftables = 7 // NFNLGRP_NFTABLES, linux/netfilter/nfnetlink.h
	fd, err := syscall.Socket(syscall.AF_NETLINK, syscall.SOCK_RAW|syscall.SOCK_NONBLOCK|syscall.SOCK_CLOEXEC, syscall.NETLINK_NETFILTER)
	if err != nil {
		return nil
	}
	if err = syscall.Bind(fd, &syscall.SockaddrNetlink{Family: syscall.AF_NETLINK, Groups: 1 << (nftables - 1)}); err != nil {
		syscall.Close(fd)
		return nil
	}
	f := os.NewFile(uintptr(fd), "netfilter")
	wake := make(chan struct{}, 1)
	go func() {
		stop := context.AfterFunc(ctx, func() { f.Close() })
		defer stop()
		defer f.Close()
		buf := make([]byte, 16384)
		for {
			n, err := f.Read(buf)
			if err != nil && !errors.Is(err, syscall.ENOBUFS) {
				return
			}
			if n > 0 && n < len(buf) && !bytes.Contains(buf[:n], []byte("bloom_next")) && !bytes.Contains(buf[:n], []byte("bloom_boot_")) {
				continue
			}
			select {
			case wake <- struct{}{}:
			default:
			}
		}
	}()
	return wake
}
