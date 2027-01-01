package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func main() {
	panel := flag.Int("port", 8765, "dashboard TCP port on 127.0.0.1")
	socks := flag.Int("socks", 10808, "SOCKS5 TCP port on 127.0.0.1")
	engine := flag.String("xray", "", "absolute path to an Xray executable")
	probe := flag.String("probe-url", "", "optional HTTPS URL for manual connectivity tests through SOCKS5")
	systemCA := flag.Bool("system-ca", false, "use system trust roots for Xray TLS instead of the bundled roots")
	stateDir := flag.String("state", "", "private absolute directory for unencrypted server and subscription data (memory only by default)")
	lan := flag.String("lan", "", "Linux only: intercept traffic entering this LAN interface while connected")
	dns := flag.String("dns", "", "IPv4 resolver for LAN DNS through VLESS (required with -lan)")
	firewall := flag.String("firewall", "nft", "Linux LAN firewall: nft or iptables")
	flag.Parse()
	if *panel < 1 || *panel > 65535 || *socks < 1 || *socks > 65535 || *socks == *panel || flag.NArg() != 0 {
		log.Fatal("Choose two distinct ports in 1..65535. See -help.")
	}
	if *probe != "" && !validProbe(*probe) {
		log.Fatal("Expected an HTTPS probe URL without credentials, fragment or query.")
	}
	if *engine != "" {
		info, err := os.Stat(*engine)
		if !filepath.IsAbs(*engine) || err != nil || !info.Mode().IsRegular() {
			log.Fatal("Provide the absolute path to the Xray executable or omit -xray.")
		}
	}
	controller := &manager{binary: *engine, port: *socks, checkURL: *probe, systemCA: *systemCA}
	if *lan != "" {
		g, err := newGateway(*lan, *dns, *firewall, *panel, *socks)
		if err != nil || *engine == "" {
			log.Fatal("LAN mode requires Linux, -xray, a LAN interface, -dns IPv4, nft or iptables, and ports other than 19451 and 19453.")
		}
		controller.gate = g
	} else if *dns != "" || *firewall != "nft" {
		log.Fatal("Use -lan with router settings.")
	}
	if *stateDir != "" && controller.openState(*stateDir) != nil {
		log.Fatal("Cannot read the private catalog. Check the absolute directory, permissions and file format.")
	}
	listener, err := net.Listen("tcp4", local(*panel))
	if err != nil {
		log.Fatal("Cannot bind the dashboard. Try a different -port.")
	}
	page := &dashboard{host: strings.TrimSuffix(listener.Addr().String(), ":80"), access: token(), manager: controller}
	srv := http.Server{Handler: page, ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 8 * time.Second,
		WriteTimeout: 32 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	fmt.Printf("Bloom next   http://%s/\nAccess key   %s\n", page.host, page.access)
	if controller.gate != nil {
		fmt.Printf("LAN %s: Connect redirects IPv4 TCP/UDP and blocks other forwarding, including IPv6. Disconnect removes these rules.\n", *lan)
	}
	if *engine == "" {
		fmt.Println("Profile preview only. Use -xray to enable SOCKS5.")
	}
	result := make(chan error, 1)
	go func() { result <- srv.Serve(listener) }()
	select {
	case <-ctx.Done():
		_ = srv.Close()
	case err = <-result:
	}
	controller.shutdown()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal("Dashboard stopped unexpectedly.")
	}
}
