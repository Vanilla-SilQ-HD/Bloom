package main

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

//go:embed router/openwrt
var openwrtInit string

//go:embed router/entware
var entwareInit string

type serviceConfig struct {
	Platform   string        `json:"platform"`
	Engine     string        `json:"xray"`
	Port       int           `json:"port"`
	Socks      int           `json:"socks"`
	LAN        string        `json:"lan"`
	DNS        string        `json:"dns"`
	Firewall   string        `json:"firewall"`
	Probe      string        `json:"probe"`
	Interval   time.Duration `json:"intervalNs"`
	SystemCA   bool          `json:"systemCA"`
	BinaryHash string        `json:"binaryHash"`
	InitHash   string        `json:"initHash"`
}

type serviceLayout struct{ platform, bin, init, dir, script string }

func detectService() (serviceLayout, error) {
	if runtime.GOOS == "linux" {
		if _, e := os.Stat("/etc/openwrt_release"); e == nil {
			if _, e = os.Stat("/etc/rc.common"); e == nil {
				return serviceLayout{"OpenWrt", "/usr/bin/bloom-next", "/etc/init.d/bloom-next", "/etc/bloom-next", openwrtInit}, nil
			}
		} else if info, e := os.Stat("/opt/bin/opkg"); e == nil && info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0 {
			return serviceLayout{"Entware", "/opt/sbin/bloom-next", "/opt/etc/init.d/S99bloom-next", "/opt/etc/bloom-next", entwareInit}, nil
		}
	}
	return serviceLayout{}, errors.New("expected OpenWrt or Entware")
}

func loadService(dir string) (serviceConfig, error) {
	var cfg serviceConfig
	file := filepath.Join(dir, "service.json")
	if !filepath.IsAbs(dir) || privatePath(dir, true) != nil || privatePath(file, false) != nil || readJSONFile(file, &cfg, false) != nil {
		return cfg, errState
	}
	return cfg, nil
}

