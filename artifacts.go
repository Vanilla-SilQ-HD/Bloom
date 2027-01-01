package main

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const xrayVersion = "26.12.31"
const autoEngine = "auto"

type artifact struct {
	name   string
	size   int64
	digest string
}
type engineBuild struct {
	archive        artifact
	executableHash string
}

// Fixed release archives and the exact executable inside each one. No checksum
// is fetched at installation time. Never extract paths supplied by the ZIP.
var engineBuilds = map[string]engineBuild{
	"amd64":   {artifact{"Xray-linux-64.zip", 17227484, "0bbcb82064445b3bac014f36769a5edb0450572648663980b37348c4ecd2b6dd"}, "ef3092f3fd22a027102a4bada7119a5e4741f8eccc3f182be44d30490cb8d956"},
	"arm64":   {artifact{"Xray-linux-arm64-v8a.zip", 15645047, "4ec39fc76592cc756f213157852600e2b973721367f84cae63015ddffa8b3b03"}, "baa3c10832fd2c53b7a0c113c7130c3db373b7b1b9804bef9f82159cd9e76673"},
	"arm":     {artifact{"Xray-linux-arm32-v7a.zip", 16415909, "b912e3b77a1bced1ed2f5657cd6061eb6982d92ad2ec45cb35abc05b04d42fc5"}, "fe0452bc7a5a4d1c9066a8bbb21bca3a2e4f391b39eb16d3e80ca9153888cca4"},
	"mipsle":  {artifact{"Xray-linux-mips32le.zip", 25568766, "3067cb598e0112ee14f43ca8a46a503c4c917accacd5761699a1c9adfae09787"}, "9c0adb514dc013b60c455238573b67ce9f073573192b97b214bad88c17f496f4"},
	"mips":    {artifact{"Xray-linux-mips32.zip", 25713389, "f589579bc8bc38870a90c4ae0a000210c3edfb1d841250abdd47e9c137766458"}, "360dbcc3e3afe7d80458dba6a56d6158e32cacd7007b1e2b91cf0f17c1430aee"},
	"riscv64": {artifact{"Xray-linux-riscv64.zip", 16376378, "f2eadc32e13f2dce2ae8d9010d4f7f61c65d988001703427d783c95f603340ac"}, "e83a55fe3dba68a2cd7c7408f061f3d833cf4fcce4889249ccca7616bad98254"},
}

var errArtifact = errors.New("could not verify the release file, size or SHA-256")
var errDownload = errors.New("GitHub download failed; check the network, system clock and CA certificates")

func trustedHost(u *url.URL) bool {
	if u == nil || u.Scheme != "https" || u.User != nil || u.Fragment != "" || u.Opaque != "" {
		return false
	}
	switch u.Host {
	case "github.com", "api.github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com":
		return true
	}
	return false
}

func getRelease(ctx context.Context, address string) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil || !trustedHost(request.URL) {
		return nil, errDownload
	}
	request.Header.Set("User-Agent", "Bloom-next/"+version())
	client := http.Client{
		Transport: &http.Transport{DisableCompression: true, DisableKeepAlives: true, ResponseHeaderTimeout: 25 * time.Second, TLSHandshakeTimeout: 15 * time.Second},
		Timeout:   3 * time.Minute,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > 4 || !trustedHost(req.URL) || via[0].URL.Host == "api.github.com" {
				return errDownload
			}
			return nil
		},
	}
	resp, err := client.Do(request)
	if err != nil {
		return nil, errDownload
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, errDownload
	}
	return resp, nil
}

func (a artifact) copyVerified(to io.Writer, from io.Reader) error {
	if a.size <= 0 || a.size > 48<<20 || len(a.digest) != 64 {
		return errArtifact
	}
	h := sha256.New()
	written, err := io.Copy(io.MultiWriter(to, h), io.LimitReader(from, a.size+1))
	if err != nil || written != a.size || hex.EncodeToString(h.Sum(nil)) != a.digest {
		return errArtifact
	}
	return nil
}

func (a artifact) download(ctx context.Context, base, dir string) (string, error) {
	r, err := getRelease(ctx, base+a.name)
	if err != nil {
		return "", err
	}
	defer r.Body.Close()
	if r.ContentLength >= 0 && r.ContentLength != a.size {
		return "", errArtifact
	}
	f, err := os.CreateTemp(dir, ".bloom-download-*")
	if err != nil {
		return "", err
	}
	err = a.copyVerified(f, r.Body)
	if f.Close() != nil || err != nil {
		os.Remove(f.Name())
		return "", errArtifact
	}
	return f.Name(), nil
}

