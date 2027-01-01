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
	listener, err := net.Listen("tcp4", local(*panel))
	if err != nil {
		log.Fatal("Cannot bind the dashboard. Try a different -port.")
	}
	controller := &manager{binary: *engine, port: *socks, checkURL: *probe, systemCA: *systemCA}
	page := &dashboard{host: strings.TrimSuffix(listener.Addr().String(), ":80"), access: token(), manager: controller}
	srv := http.Server{Handler: page, ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 8 * time.Second,
		WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	fmt.Printf("Bloom next   http://%s/\nAccess key   %s\n", page.host, page.access)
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