func fileDigest(path string) (string, error) {
	info, e := os.Lstat(path)
	if e != nil || !info.Mode().IsRegular() {
		return "", errState
	}
	f, e := os.Open(path)
	if e != nil {
		return "", errState
	}
	defer f.Close()
	h := sha256.New()
	if _, e = io.Copy(h, f); e != nil {
		return "", errState
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

func missing(path string) bool { _, err := os.Lstat(path); return os.IsNotExist(err) }
func (l serviceLayout) owned() (bool, error) {
	if missing(l.bin) && missing(l.init) && missing(filepath.Join(l.dir, "service.json")) {
		return false, nil
	}
	cfg, err := loadService(l.dir)
	b, be := fileDigest(l.bin)
	i, ie := fileDigest(l.init)
	if err != nil || cfg.Platform != l.platform || be != nil || ie != nil || cfg.BinaryHash != b || cfg.InitHash != i {
		return false, errors.New("existing files do not match a Bloom next installation")
	}
	return true, nil
}

func (l serviceLayout) control(action string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 36*time.Second)
	defer cancel()
	if err := exec.CommandContext(ctx, l.init, action).Run(); err != nil {
		return errors.New("service action failed: " + action)
	}
	return nil
}

func (l serviceLayout) running() bool {
	b, err := os.ReadFile(filepath.Join(l.dir, "service.pid"))
	if err != nil {
		return false
	}
	pid := strings.TrimSpace(string(b))
	if pid == "" || strings.Trim(pid, "0123456789") != "" {
		return false
	}
	target, err := os.Stat("/proc/" + pid + "/exe")
	binary, e := os.Stat(l.bin)
	return err == nil && e == nil && os.SameFile(target, binary)
}

func (l serviceLayout) stop() error {
	if err := l.control("stop"); err != nil && l.running() {
		return err
	}
	for i := 0; i < 130 && l.running(); i++ {
		time.Sleep(250 * time.Millisecond)
	}
	if l.running() {
		return errors.New("service did not stop")
	}
	return nil
}
func (l serviceLayout) start(port int) error {
	if err := l.control("start"); err != nil {
		return err
	}
	for i := 0; i < 48; i++ {
		if l.running() && privatePath(filepath.Join(l.dir, "access.key"), false) == nil {
			c, err := net.DialTimeout("tcp4", local(port), 250*time.Millisecond)
			if err == nil {
				c.Close()
				return nil
			}
		}
		time.Sleep(250 * time.Millisecond)
	}
	return errors.New("local dashboard did not start")
}

type stagedFile struct {
	path, temp, old string
	placed          bool
}

func stageFile(path string, mode os.FileMode, src io.Reader) (*stagedFile, error) {
	f, err := os.CreateTemp(filepath.Dir(path), ".bloom-next-*")
	if err != nil {
		return nil, err
	}
	_, err = io.Copy(f, src)
	if err == nil {
		err = f.Chmod(mode)
	}
	if err == nil {
		err = f.Sync()
	}
	if f.Close() != nil || err != nil {
		os.Remove(f.Name())
		return nil, errors.New("cannot stage service files")
	}
	return &stagedFile{path: path, temp: f.Name()}, nil
}

func (s *stagedFile) put(upgrade bool) error {
	if upgrade {
		backup := s.temp + ".prev"
		if !missing(backup) || os.Rename(s.path, backup) != nil {
			return errState
		}
		s.old = backup
	}
	if !missing(s.path) || os.Rename(s.temp, s.path) != nil {
		return errState
	}
	s.placed = true
	return nil
}
func (s *stagedFile) undo() bool {
	if s.placed && os.Remove(s.path) != nil {
		return false
	}
	return s.old == "" || os.Rename(s.old, s.path) == nil
}

func (l serviceLayout) remove(preview bool) error {
	if preview {
		return nil
	}
	if err := l.stop(); err != nil {
		return err
	}
	if l.platform == "OpenWrt" {
		if err := l.control("disable"); err != nil {
			return err
		}
	}
	for _, path := range []string{l.init, l.bin, filepath.Join(l.dir, "service.json")} {
		if err := os.Remove(path); err != nil {
			return err
		}
	}
	fmt.Println("Bloom next removed. The catalog was kept in", l.dir)
	return nil
}

func (l serviceLayout) provision(cfg serviceConfig, remove, preview bool) error {
	if !preview && os.Geteuid() != 0 {
		return errors.New("root is required for router installation")
	}
	existing, err := l.owned()
	if err != nil {
		return err
	}
	if !missing(l.dir) && privatePath(l.dir, true) != nil {
		return errState
	}
	fmt.Printf("%s · %s · %s · state %s · dry-run=%t\n", l.platform, l.bin, l.init, l.dir, preview)
	if remove {
		if !existing {
			return errors.New("no managed installation")
		}
		return l.remove(preview)
	}
	if cfg.Engine == "" || cfg.Engine == l.bin {
		return errors.New("supply a separate -xray executable")
	}
	if info, err := os.Stat(cfg.Engine); err != nil || info.Mode().Perm()&0111 == 0 {
		return errors.New("Xray is not executable")
	}
	if cfg.LAN != "" {
		old, _ := filepath.Glob("/etc/rc.d/S[0-9][0-9]bloom")
		if len(old) > 0 || !missing("/opt/etc/init.d/S99bloom") || !missing("/var/run/bloom.pid") {
			return errors.New("disable the old router service before installing LAN mode")
		}
		for _, tool := range []string{"ip", cfg.Firewall} {
			if _, e := exec.LookPath(tool); e != nil {
				return errors.New("missing " + tool)
			}
		}
		if cfg.Firewall == "iptables" && !missing("/proc/net/if_inet6") {
			if _, e := exec.LookPath("ip6tables"); e != nil {
				return errors.New("missing ip6tables")
			}
		}
	}
	if preview {
		return nil
	}
	if os.MkdirAll(l.dir, 0700) != nil || privatePath(l.dir, true) != nil {
		return errState
	}
	lock, err := os.OpenFile(filepath.Join(l.dir, ".installing"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return errors.New("another installation may be in progress")
	}
	lock.Close()
	defer os.Remove(lock.Name())
	if present, e := l.owned(); e != nil || existing != present {
		return errState
	}
	source, err := os.Executable()
	if err != nil {
		return err
	}
	binary, err := os.Open(source)
	if err != nil {
		return err
	}
	defer binary.Close()
	var files []*stagedFile
	defer func() {
		for _, f := range files {
			_ = os.Remove(f.temp)
		}
	}()
	add := func(path string, mode os.FileMode, in io.Reader) error {
		f, e := stageFile(path, mode, in)
		if e == nil {
			files = append(files, f)
		}
		return e
	}
	if err = add(l.bin, 0755, binary); err != nil {
		return err
	}
	if err = add(l.init, 0755, strings.NewReader(l.script)); err != nil {
		return err
	}
	cfg.Platform = l.platform
	if cfg.BinaryHash, err = fileDigest(files[0].temp); err != nil {
		return err
	}
	if cfg.InitHash, err = fileDigest(files[1].temp); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	if err = add(filepath.Join(l.dir, "service.json"), 0600, strings.NewReader(string(raw)+"\n")); err != nil {
		return err
	}

	wasRunning := existing && l.running()
	if existing {
		if err = l.stop(); err != nil {
			return err
		}
	}
	started := false
	for _, f := range files {
		if err = f.put(existing); err != nil {
			break
		}
	}
	if err == nil {
		started = true
		err = l.start(cfg.Port)
		if err == nil && l.platform == "OpenWrt" {
			err = l.control("enable")
		}
	}
	if err != nil {
		restored := true
		if started {
			if l.stop() != nil {
				return errors.New("could not stop incomplete service; inspect the staged backup files")
			}
			if !existing && l.platform == "OpenWrt" {
				_ = l.control("disable")
			}
		}
		for i := len(files) - 1; i >= 0; i-- {
			if !files[i].undo() {
				restored = false
			}
		}
		if !restored || wasRunning && l.control("start") != nil {
			return errors.New("rollback incomplete; inspect the previous service files")
		}
		return fmt.Errorf("installation rolled back: %w", err)
	}
	for _, f := range files {
		if f.old != "" {
			_ = os.Remove(f.old)
		}
	}
	fmt.Printf("Dashboard http://%s/ · access key in %s/access.key\n", local(cfg.Port), l.dir)
	return nil
}
