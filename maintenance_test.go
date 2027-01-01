package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strings"
	"testing"
)

func TestReleasePolicy(t *testing.T) {
	for _, tc := range []struct {
		tag, current string
		accept       bool
	}{
		{"v0.3.0", "0.3.0-preview.1", true},
		{"v0.3.0", "0.3.0", false},
		{"v0.2.99", "0.2.5", false},
		{"v1.0.0", "0.99.99", true},
		{"v0.10.0", "0.9.9", true},
		{"v0.9.0", "0.10.0", false},
		{"v0.4.0-rc.2", "0.3.0", false},
		{"v00.5.0", "0.3.0", false},
		{"v0.4.0", "unknown", false},
	} {
		if newer(tc.tag, tc.current) != tc.accept {
			t.Errorf("%s to %s", tc.current, tc.tag)
		}
	}
	const tag = "v0.3.1"
	const name = "bloom-next-linux-mipsel"
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte("Bloom")))
	raw := fmt.Sprintf(`{"tag_name":%q,"assets":[{"name":%q,"browser_download_url":%q,"digest":"sha256:%s","state":"uploaded","size":5}]}`, tag, name, releaseBase(tag)+name, digest)
	var r release
	if json.Unmarshal([]byte(raw), &r) != nil {
		t.Fatal("fixture")
	}
	offer, e := r.offer("0.3.0", assetName("linux", "mipsle"))
	if e != nil || offer.tag != tag || offer.file.digest != digest {
		t.Fatal("compatible release missing")
	}
	for _, input := range []string{"Bloom", "Blue!", "Bloo", "Bloom!"} {
		ok := offer.file.copyVerified(io.Discard, strings.NewReader(input)) == nil
		if ok != (input == "Bloom") {
			t.Fatalf("integrity check for %s", input)
		}
	}
	if _, e := r.offer("0.3.0", assetName("linux", "mips")); e == nil {
		t.Fatal("wrong architecture")
	}
	for _, change := range []func(*release){
		func(x *release) { x.Draft = true },
		func(x *release) { x.Prerelease = true },
		func(x *release) { x.Assets[0].Digest = "" }, func(x *release) { x.Assets[0].Size = 49 << 20 },
		func(x *release) { x.Assets[0].State = "new" },
		func(x *release) {
			x.Assets[0].URL = "https://github.com/other/repo/releases/download/" + tag + "/" + name
		},
		func(x *release) { x.Assets = append(x.Assets, x.Assets[0]) },
	} {
		var x release
		if json.Unmarshal([]byte(raw), &x) != nil {
			t.Fatal("fixture")
		}
		change(&x)
		if _, e := x.offer("0.3.0", name); e == nil {
			t.Error("accepted invalid release")
		}
	}
	for _, raw := range []string{"http://github.com", "https://github.com:443", "https://api.github.com@host.test", "https://github.com.example.net", "https://example.net@github.com", "https://127.0.0.1"} {
		u, _ := url.Parse(raw)
		if trustedHost(u) {
			t.Error("allowed redirect", raw)
		}
	}
	for arch, build := range engineBuilds {
		if assetName("linux", arch) == "" || !releaseDigest.MatchString("sha256:"+build.executableHash) || !releaseDigest.MatchString("sha256:"+build.archive.digest) || build.archive.size < 1 {
			t.Error("incomplete engine", arch)
		}
	}
	if len(engineBuilds) != 6 {
		t.Error("missing engine builds")
	}
}

func TestUpdateOptIn(t *testing.T) {
	checks := 0
	u := &updater{check: func(context.Context) (updateOffer, error) { checks++; return updateOffer{tag: "v99.0.0"}, nil }}
	if u.refresh(t.Context(), true) != "" || checks != 0 {
		t.Fatal("unexpected automatic check")
	}
	if u.refresh(t.Context(), false) != "" || checks != 1 || u.state().State != "available" {
		t.Fatal("manual check failed")
	}
	if u.install("v99.0.0") != "update_unavailable" || u.enable(true) != "update_unavailable" {
		t.Fatal("unmanaged updates must be read only")
	}
	u.status.Managed = true
	if u.install("v98.0.0") != "update_unavailable" {
		t.Fatal("unexpected release")
	}
	u.check = func(context.Context) (updateOffer, error) { return updateOffer{}, errDownload }
	if u.refresh(t.Context(), false) != "update_failed" || u.state().Available != "" || u.install("v99.0.0") != "update_unavailable" {
		t.Fatal("stale offer")
	}
}

func TestCatalogBackup(t *testing.T) {
	m := &manager{fetch: func(context.Context, string) (feedDocument, string) {
		return feedDocument{text: sample + "\n" + realLink}, ""
	}}
	exerciseCatalog(t, m)("subscribe", "", sampleURL, "")
	m.book.options = preferences{Auto: true, Restore: true, Recover: true}
	m.book.resume = true
	const pass = "уникальный пароль теста"
	for _, bad := range []string{"short", "          tiny    ", strings.Repeat("я", 129)} {
		if passOK(bad) {
			t.Fatal("invalid passphrase")
		}
	}
	raw, e := sealBackup(m.book, pass)
	if e != nil {
		t.Fatal(e)
	}
	for _, secret := range []string{sampleURL, pass, testID, pbk} {
		if bytes.Contains(raw, []byte(secret)) {
			t.Fatal("plaintext in backup")
		}
	}
	c, e := openBackup(raw, pass)
	if e != nil || c.active != m.book.active || len(c.servers) != 2 || len(c.sources) != 1 || c.sources[0].url != sampleURL || c.resume || c.options.Auto || !c.options.Restore || !c.options.Recover {
		t.Fatal("restore did not preserve catalog safely")
	}
	if _, err := openBackup(raw, pass+"!"); err == nil {
		t.Fatal("accepted wrong password")
	}
	raw[len(raw)-1] ^= 1
	if _, err := openBackup(raw, pass); err == nil {
		t.Fatal("accepted damaged backup")
	}
}

func TestBootGuardOwnership(t *testing.T) {
	const id = "0123456789abcdef"
	g := guardFor(serviceConfig{GuardID: id, LAN: "br-lan", Firewall: "nft"})
	calls := 0
	g.run = func(_ context.Context, c firewallCommand) (string, error) {
		calls++
		switch c.line {
		case "nft list tables":
			return "table inet bloom_boot_" + id + "\ntable inet other\n", nil
		case "nft -f -":
			if strings.Contains(c.input, "other") || !strings.HasPrefix(c.input, "delete table inet bloom_boot_"+id+"\n") {
				t.Fatal("unexpected scope")
			}
			if calls == 2 && !strings.Contains(c.input, `iifname "br-lan"`) {
				t.Fatal("missing interface")
			}
			if calls == 4 && strings.Contains(c.input, "create") {
				t.Fatal("guard not removed")
			}
		default:
			t.Fatal("unexpected firewall operation")
		}
		return "", nil
	}
	if g.set(true) != nil || !g.active || g.set(false) != nil || g.active || calls != 4 {
		t.Fatal("guard lifecycle")
	}
	g.lan = "lo"
	if g.set(true) == nil || !g.failed || calls != 4 {
		t.Fatal("invalid LAN reached firewall")
	}
	g.lan = "br-lan"
	g.id = "bad"
	if g.set(true) == nil || calls != 4 {
		t.Fatal("invalid guard ID reached firewall")
	}
}