func (b engineBuild) stage(ctx context.Context, archive, path string) (*stagedFile, error) {
	if archive == "" {
		name, err := b.archive.download(ctx, "https://github.com/XTLS/Xray-core/releases/download/v"+xrayVersion+"/", "")
		if err != nil {
			return nil, err
		}
		archive = name
		defer os.Remove(name)
	}
	f, err := os.Open(archive)
	if err != nil {
		return nil, errArtifact
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() != b.archive.size || b.archive.copyVerified(io.Discard, f) != nil {
		return nil, errArtifact
	}
	z, err := zip.NewReader(f, info.Size())
	if err != nil {
		return nil, errArtifact
	}
	var item *zip.File
	for _, entry := range z.File {
		if entry.Name != "xray" {
			continue
		}
		if item != nil || !entry.Mode().IsRegular() || entry.UncompressedSize64 == 0 || entry.UncompressedSize64 > 64<<20 {
			return nil, errArtifact
		}
		item = entry
	}
	if item == nil {
		return nil, errArtifact
	}
	src, err := item.Open()
	if err != nil {
		return nil, errArtifact
	}
	defer src.Close()
	staged, err := stageFile(path, 0755, io.LimitReader(src, 64<<20+1))
	if err != nil {
		return nil, err
	}
	if got, e := fileDigest(staged.temp); e != nil || got != b.executableHash {
		os.Remove(staged.temp)
		return nil, errArtifact
	}
	return staged, nil
}

func (l serviceLayout) managedPath() string { return filepath.Join(l.dir, "xray") }

func (l serviceLayout) configureEngine(cfg *serviceConfig, existing *serviceConfig, preview bool) (*stagedFile, error) {
	if cfg.Engine == "" && existing != nil && cfg.zip == "" {
		cfg.Engine = existing.Engine
		cfg.EngineHash = existing.EngineHash
	}
	if cfg.Engine != "" && cfg.Engine != autoEngine {
		if cfg.zip != "" || cfg.Engine == l.bin || !filepath.IsAbs(cfg.Engine) {
			return nil, errors.New("specify either an external executable or an Xray release archive")
		}
		if cfg.Engine == l.managedPath() {
			if existing == nil || existing.EngineHash == "" {
				return nil, errArtifact
			}
			cfg.EngineHash = existing.EngineHash
		} else {
			cfg.EngineHash = ""
		}
		info, e := os.Stat(cfg.Engine)
		if e != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
			return nil, errors.New("Xray is not executable")
		}
		if cfg.EngineHash == "" && existing != nil && existing.EngineHash != "" {
			if old, err := os.Stat(l.managedPath()); err == nil && os.SameFile(info, old) {
				return nil, errors.New("an external Xray path cannot point to the managed executable")
			}
		}
		return nil, nil
	}
	build, ok := engineBuilds[runtime.GOARCH]
	if !ok || runtime.GOOS != "linux" {
		return nil, errArtifact
	}
	cfg.Engine, cfg.EngineHash = l.managedPath(), build.executableHash
	fmt.Printf("Xray %s · %s · SHA-256 %s\n", xrayVersion, build.archive.name, build.archive.digest)
	if cfg.zip != "" {
		if !filepath.IsAbs(cfg.zip) {
			return nil, errors.New("use an absolute -xray-zip path")
		}
		info, e := os.Lstat(cfg.zip)
		if e != nil || !info.Mode().IsRegular() || info.Size() != build.archive.size {
			return nil, errArtifact
		}
		if preview {
			if sum, e := fileDigest(cfg.zip); e != nil || sum != build.archive.digest {
				return nil, errArtifact
			}
		}
	}
	if !missing(cfg.Engine) {
		if existing == nil || existing.EngineHash == "" {
			return nil, errors.New("refusing to overwrite an unmanaged engine")
		}
		if existing.EngineHash == cfg.EngineHash && cfg.zip == "" {
			return nil, nil
		}
	}
	if preview {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	return build.stage(ctx, cfg.zip, cfg.Engine)
}

func verifyEngine(dir string, cfg serviceConfig) bool {
	if cfg.EngineHash == "" {
		return true
	}
	if cfg.Engine != filepath.Join(dir, "xray") || strings.TrimSpace(cfg.EngineHash) == "" {
		return false
	}
	digest, e := fileDigest(cfg.Engine)
	return e == nil && digest == cfg.EngineHash
}
