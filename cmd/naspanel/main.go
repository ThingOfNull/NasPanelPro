// NasPanelPro: unified WYSIWYG Web-to-DRM/KMS hardware telemetry panel for NAS displays.
package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"naspanel/internal/cfg"
	"naspanel/internal/display"
	"naspanel/internal/drm"
	"naspanel/internal/layout"
	"naspanel/internal/logbuf"
	"naspanel/internal/netdata"
	"naspanel/internal/nodes"
	"naspanel/internal/renderer"
	"naspanel/internal/server"
	"naspanel/internal/telemetry"
)

func localDisplayURL(httpAddr string) string {
	addr := strings.TrimSpace(httpAddr)
	if addr == "" || addr == "-" {
		addr = ":8090"
	}
	_, port, err := net.SplitHostPort(addr)
	if err != nil || port == "" {
		port = "8090"
	}
	return fmt.Sprintf("http://127.0.0.1:%s/display?renderer=1", port)
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logRing := logbuf.New(2000)
	log.SetOutput(io.MultiWriter(os.Stderr, logRing))
	log.SetFlags(log.LstdFlags)

	c := cfg.DefaultConfig()
	cfg.ApplyEnv(&c)

	if err := os.MkdirAll(filepath.Dir(c.LayoutPath), 0o755); err != nil {
		log.Printf("naspanel: mkdir layout dir: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(c.NodesPath), 0o755); err != nil {
		log.Printf("naspanel: mkdir nodes dir: %v", err)
	}

	layoutStore := &layout.Store{}
	if loaded, err := layout.LoadFile(c.LayoutPath); err != nil {
		if os.IsNotExist(err) {
			def := layout.DefaultLayout()
			layoutStore.Put(def)
			if err := layout.SaveFile(c.LayoutPath, def); err != nil {
				log.Printf("naspanel: write default layout.json: %v", err)
			}
		} else {
			log.Printf("naspanel: load layout failed (%v), using default", err)
			layoutStore.Put(layout.DefaultLayout())
		}
	} else {
		layoutStore.Put(loaded)
	}

	nodesStore := &nodes.Store{}
	if nf, err := nodes.LoadFile(c.NodesPath); err != nil {
		if os.IsNotExist(err) {
			defN := nodes.DefaultFile()
			nodesStore.Put(defN)
			if err := nodes.SaveFile(c.NodesPath, defN); err != nil {
				log.Printf("naspanel: write default nodes.json: %v", err)
			}
		} else {
			log.Printf("naspanel: load nodes.json failed (%v), using empty list", err)
			nodesStore.Put(nodes.DefaultFile())
		}
	} else {
		nodesStore.Put(nf)
	}

	cachePool := netdata.NewCachePool(5 * time.Minute)
	telemetryEngine := telemetry.NewEngine(layoutStore, nodesStore, cachePool)
	go telemetryEngine.Run(ctx)

	presenter := drm.Open(drm.Options{
		Device:     c.DRMDevice,
		Connector:  c.DRMConnector,
		DisableDRM: c.DRMDisable,
	})
	defer func() {
		log.Printf("naspanel: shutting down DRM presenter...")
		_ = presenter.Close()
	}()

	controller := display.NewController(layoutStore, presenter, c.RotateOverride, c.RotateDeg)
	go controller.Run(ctx)

	httpAddr := c.HTTPListenAddr
	if httpAddr == "" || httpAddr == "-" {
		httpAddr = ":8090"
	}

	renderSvc := renderer.NewService(renderer.Options{
		ChromiumBin: c.ChromiumBin,
		CDPPort:     c.CDPPort,
		DisplayURL:  localDisplayURL(httpAddr),
		LayoutStore: layoutStore,
		Controller:  controller,
		Presenter:   presenter,
	})

	if err := server.Start(ctx, server.Options{
		Addr:        httpAddr,
		LayoutPath:  c.LayoutPath,
		NodesPath:   c.NodesPath,
		LayoutStore: layoutStore,
		NodesStore:  nodesStore,
		CachePool:   cachePool,
		Telemetry:   telemetryEngine,
		Controller:  controller,
		Renderer:    renderSvc,
		LogBuf:      logRing,
	}); err != nil {
		log.Fatalf("naspanel: start http server: %v", err)
	}

	// Give the HTTP listener a brief moment to bind before Chromium navigates to /display.
	time.Sleep(250 * time.Millisecond)

	// Run Chromium headless capture -> DRM presenter until signal.
	renderSvc.Run(ctx)
	log.Printf("naspanel: stopped cleanly")
}
