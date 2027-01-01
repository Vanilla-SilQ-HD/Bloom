package main

import (
	"context"
	"debug/buildinfo"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed VERSION
var embeddedVersion string

func version() string { return strings.TrimSpace(embeddedVersion) }

const repository = "Vanilla-SilQ-HD/Bloom"
const latestAPI = "https://api.github.com/repos/" + repository + "/releases/latest"

var stableTag = regexp.MustCompile(`^v(0|[1-9][0-9]{0,7})\.(0|[1-9][0-9]{0,7})\.(0|[1-9][0-9]{0,7})$`)
var releaseDigest = regexp.MustCompile(`^sha256:[a-f0-9]{64}$`)
var errUpdate = errors.New("the stable Bloom release is missing a verified native asset or has an invalid version")
var errUnmanaged = errors.New("updates require an intact Bloom next router installation")

func numericTag(tag string) ([3]int, bool) {
	var v [3]int
	match := stableTag.FindStringSubmatch(tag)
	if match == nil {
		return v, false
	}
	for i, s := range match[1:] {
		v[i], _ = strconv.Atoi(s)
	}
	return v, true
}

func newer(tag, current string) bool {
	next, ok := numericTag(tag)
	core, _, preview := strings.Cut(current, "-")
	running, valid := numericTag("v" + core)
	// Legacy releases have a different layout and installer.
	if !valid || !ok || next[0] == 0 && next[1] < 3 {
		return false
	}
	for i, n := range next {
		if n != running[i] {
			return n > running[i]
		}
	}
	return preview
}

type release struct {
	Tag        string `json:"tag_name"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
	Assets     []struct {
		Name   string `json:"name"`
		URL    string `json:"browser_download_url"`
		Digest string `json:"digest"`
		State  string `json:"state"`
		Size   int64  `json:"size"`
	} `json:"assets"`
}
type updateOffer struct {
	tag  string
	file artifact
}

func releaseBase(tag string) string {
	return "https://github.com/" + repository + "/releases/download/" + tag + "/"
}

func assetName(goos, arch string) string {
	if goos == "windows" && arch == "amd64" {
		return "bloom-next-windows-x86_64.exe"
	}
	suffix := map[string]string{"amd64": "x86_64", "arm64": "aarch64", "arm": "armv7", "mipsle": "mipsel", "mips": "mips", "riscv64": "riscv64"}[arch]
	if goos != "linux" || suffix == "" {
		return ""
	}
	return "bloom-next-linux-" + suffix
}

func (r release) offer(current, name string) (updateOffer, error) {
	var offer updateOffer
	if _, valid := numericTag(r.Tag); !valid || r.Draft || r.Prerelease || name == "" {
		return offer, errUpdate
	}
	if !newer(r.Tag, current) {
		return offer, nil
	}
	for _, a := range r.Assets {
		if a.Name != name {
			continue
		}
		if offer.tag != "" || a.URL != releaseBase(r.Tag)+name || a.Size <= 0 || a.Size > 48<<20 || !releaseDigest.MatchString(a.Digest) || a.State != "uploaded" {
			return updateOffer{}, errUpdate
		}
		offer = updateOffer{r.Tag, artifact{name, a.Size, strings.TrimPrefix(a.Digest, "sha256:")}}
	}
	if offer.tag == "" {
		return offer, errUpdate
	}
	return offer, nil
}

func checkRelease(ctx context.Context) (updateOffer, error) {
	ctx, cancel := context.WithTimeout(ctx, 18*time.Second)
	defer cancel()
	response, err := getRelease(ctx, latestAPI)
	if err != nil {
		return updateOffer{}, err
	}
	defer response.Body.Close()
	data, e := io.ReadAll(io.LimitReader(response.Body, 2<<20+1))
	var r release
	if e != nil || len(data) > 2<<20 || json.Unmarshal(data, &r) != nil {
		return updateOffer{}, errUpdate
	}
	return r.offer(version(), assetName(runtime.GOOS, runtime.GOARCH))
}

func isNativeApp(path string) bool {
	info, e := buildinfo.ReadFile(path)
	if e != nil || info.Path != "github.com/"+repository {
		return false
	}
	var arch, goos string
	for _, s := range info.Settings {
		if s.Key == "GOOS" {
			goos = s.Value
		}
		if s.Key == "GOARCH" {
			arch = s.Value
		}
	}
	return arch == runtime.GOARCH && goos == runtime.GOOS
}

func managedService() (serviceLayout, serviceConfig, error) {
	l, err := detectService()
	if err != nil || os.Geteuid() != 0 {
		return l, serviceConfig{}, errUnmanaged
	}
	if ok, e := l.owned(); e != nil || !ok {
		return l, serviceConfig{}, errUnmanaged
	}
	cfg, err := loadService(l.dir)
	return l, cfg, err
}

// Invoked from the verified new binary, so that its own embedded init scripts
// and its rollback implementation are used. Keep all existing settings.
func upgradeService() error {
	layout, cfg, err := managedService()
	if err != nil {
		return err
	}
	cfg.noGuard = cfg.GuardID == ""
	return layout.provision(cfg, false, false)
}

func applyRelease(ctx context.Context, l serviceLayout, offer updateOffer, requireAuto bool) error {
	if !newer(offer.tag, version()) || offer.file.name != assetName(runtime.GOOS, runtime.GOARCH) {
		return errUpdate
	}
	name, err := offer.file.download(ctx, releaseBase(offer.tag), l.dir)
	if err != nil {
		return err
	}
	defer os.Remove(name)
	if !isNativeApp(name) || os.Chmod(name, 0700) != nil {
		return errUpdate
	}
	verify, stop := context.WithTimeout(ctx, 12*time.Second)
	defer stop()
	output, e := exec.CommandContext(verify, name, "-version").Output()
	if e != nil || strings.TrimSpace(string(output)) != offer.tag[1:] {
		return errUpdate
	}
	// Re-check the installed version and consent after downloading. The service
	// may have been updated manually while a request was outstanding.
	layout, cfg, e := managedService()
	if e != nil || layout.dir != l.dir || requireAuto && !cfg.AutoUpdate {
		return errUnmanaged
	}
	current, e := exec.CommandContext(verify, l.bin, "-version").Output()
	if e != nil || !newer(offer.tag, strings.TrimSpace(string(current))) {
		return errUpdate
	}
	if err = exec.Command(name, "-upgrade-service").Run(); err != nil {
		return errors.New("upgrade failed; verify the service and rollback status")
	}
	return nil
}

func runUpdate(check bool, expected string, auto bool) error {
	var l serviceLayout
	if !check {
		layout, cfg, err := managedService()
		if err != nil || auto && !cfg.AutoUpdate {
			return errUnmanaged
		}
		l = layout
	}
	ctx := context.Background()
	offer, e := checkRelease(ctx)
	if e != nil {
		return e
	}
	if expected != "" && expected != offer.tag+"@"+offer.file.digest {
		return errUpdate
	}
	if offer.tag == "" {
		fmt.Println("Bloom", version(), "· no newer compatible stable release")
		return nil
	}
	fmt.Println("Bloom", version(), "→", offer.tag, offer.file.name)
	if check {
		return nil
	}
	return applyRelease(ctx, l, offer, auto)
}

type updateStatus struct {
	Managed   bool   `json:"managed"`
	Auto      bool   `json:"auto"`
	State     string `json:"state,omitempty"`
	Available string `json:"available,omitempty"`
	Checked   int64  `json:"checked,omitempty"`
}
type updater struct {
	mu     sync.Mutex
	layout serviceLayout
	status updateStatus
	offer  updateOffer
	check  func(context.Context) (updateOffer, error)
}

func (u *updater) state() updateStatus {
	if u == nil {
		return updateStatus{}
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.status
}

func newUpdater(dir string, cfg serviceConfig) *updater {
	u := &updater{check: checkRelease}
	if l, e := detectService(); e == nil && dir == l.dir && cfg.Platform == l.platform && l.running() {
		u.layout = l
		u.status.Managed = true
		u.status.Auto = cfg.AutoUpdate
	}
	return u
}

func (u *updater) enable(on bool) string {
	u.mu.Lock()
	defer u.mu.Unlock()
	if !u.status.Managed || u.status.State == "installing" {
		return "update_unavailable"
	}
	dir := u.layout.dir
	lock, err := os.OpenFile(filepath.Join(dir, ".installing"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return "update_busy"
	}
	lock.Close()
	defer os.Remove(lock.Name())
	cfg, err := loadService(dir)
	if err != nil {
		return "storage_failed"
	}
	cfg.AutoUpdate = on
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return "storage_failed"
	}
	path := filepath.Join(dir, "service.json")
	f, err := stageFile(path, 0600, strings.NewReader(string(raw)+"\n"))
	if err != nil {
		return "storage_failed"
	}
	defer os.Remove(f.temp)
	if os.Rename(f.temp, path) != nil {
		return "storage_failed"
	}
	u.status.Auto = on
	return ""
}

func (u *updater) refresh(ctx context.Context, auto bool) string {
	u.mu.Lock()
	if u.status.State == "installing" || u.status.State == "checking" {
		u.mu.Unlock()
		return "update_busy"
	}
	if auto && !u.status.Auto {
		u.mu.Unlock()
		return ""
	}
	u.status.State = "checking"
	u.status.Available = ""
	u.offer = updateOffer{}
	u.mu.Unlock()
	offer, e := u.check(ctx)
	u.mu.Lock()
	defer u.mu.Unlock()
	u.status.Checked = time.Now().Unix()
	if e != nil {
		u.status.State = "failed"
		return "update_failed"
	}
	u.status.State = "current"
	u.offer = offer
	if offer.tag != "" {
		u.status.State = "available"
		u.status.Available = offer.tag
		if auto && u.status.Auto && ctx.Err() == nil {
			return u.startLocked(offer.tag, true)
		}
	}
	return ""
}

func (u *updater) install(tag string) string {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.startLocked(tag, false)
}

func (u *updater) startLocked(tag string, auto bool) string {
	if !u.status.Managed || u.status.State != "available" || u.offer.tag != tag || !newer(tag, version()) {
		return "update_unavailable"
	}
	args := []string{"-update", "-expected", tag + "@" + u.offer.file.digest}
	if auto {
		args = append(args, "-automatic")
	}
	// Do not let the init system's stop signal for the old dashboard abort
	// the installer halfway through its transaction.
	cmd := exec.Command(u.layout.bin, args...)
	independentProcess(cmd)
	if cmd.Start() != nil {
		u.status.State = "failed"
		return "update_failed"
	}
	u.status.State = "installing"
	go func() {
		err := cmd.Wait()
		u.mu.Lock()
		defer u.mu.Unlock()
		if err != nil {
			u.status.State = "failed"
		} else {
			u.status.State = "current"
			u.status.Available = ""
		}
	}()
	return ""
}

func (u *updater) watch(ctx context.Context) {
	if !u.state().Managed {
		return
	}
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			s := u.state()
			if s.Auto && now.Sub(time.Unix(s.Checked, 0)) >= 24*time.Hour {
				u.refresh(ctx, true)
			}
		}
	}
}
