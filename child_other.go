//go:build !linux

package main

import (
	"context"
	"os"
	"os/exec"
)

// Windows state paths inherit the chosen directory's access control list.
func ownedByService(info os.FileInfo) bool { return true }

func prepareChild(cmd *exec.Cmd) {}

func serviceFiles(dir, key string) (func(), error) { return nil, errState }
func lockState(dir string) (func(), error)         { return nil, errState }
func independentProcess(cmd *exec.Cmd)             {}

// newGateway rejects non-Linux platforms before any routing operations.
func newDNSFence(string, bool) dnsFence { return unavailableDNSFence{} }

type unavailableDNSFence struct{}

func (unavailableDNSFence) check() (bool, error)      { return false, errDNSFence }
func (unavailableDNSFence) remove() error             { return nil }
func holdLAN(string, string) func()                   { return nil }
func netfilterEvents(context.Context) <-chan struct{} { return nil }
