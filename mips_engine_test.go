package main

import (
	"debug/buildinfo"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMIPSMigration(t *testing.T) {
	l := serviceLayout{dir: t.TempDir()}
	for _, arch := range []string{"mips", "mipsle"} {
		b := engineBuilds[arch]
		if !strings.HasSuffix(b.archive.name, "-softfloat.zip") || b.executableHash == oldMIPSEngine[arch] || b.executableHash == "" {
			t.Fatal(arch)
		}
		old := serviceConfig{Engine: l.managedPath(), EngineHash: oldMIPSEngine[arch]}
		if !l.upgradeMIPS(arch, serviceConfig{}, &old) || !l.upgradeMIPS(arch, old, &old) {
			t.Fatal("managed hardfloat left behind", arch)
		}
		if l.upgradeMIPS(arch, serviceConfig{Engine: "/opt/bin/user-xray"}, &old) || l.upgradeMIPS(arch, serviceConfig{}, nil) || l.upgradeMIPS("amd64", old, &old) {
			t.Fatal("replaced a user choice")
		}
		old.EngineHash = b.executableHash
		if l.upgradeMIPS(arch, serviceConfig{}, &old) {
			t.Fatal("unnecessary replacement")
		}
		old.Engine = "/opt/bin/user-xray"
		old.EngineHash = ""
		if l.upgradeMIPS(arch, serviceConfig{}, &old) {
			t.Fatal("unmanaged engine")
		}
		if _, err := b.localArchive(filepath.Join(l.dir, "bloom")); err == nil {
			t.Fatal("missing bundle")
		}
	}
}

func TestMIPSArchives(t *testing.T) {
	if os.Getenv("BLOOM_TEST_MIPS") != "1" {
		t.Skip("requires sh build.sh --with-mips-xray")
	}
	dist, err := filepath.Abs("dist")
	if err != nil {
		t.Fatal(err)
	}
	for _, arch := range []string{"mips", "mipsle"} {
		b := engineBuilds[arch]
		path, err := b.localArchive(filepath.Join(dist, "bloom"))
		if err != nil {
			t.Fatal(err)
		}
		file, err := b.stage(t.Context(), path, filepath.Join(t.TempDir(), "xray"))
		if err != nil {
			t.Fatal(arch, err)
		}
		info, err := buildinfo.ReadFile(file.temp)
		if err != nil || info.Path != "github.com/xtls/xray-core/main" {
			t.Fatal("not Xray", arch, err)
		}
		settings := map[string]string{}
		for _, s := range info.Settings {
			settings[s.Key] = s.Value
		}
		if settings["GOARCH"] != arch || settings["GOOS"] != "linux" || settings["GOMIPS"] != "softfloat" || settings["CGO_ENABLED"] != "0" {
			t.Fatal("wrong CPU or ABI", arch)
		}
		other := "mips"
		if arch == other {
			other = "mipsle"
		}
		if _, err := engineBuilds[other].stage(t.Context(), path, filepath.Join(t.TempDir(), "wrong")); err == nil {
			t.Fatal("accepted reversed byte order")
		}
	}
}
