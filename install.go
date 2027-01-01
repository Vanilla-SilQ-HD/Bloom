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

//go:embed router/early-entware
var entwareEarly string

type serviceConfig struct {
	Platform     string        `json:"platform"`
	Engine       string        `json:"xray"`
	Port         int           `json:"port"`
	Socks        int           `json:"socks"`
	LAN          string        `json:"lan"`
	DNS          string        `json:"dns"`
	Firewall     string        `json:"firewall"`
	Probe        string        `json:"probe"`
	Interval     time.Duration `json:"intervalNs"`
	SystemCA     bool          `json:"systemCA"`
	BinaryHash   string        `json:"binaryHash"`
	InitHash     string        `json:"initHash"`
	EngineHash   string        `json:"engineHash,omitempty"`
	EarlyHash    string        `json:"earlyHash,omitempty"`
	GuardID      string        `json:"guardID,omitempty"`
	AutoUpdate   bool          `json:"autoUpdate,omitempty"`
	zip          string
	noGuard      bool
	autoExplicit bool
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
func (l serviceLayout) earlyPath() string {
	return filepath.Join(filepath.Dir(l.init), "S00bloom-next-guard")
}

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
	// A missing managed binary can be restored using a pinned archive.
	// Never overwrite an unknown file or a modified engine.
	if !verifyEngine(l.dir, cfg) && !(cfg.Engine == l.managedPath() && missing(cfg.Engine)) {
		return false, errors.New("managed Xray failed its integrity check")
	}
	if cfg.EarlyHash != "" {
		if hash, e := fileDigest(l.earlyPath()); l.platform != "Entware" || e != nil || hash != cfg.EarlyHash {
			return false, errState
		}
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
	replace         bool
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
	cfg, err := loadService(l.dir)
	if err != nil {
		return err
	}
	if err := l.stop(); err != nil {
		return err
	}
	if err := guardFor(cfg).set(false); err != nil {
		return err
	}
	if l.platform == "OpenWrt" {
		if err := l.control("disable"); err != nil {
			return err
		}
	}
	paths := []string{l.init, l.bin, filepath.Join(l.dir, "service.json")}
	if cfg.EngineHash != "" && !missing(cfg.Engine) {
		paths = append(paths, cfg.Engine)
	}
	if cfg.EarlyHash != "" {
		paths = append(paths, l.earlyPath())
	}
	for _, path := range paths {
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
	if remove && !existing {
		return errors.New("no managed installation")
	}
	var previous *serviceConfig
	if existing {
		old, e := loadService(l.dir)
		if e != nil {
			return e
		}
		previous = &old
		if !cfg.autoExplicit {
			cfg.AutoUpdate = old.AutoUpdate
		}
		if old.GuardID != "" && (cfg.LAN != old.LAN || cfg.Firewall != old.Firewall || cfg.noGuard) && !remove {
			// A paused interface may still be protected by the earlier guard.
			return errors.New("disconnect and uninstall the previous LAN service before changing its guard, interface or firewall")
		}
	}
	cfg.GuardID = ""
	cfg.EarlyHash = ""
	if cfg.LAN != "" && !cfg.noGuard {
		if previous != nil {
			cfg.GuardID = previous.GuardID
		}
		if cfg.GuardID == "" {
			cfg.GuardID = guardToken()
		}
		if l.platform == "Entware" && !missing(l.earlyPath()) && (previous == nil || previous.EarlyHash == "") {
			return errors.New("refusing to overwrite an unmanaged early service")
		}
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
		if remove {
			return nil
		}
		_, e := l.configureEngine(&cfg, previous, true)
		return e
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
	if existing {
		current, e := loadService(l.dir)
		if e != nil || current != *previous {
			return errState
		}
	}
	if remove {
		return l.remove(false)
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
			f.replace = existing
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
	if cfg.GuardID != "" && l.platform == "Entware" {
		if err = add(l.earlyPath(), 0755, strings.NewReader(entwareEarly)); err != nil {
			return err
		}
		f := files[len(files)-1]
		f.replace = existing && previous.EarlyHash != ""
		if cfg.EarlyHash, err = fileDigest(f.temp); err != nil {
			return err
		}
	}
	newEngine, err := l.configureEngine(&cfg, previous, false)
	if err != nil {
		return err
	}
	if newEngine != nil {
		newEngine.replace = existing && previous.EngineHash != "" && !missing(newEngine.path)
		files = append(files, newEngine)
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
		if err = f.put(f.replace); err != nil {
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
	if existing && previous.EngineHash != "" && cfg.EngineHash == "" && verifyEngine(l.dir, *previous) {
		_ = os.Remove(previous.Engine)
	}
	if existing && l.platform == "OpenWrt" {
		// 0.3.0 previews before the early guard used START=99.
		path := "/etc/rc.d/S99bloom-next"
		if target, e := os.Readlink(path); e == nil && target == "../init.d/bloom-next" {
			_ = os.Remove(path)
		}
	}
	fmt.Printf("Dashboard http://%s/ · access key in %s/access.key\n", local(cfg.Port), l.dir)
	return nil
}
