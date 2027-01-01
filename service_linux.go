package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
)

func lockState(dir string) (func(), error) {
	if !filepath.IsAbs(dir) || privatePath(dir, true) != nil {
		return nil, errState
	}
	lock, err := os.Open(dir)
	if err != nil {
		return nil, errState
	}
	if syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		lock.Close()
		return nil, errState
	}
	return func() { lock.Close() }, nil
}

func serviceFiles(dir, key string) (func(), error) {
	unlock, err := lockState(dir)
	if err != nil {
		return nil, err
	}
	write := func(name, value string) error {
		f, e := os.CreateTemp(dir, ".service-*")
		if e != nil {
			return errState
		}
		defer os.Remove(f.Name())
		_, e = f.WriteString(value + "\n")
		if f.Close() != nil || e != nil {
			return errState
		}
		return os.Rename(f.Name(), filepath.Join(dir, name))
	}
	clear := func() {
		os.Remove(filepath.Join(dir, "service.pid"))
		os.Remove(filepath.Join(dir, "access.key"))
		unlock()
	}
	if write("access.key", key) != nil || write("service.pid", strconv.Itoa(os.Getpid())) != nil {
		clear()
		return nil, errState
	}
	return clear, nil
}

func independentProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}
