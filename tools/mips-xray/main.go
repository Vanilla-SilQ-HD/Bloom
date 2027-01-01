// Build the two optional offline Xray archives outside the Bloom module.
package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

const (
	toolchain = "go1.27.5"
	module    = "github.com/xtls/xray-core"
	revision  = "b1ed35bdafa1625a8764fe8df95009fc66df0841"
	version   = "v1.260327.1-0.20261231044821-b1ed35bdafa1"
	sum       = "h1:VTk7xyocfeLQoiRv112eddNN8h64XVEvzviPz6OySpo="
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func run(dir, arch string, args ...string) []byte {
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=", "GOENV=off", "GOWORK=off", "GOTOOLCHAIN="+toolchain, "CGO_ENABLED=0", "GOOS=linux", "GOARCH="+arch, "GOMIPS=softfloat")
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	check(err)
	return out
}

func source(tmp string) string {
	var m struct{ Path, Version, Dir, Sum string }
	check(json.Unmarshal(run(tmp, "mips", "mod", "download", "-json", module+"@"+version), &m))
	if m.Path != module || m.Version != version || m.Sum != sum || !filepath.IsAbs(m.Dir) {
		log.Fatal("unexpected Xray module")
	}
	run(m.Dir, "mips", "mod", "download")
	run(m.Dir, "mips", "mod", "verify")
	return m.Dir
}

// Include the licenses and notices for packages linked into the executable.
func notices(dir, arch string) map[string]string {
	paths := map[string]string{"licenses/Go/LICENSE": filepath.Join(runtime.GOROOT(), "LICENSE")}
	mods := string(run(dir, arch, "list", "-mod=readonly", "-deps", "-f", "{{with .Module}}{{.Path}}\t{{.Dir}}{{end}}", "./main"))
	seen := map[string]bool{}
	for line := range strings.SplitSeq(mods, "\n") {
		name, base, ok := strings.Cut(line, "\t")
		if !ok || seen[name] {
			continue
		}
		seen[name] = true
		entries, err := os.ReadDir(base)
		check(err)
		found := false
		for _, e := range entries {
			key := strings.ToUpper(e.Name())
			if !strings.HasPrefix(key, "LICENSE") && !strings.HasPrefix(key, "NOTICE") {
				continue
			}
			check(filepath.WalkDir(filepath.Join(base, e.Name()), func(p string, f os.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if f.Type().IsRegular() {
					rel, err := filepath.Rel(base, p)
					if err != nil {
						return err
					}
					paths["licenses/"+name+"/"+filepath.ToSlash(rel)] = p
					if strings.HasPrefix(key, "LICENSE") {
						found = true
					}
				}
				return nil
			}))
		}
		if !found {
			log.Fatal("missing license for ", name)
		}
	}
	return paths
}

func pack(dir, tmp, arch, filename string) {
	exe := filepath.Join(tmp, "xray-"+arch)
	run(dir, arch, "build", "-mod=readonly", "-buildvcs=false", "-trimpath", "-ldflags=-s -w -buildid=", "-o", exe, "./main")
	files := notices(dir, arch)
	var names []string
	for path := range files {
		names = append(names, path)
	}
	sort.Strings(names)
	note := "Unmodified Xray-core 26.12.31, built by Bloom for Linux " + arch + " with GOMIPS=softfloat and " + toolchain + ".\nSource code under the Mozilla Public License 2.0 is available at\nhttps://github.com/XTLS/Xray-core/tree/" + revision + "\nSee licenses/ for the license text and third-party notices.\n"
	archive, err := os.CreateTemp("dist", ".xray-*")
	check(err)
	defer os.Remove(archive.Name())
	defer archive.Close()
	digest := sha256.New()
	zw := zip.NewWriter(io.MultiWriter(archive, digest))
	put := func(path string, data io.Reader, mode os.FileMode) {
		h := &zip.FileHeader{Name: path, Method: zip.Deflate, ModifiedDate: 33} // 1980-01-01
		h.SetMode(mode)
		dst, err := zw.CreateHeader(h)
		check(err)
		_, err = io.Copy(dst, data)
		check(err)
	}
	put("SOURCE.txt", strings.NewReader(note), 0644)
	for _, path := range names {
		data, err := os.ReadFile(files[path])
		check(err)
		put(path, strings.NewReader(string(data)), 0644)
	}
	f, err := os.Open(exe)
	check(err)
	binaryHash := sha256.New()
	put("xray", io.TeeReader(f, binaryHash), 0755)
	check(f.Close())
	check(zw.Close())
	stat, err := archive.Stat()
	check(err)
	check(archive.Chmod(0644))
	check(archive.Close())
	check(os.Rename(archive.Name(), filepath.Join("dist", filename)))
	fmt.Printf("%s %d %x %x\n", filename, stat.Size(), digest.Sum(nil), binaryHash.Sum(nil))
}

func main() {
	if runtime.Version() != toolchain {
		log.Fatal("use GOTOOLCHAIN=" + toolchain)
	}
	check(os.MkdirAll("dist", 0755))
	tmp, err := os.MkdirTemp("", "bloom-xray-*")
	check(err)
	defer os.RemoveAll(tmp)
	dir := source(tmp)
	pack(dir, tmp, "mips", "Xray-linux-mips32-softfloat.zip")
	pack(dir, tmp, "mipsle", "Xray-linux-mips32le-softfloat.zip")
}
