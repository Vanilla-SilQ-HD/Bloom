//go:build !linux

package main

import "os/exec"

func prepareChild(cmd *exec.Cmd) {}
