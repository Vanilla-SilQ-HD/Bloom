//go:build !linux

package main

import (
	"os"
	"os/exec"
)

// Windows state paths inherit the chosen directory's access control list.
func ownedByService(info os.FileInfo) bool { return true }

func prepareChild(cmd *exec.Cmd) {}

func serviceFiles(dir, key string) (func(), error) { return nil, errState }
func lockState(dir string) (func(), error)         { return nil, errState }
func independentProcess(cmd *exec.Cmd)             {}
