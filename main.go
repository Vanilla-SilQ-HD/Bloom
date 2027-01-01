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
	zipPath := flag.String("xray-zip", "", "install from an absolute path to the pinned Xray ZIP instead of downloading")
	bootGuard := flag.Bool("boot-guard", true, "protect a saved LAN connection before VPN startup on installed services")
	autoUpdate := flag.Bool("auto-update", false, "enable daily stable release checks and installation on an installed service")
	guardStart := flag.Bool("guard-start", false, "arm the saved connection guard before service startup")
	guardRelease := flag.Bool("release-guard", false, "clear the saved connection intent and startup guard after stopping the service")
	showVersion := flag.Bool("version", false, "print this Bloom version")
	check := flag.Bool("check-update", false, "check for a newer stable Bloom release")
	update := flag.Bool("update", false, "install a verified stable release on a managed router")
	expected := flag.String("expected", "", "require the previously checked release and digest")
	automatic := flag.Bool("automatic", false, "require automatic updates to remain enabled")
	upgrade := flag.Bool("upgrade-service", false, "install this binary over a managed service using its saved options")
	probe := flag.String("probe-url", "", "HTTPS URL for manual and automatic checks through SOCKS5")
	systemCA := flag.Bool("system-ca", false, "use system trust roots for Xray TLS instead of the bundled roots")
	stateDir := flag.String("state", "", "private absolute directory for unencrypted server and subscription data (memory only by default)")
	lan := flag.String("lan", "", "Linux only: intercept traffic entering this LAN interface while connected")
	dns := flag.String("dns", "", "IPv4 resolver for LAN DNS through VLESS (required with -lan)")
	firewall := flag.String("firewall", "nft", "Linux LAN firewall: nft or iptables")
	interval := flag.Duration("check-every", 45*time.Second, "HTTPS interval for automatic server selection (3s..1h)")
	service := flag.Bool("service", false, "Linux service: put the access key and PID in the private -state directory")
	legacy := flag.String("migrate", "", "import a local 0.2.x data directory or unencrypted .bloombackup into a new -state")
	partial := flag.Bool("allow-partial", false, "accept the reported migration differences after reviewing -dry-run")
	preview := flag.Bool("dry-run", false, "preview -install, -uninstall or -migrate without writing files")
	install := flag.Bool("install", false, "install or update the independent router service")
	uninstall := flag.Bool("uninstall", false, "remove the independent service and keep the catalog")
	direct := flag.Bool("import-direct", false, "include explicit direct bypass rules with -migrate")
	mapping := flag.String("device-map", "", "optional JSON mapping of legacy MACs to fixed IPv4 addresses for -migrate")
	flag.Parse()
	actions := 0
	for _, selected := range []bool{*showVersion, *check, *update, *upgrade, *guardStart, *guardRelease, *install, *uninstall, *service, *legacy != ""} {
		if selected {
			actions++
		}
	}
	if actions > 1 || (*zipPath != "" || *autoUpdate || !*bootGuard) && !*install || (*expected != "" || *automatic) && !*update || *preview && !*install && !*uninstall && *legacy == "" {
		log.Fatal("Choose one operation and its corresponding options. See -help.")
	}
	if flag.NArg() != 0 || *install && *uninstall || (*install || *uninstall) && (*service || *legacy != "" || *stateDir != "") {
		log.Fatal("Choose one operation. Service installation manages its own state directory.")
	}
	if *showVersion {
		fmt.Println(version())
		return
	}
	if *check || *update || *upgrade || *guardStart || *guardRelease {
		var err error
		switch {
		case *guardStart:
			err = earlyGuard(*stateDir)
		case *guardRelease:
			err = releaseGuard()
		case *upgrade:
			err = upgradeService()
		default:
			err = runUpdate(*check, *expected, *automatic)
		}
		if err != nil {
			log.Fatal(err)
		}
		return
	}
	if *legacy != "" {
		err := migrate(*legacy, *stateDir, *mapping, *direct, *preview, *partial)
		if errors.Is(err, errPartial) {
			log.Fatal(err)
		}
		if err != nil {
			log.Fatal("Migration failed. Use a 0.2.x data directory or a password-free .bloombackup and a new private -state directory. Existing data was not replaced.")
		}
		return
	}
	if *preview && !*install && !*uninstall || *direct || *mapping != "" || *partial {
		log.Fatal("Use -dry-run with installation, removal or migration. Use migration options only with -migrate.")
	}
	var layout serviceLayout
	if *install || *uninstall {
		var err error
		layout, err = detectService()
		if err != nil {
			log.Fatal(err)
		}
		if *uninstall {
			if err := layout.provision(serviceConfig{}, true, *preview); err != nil {
				log.Fatal(err)
			}
			return
		}
		if *engine == "" || *engine == autoEngine {
			// A nonempty placeholder is needed to validate LAN mode before staging.
			if *engine == "" && *zipPath == "" {
				if installed, e := loadService(layout.dir); e == nil {
					*engine = installed.Engine
					if installed.EngineHash != "" && installed.Engine == layout.managedPath() && missing(installed.Engine) {
						*engine = autoEngine
					}
				}
			}
			if *engine == "" {
				*engine = autoEngine
			}
		}
		if layout.platform == "Entware" && *lan != "" {
			explicit := false
			flag.Visit(func(f *flag.Flag) {
				if f.Name == "firewall" {
					explicit = true
				}
			})
			if !explicit {
				*firewall = "iptables"
			}
		}
		// Consult an existing catalog for an imported resolver; a dry run
		// must never create a new state directory.
		if !missing(filepath.Join(layout.dir, "catalog.json")) {
			*stateDir = layout.dir
		}
	}
	var cfg serviceConfig
	if *service {
		var err error
		cfg, err = loadService(*stateDir)
		if err != nil || cfg.Engine == "" || !verifyEngine(*stateDir, cfg) {
			log.Fatal("Missing or invalid private service configuration.")
		}
		*panel, *socks, *lan, *dns, *firewall = cfg.Port, cfg.Socks, cfg.LAN, cfg.DNS, cfg.Firewall
		*engine, *probe, *systemCA, *interval = cfg.Engine, cfg.Probe, cfg.SystemCA, cfg.Interval
	}
	if *interval < 3*time.Second || *interval > time.Hour {
		log.Fatal("Choose a check interval from 3s to 1h.")
	}
	if *panel < 1 || *panel > 65535 || *socks < 1 || *socks > 65535 || *socks == *panel || flag.NArg() != 0 {
		log.Fatal("Choose two distinct ports in 1..65535. See -help.")
	}
	if *probe != "" && !validProbe(*probe) {
		log.Fatal("Expected an HTTPS probe URL without credentials, fragment or query.")
	}
	if *engine != "" && !(*install && *engine == autoEngine) {
		info, err := os.Stat(*engine)
		if !filepath.IsAbs(*engine) || err != nil || !info.Mode().IsRegular() {
			log.Fatal("Provide the absolute path to the Xray executable or omit -xray.")
		}
	}
	controller := &manager{binary: *engine, port: *socks, checkURL: *probe, systemCA: *systemCA, interval: *interval}
	if *stateDir != "" && controller.openState(*stateDir) != nil {
		log.Fatal("Cannot read the private catalog. Check the absolute directory, permissions and file format.")
	}
	if *lan != "" {
		if *dns == "" {
			*dns = controller.book.resolver
		}
		g, err := newGateway(*lan, *dns, *firewall, *panel, *socks)
		if err != nil || *engine == "" {
			log.Fatal("LAN mode requires Linux, -xray, a LAN interface, -dns IPv4, nft or iptables, and ports other than 19451 and 19453.")
		}
		controller.gate = g
	} else if *dns != "" || *firewall != "nft" {
		log.Fatal("Use -lan with router settings.")
	}
	if *install {
		cfg := serviceConfig{Engine: *engine, Port: *panel, Socks: *socks, LAN: *lan, DNS: *dns, Firewall: *firewall, Probe: *probe, SystemCA: *systemCA, Interval: *interval, AutoUpdate: *autoUpdate, zip: *zipPath, noGuard: !*bootGuard}
		flag.Visit(func(f *flag.Flag) {
			if f.Name == "auto-update" {
				cfg.autoExplicit = true
			}
		})
		if err := layout.provision(cfg, false, *preview); err != nil {
			log.Fatal(err)
		}
		return
	}
	listener, err := net.Listen("tcp4", local(*panel))
	// procd starts the guard before netifd assigns 127.0.0.1. Only wait
	// for that address, never for a port already held by another service.
	for i := 0; *service && errors.Is(err, syscall.EADDRNOTAVAIL) && i < 100; i++ {
		time.Sleep(250 * time.Millisecond)
		listener, err = net.Listen("tcp4", local(*panel))
	}
	if err != nil {
		log.Fatal("Cannot bind the dashboard. Try a different -port.")
	}
	page := &dashboard{host: strings.TrimSuffix(listener.Addr().String(), ":80"), access: token(), manager: controller}
	srv := http.Server{Handler: page, ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 8 * time.Second,
		WriteTimeout: 32 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if *service {
		closeService, err := serviceFiles(*stateDir, page.access)
		if err != nil {
			log.Fatal("Cannot secure service files. Use Linux and a dedicated private -state directory.")
		}
		defer closeService()
		controller.guard = guardFor(cfg)
		if controller.book.resume && controller.guard.set(true) != nil {
			controller.failure = "guard_failed"
		}
		if _, err := os.Lstat(filepath.Join(*stateDir, "catalog.json")); os.IsNotExist(err) {
			controller.book.options.Recover = true
			controller.book.options.Restore = true
		}
	} else {
		fmt.Printf("Bloom next   http://%s/\nAccess key   %s\n", page.host, page.access)
	}
	if controller.gate != nil {
		fmt.Printf("LAN %s: Connect redirects IPv4 TCP/UDP and blocks other forwarding, including IPv6. Disconnect removes these rules.\n", *lan)
	}
	if *engine == "" {
		fmt.Println("Profile preview only. Use -xray to enable SOCKS5.")
	}
	result := make(chan error, 1)
	controller.updates = newUpdater(*stateDir, cfg)
	go controller.updates.watch(ctx)
	watchDone := make(chan struct{})
	go func() { defer close(watchDone); controller.watch(ctx) }()
	lanDone := make(chan struct{})
	go func() { defer close(lanDone); controller.watchLAN(ctx) }()
	feedsDone := make(chan struct{})
	go func() { defer close(feedsDone); controller.watchFeeds(ctx) }()
	go func() { result <- srv.Serve(listener) }()
	select {
	case <-ctx.Done():
		_ = srv.Close()
	case err = <-result:
	}
	stop()
	controller.shutdown()
	<-lanDone
	<-watchDone
	<-feedsDone
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal("Dashboard stopped unexpectedly.")
	}
}
