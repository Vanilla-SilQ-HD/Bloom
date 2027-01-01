package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/binary"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const testID = "16c4e44b-543c-45b7-8cb6-5f6df724070c"

func unusedPort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp4", local(0))
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func TestOccupiedPort(t *testing.T) {
	l, err := net.Listen("tcp4", local(0))
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	m := manager{port: l.Addr().(*net.TCPAddr).Port, binary: "unused"}
	m.book = catalog{active: "test", servers: []*profile{{endpoint: endpoint{Key: "test"}}}}
	if s, code := m.action(t.Context(), "connect", ""); code != "busy_port" || s.Running {
		t.Fatalf("port conflict: %s", code)
	}
	m.shutdown()
	c, err := net.DialTimeout("tcp4", l.Addr().String(), time.Second)
	if err != nil {
		t.Fatal("the other listener was disrupted")
	}
	c.Close()
}

// A one-command VLESS test peer. It can only forward to our loopback HTTPS
// fixture, and only after checking the exact UUID, port, address and command.
func serveTestPeer(c net.Conn, target string, seen *atomic.Int32) {
	defer c.Close()
	c.SetDeadline(time.Now().Add(8 * time.Second))
	var hello [18]byte
	if _, err := io.ReadFull(c, hello[:]); err != nil || hello[0] != 0 {
		return
	}
	id, _ := hex.DecodeString(strings.ReplaceAll(testID, "-", ""))
	if !bytes.Equal(hello[1:17], id) {
		return
	}
	if _, err := io.CopyN(io.Discard, c, int64(hello[17])); err != nil {
		return
	}
	var dest [8]byte
	if _, err := io.ReadFull(c, dest[:]); err != nil || dest[0] != 1 ||
		binary.BigEndian.Uint16(dest[1:3]) != 443 || dest[3] != 1 || !bytes.Equal(dest[4:], []byte{127, 0, 0, 1}) {
		return
	}
	upstream, err := net.DialTimeout("tcp4", target, time.Second)
	if err != nil {
		return
	}
	defer upstream.Close()
	upstream.SetDeadline(time.Now().Add(8 * time.Second))
	seen.Add(1)
	if _, err := c.Write([]byte{0, 0}); err != nil {
		return
	}
	go func() { _, _ = io.Copy(upstream, c) }()
	_, _ = io.Copy(c, upstream)
}

func TestXrayLoopback(t *testing.T) {
	binary := os.Getenv("BLOOM_TEST_XRAY")
	if binary == "" {
		t.Skip("set BLOOM_TEST_XRAY to run the real offline integration test")
	}
	var seen, hits atomic.Int32
	web := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/check" {
			http.Error(w, "bad request", 400)
			return
		}
		hits.Add(1)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer web.Close()
	ca := filepath.Join(t.TempDir(), "test-ca.pem")
	cert := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: web.Certificate().Raw})
	if err := os.WriteFile(ca, cert, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SSL_CERT_FILE", ca)
	// The test CA is trusted in this test process and the child only.
	peer, err := tls.Listen("tcp4", local(0), &tls.Config{Certificates: web.TLS.Certificates, MinVersion: tls.VersionTLS12})
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close()
	go func() {
		for {
			c, err := peer.Accept()
			if err != nil {
				return
			}
			go serveTestPeer(c, web.Listener.Addr().String(), &seen)
		}
	}()
	m := &manager{binary: binary, port: unusedPort(t), checkURL: "https://127.0.0.1/check", systemCA: true}
	defer m.shutdown()
	link := fmt.Sprintf("vless://%s@%s?encryption=none&security=tls&type=tcp&sni=example.com#Lab", testID, peer.Addr())
	run := func(action, body, expected string) status {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
		defer cancel()
		s, code := m.action(ctx, action, body)
		if code != expected {
			t.Fatalf("%s: got %q, want %q; peer=%d, HTTP=%d", action, code, expected, seen.Load(), hits.Load())
		}
		return s
	}
	run("profile", link, "")
	if !run("connect", "", "").Running {
		t.Fatal("missing SOCKS5 listener")
	}
	child := m.child
	run("connect", "", "")
	if child != m.child {
		t.Fatal("duplicate start replaced the child")
	}
	run("clear", "", "running")
	if run("diagnose", "", "").Diagnostic != "https" || seen.Load() != 1 || hits.Load() != 1 {
		t.Fatal("missing HTTPS through VLESS")
	}
	run("disconnect", "", "")
	if socksReady(local(m.port)) {
		t.Fatal("proxy survived disconnect")
	}
	run("profile", strings.Replace(link, "example.com", "wrong.invalid", 1), "")
	run("connect", "", "")
	run("diagnose", "", "probe_failed")
	if hits.Load() != 1 || seen.Load() != 1 {
		t.Fatal("accepted incorrect TLS identity")
	}
	if err := m.child.cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	<-m.child.done
	if s := run("state", "", ""); s.Running || s.Failure != "exited" {
		t.Fatal("missing unexpected exit")
	}
	run("connect", "", "")
	m.shutdown()
	if socksReady(local(m.port)) {
		t.Fatal("proxy survived shutdown")
	}
	run("connect", "", "cancelled")
}
