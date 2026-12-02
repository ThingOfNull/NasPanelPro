// Package server provides the HTTP REST API, SSE live push stream, Netdata proxy, and embedded SPA.
package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
	"time"

	"naspanel/internal/core"
	"naspanel/internal/display"
	"naspanel/internal/layout"
	"naspanel/internal/logbuf"
	"naspanel/internal/netdata"
	"naspanel/internal/nodes"
	"naspanel/internal/renderer"
	"naspanel/internal/telemetry"

	"github.com/gin-gonic/gin"
)

// Options configures the HTTP server and attached services.
type Options struct {
	Addr        string
	LayoutPath  string
	NodesPath   string
	LayoutStore *layout.Store
	NodesStore  *nodes.Store
	CachePool   *netdata.CachePool
	Telemetry   *telemetry.Engine
	Controller  *display.Controller
	Renderer    *renderer.Service
	LogBuf      *logbuf.Buffer
}

func cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func resolveNodeClient(nodeID string, opt Options) (*netdata.Client, *netdata.ChartCache, bool) {
	if opt.NodesStore == nil {
		return nil, nil, false
	}
	nf := opt.NodesStore.Get()
	var n nodes.Node
	var ok bool
	if nid := strings.TrimSpace(nodeID); nid != "" {
		n, ok = nf.ByID(nid)
	}
	if !ok {
		n, ok = nf.First()
	}
	if !ok {
		return nil, nil, false
	}
	base := n.BaseURL()
	if base == "" {
		return nil, nil, false
	}
	cl := &netdata.Client{BaseURL: base, APIKey: n.APIKey}
	var cc *netdata.ChartCache
	if opt.CachePool != nil {
		cc = opt.CachePool.For(base, n.APIKey)
	} else {
		cc = &netdata.ChartCache{Client: cl, TTL: 5 * time.Minute}
	}
	return cl, cc, true
}

// Start launches the Gin HTTP server in the background and shuts down cleanly when ctx cancels.
func Start(ctx context.Context, opt Options) error {
	if opt.LayoutStore == nil || opt.NodesStore == nil {
		return fmt.Errorf("LayoutStore and NodesStore are required")
	}

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(cors(), gin.Recovery())

	indexHTML, staticFS := loadWebUI()
	serveSPA := func(c *gin.Context) {
		c.Header("Cache-Control", "no-cache")
		c.Data(http.StatusOK, "text/html; charset=utf-8", indexHTML)
	}
	r.GET("/", serveSPA)
	r.GET("/index.html", serveSPA)

	if staticFS != nil {
		if sub, err := fs.Sub(staticFS, "assets"); err == nil {
			assetsGroup := r.Group("/assets", func(c *gin.Context) {
				c.Header("Cache-Control", "public, max-age=31536000, immutable")
				c.Next()
			})
			assetsGroup.StaticFS("/", http.FS(sub))
		}
	}

	api := r.Group("/api")
	{
		// ── Layout ────────────────────────────────────────────────────────────
		api.GET("/layout", func(c *gin.Context) {
			c.JSON(http.StatusOK, opt.LayoutStore.Get())
		})
		api.PUT("/layout", func(c *gin.Context) {
			var body layout.LayoutConfig
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			if err := body.Validate(); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			if opt.LayoutPath != "" {
				if err := layout.SaveFile(opt.LayoutPath, body); err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
					return
				}
			}
			opt.LayoutStore.Put(body)
			if opt.Controller != nil {
				opt.Controller.ApplyLayout(body)
			}
			if opt.Telemetry != nil {
				opt.Telemetry.TriggerPoll()
			}
			c.JSON(http.StatusOK, gin.H{"ok": true})
		})

		// ── Nodes ─────────────────────────────────────────────────────────────
		api.GET("/nodes", func(c *gin.Context) {
			c.JSON(http.StatusOK, opt.NodesStore.Get())
		})
		api.PUT("/nodes", func(c *gin.Context) {
			var body nodes.File
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			if err := body.Validate(); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			if opt.NodesPath != "" {
				if err := nodes.SaveFile(opt.NodesPath, body); err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
					return
				}
			}
			opt.NodesStore.Put(body)
			if opt.Telemetry != nil {
				opt.Telemetry.TriggerPoll()
			}
			c.JSON(http.StatusOK, gin.H{"ok": true})
		})
		api.POST("/nodes/:id/test", func(c *gin.Context) {
			id := strings.TrimSpace(c.Param("id"))
			var probeBody struct {
				Host   string `json:"host"`
				Port   int    `json:"port"`
				APIKey string `json:"api_key"`
				Secure bool   `json:"secure"`
			}
			raw, _ := io.ReadAll(c.Request.Body)
			if len(bytes.TrimSpace(raw)) > 0 {
				if err := json.Unmarshal(raw, &probeBody); err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json: " + err.Error()})
					return
				}
			}

			nf := opt.NodesStore.Get()
			n, ok := nf.ByID(id)
			if strings.TrimSpace(probeBody.Host) != "" {
				n = nodes.Node{
					ID:     id,
					Host:   strings.TrimSpace(probeBody.Host),
					Port:   probeBody.Port,
					APIKey: probeBody.APIKey,
					Secure: probeBody.Secure,
				}
			} else if !ok {
				c.JSON(http.StatusNotFound, gin.H{"error": "unknown node"})
				return
			}
			base := n.BaseURL()
			if base == "" {
				c.JSON(http.StatusBadRequest, gin.H{"error": "empty host"})
				return
			}
			cl := &netdata.Client{BaseURL: base, APIKey: n.APIKey}
			c.JSON(http.StatusOK, cl.Probe(c.Request.Context()))
		})

		// ── Live Telemetry & Draft Widget Evaluation ──────────────────────────
		api.GET("/live", func(c *gin.Context) {
			if opt.Telemetry == nil {
				c.JSON(http.StatusOK, telemetry.LiveSnapshot{Widgets: map[string]telemetry.WidgetLiveData{}})
				return
			}
			c.JSON(http.StatusOK, opt.Telemetry.Snapshot())
		})
		api.POST("/preview/widget", func(c *gin.Context) {
			if opt.Telemetry == nil {
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "telemetry engine unavailable"})
				return
			}
			var w layout.Widget
			if err := c.ShouldBindJSON(&w); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			w.NormalizeBindings()
			res := opt.Telemetry.EvaluateWidget(c.Request.Context(), &w)
			c.JSON(http.StatusOK, res)
		})

		// ── SSE Real-Time Stream (Metrics + Layout + Display State) ───────────
		api.GET("/stream", func(c *gin.Context) {
			c.Writer.Header().Set("Content-Type", "text/event-stream")
			c.Writer.Header().Set("Cache-Control", "no-cache")
			c.Writer.Header().Set("Connection", "keep-alive")
			c.Writer.Header().Set("X-Accel-Buffering", "no")

			flusher, ok := c.Writer.(http.Flusher)
			if !ok {
				c.Status(http.StatusInternalServerError)
				return
			}

			sendEvent := func(event string, payload any) bool {
				b, err := json.Marshal(payload)
				if err != nil {
					return true
				}
				if _, err := fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", event, b); err != nil {
					return false
				}
				flusher.Flush()
				return true
			}

			// Send initial full state immediately
			if !sendEvent("layout", opt.LayoutStore.Get()) {
				return
			}
			if opt.Telemetry != nil {
				if !sendEvent("live", opt.Telemetry.Snapshot()) {
					return
				}
			}
			if opt.Controller != nil {
				if !sendEvent("display", opt.Controller.State()) {
					return
				}
			}

			var liveCh <-chan telemetry.LiveSnapshot
			var unsubLive func()
			if opt.Telemetry != nil {
				liveCh, unsubLive = opt.Telemetry.Subscribe()
				defer unsubLive()
			}

			var dispCh <-chan display.State
			var unsubDisp func()
			if opt.Controller != nil {
				dispCh, unsubDisp = opt.Controller.Subscribe()
				defer unsubDisp()
			}

			layoutCh := make(chan layout.LayoutConfig, 4)
			unsubLayout := opt.LayoutStore.Subscribe(func(lc layout.LayoutConfig) {
				select {
				case layoutCh <- lc:
				default:
					select {
					case <-layoutCh:
					default:
					}
					select {
					case layoutCh <- lc:
					default:
					}
				}
			})
			defer unsubLayout()

			heartbeat := time.NewTicker(15 * time.Second)
			defer heartbeat.Stop()

			reqCtx := c.Request.Context()
			for {
				select {
				case <-reqCtx.Done():
					return
				case <-ctx.Done():
					return
				case snap, ok := <-liveCh:
					if !ok {
						return
					}
					if !sendEvent("live", snap) {
						return
					}
				case st, ok := <-dispCh:
					if !ok {
						return
					}
					if !sendEvent("display", st) {
						return
					}
				case lc := <-layoutCh:
					if !sendEvent("layout", lc) {
						return
					}
				case <-heartbeat.C:
					if _, err := fmt.Fprint(c.Writer, ": ping\n\n"); err != nil {
						return
					}
					flusher.Flush()
				}
			}
		})

		// ── Display & Hardware Controls ───────────────────────────────────────
		api.GET("/display/status", func(c *gin.Context) {
			if opt.Controller == nil {
				c.JSON(http.StatusOK, display.State{})
				return
			}
			c.JSON(http.StatusOK, opt.Controller.State())
		})
		api.GET("/display/screenshot", func(c *gin.Context) {
			if opt.Renderer == nil {
				c.Status(http.StatusNoContent)
				return
			}
			pngBytes := opt.Renderer.LatestPNG()
			if len(pngBytes) == 0 {
				c.Status(http.StatusNoContent)
				return
			}
			c.Header("Cache-Control", "no-store")
			c.Data(http.StatusOK, "image/png", pngBytes)
		})
		api.POST("/display/scene", func(c *gin.Context) {
			if opt.Controller == nil {
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "display controller unavailable"})
				return
			}
			var body struct {
				Action string `json:"action"` // next | prev | set | pause | resume | toggle_pause
				Index  int    `json:"index"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			switch body.Action {
			case "next":
				opt.Controller.NextScene()
			case "prev":
				opt.Controller.PrevScene()
			case "set":
				opt.Controller.SetScene(body.Index)
			case "pause":
				opt.Controller.SetPaused(true)
			case "resume":
				opt.Controller.SetPaused(false)
			case "toggle_pause":
				opt.Controller.SetPaused(!opt.Controller.State().Paused)
			default:
				c.JSON(http.StatusBadRequest, gin.H{"error": "unknown action"})
				return
			}
			c.JSON(http.StatusOK, opt.Controller.State())
		})
		api.POST("/display/rotate", func(c *gin.Context) {
			var body struct {
				Rotation   int   `json:"rotation"`
				AutoRotate *bool `json:"auto_rotate,omitempty"`
				Persist    bool  `json:"persist"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			lc := opt.LayoutStore.Get()
			lc.LayoutRotation = core.NormalizeRotationDegrees(body.Rotation)
			if body.AutoRotate != nil {
				v := *body.AutoRotate
				lc.AutoRotate = &v
			} else {
				v := false
				lc.AutoRotate = &v
			}
			if body.Persist && opt.LayoutPath != "" {
				if err := layout.SaveFile(opt.LayoutPath, lc); err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
					return
				}
			}
			opt.LayoutStore.Put(lc)
			if opt.Controller != nil {
				opt.Controller.ApplyLayout(lc)
				c.JSON(http.StatusOK, opt.Controller.State())
				return
			}
			c.JSON(http.StatusOK, gin.H{"ok": true})
		})
		api.POST("/display/brightness", func(c *gin.Context) {
			var body struct {
				Brightness int  `json:"brightness"`
				Persist    bool `json:"persist"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			if body.Brightness < 10 {
				body.Brightness = 10
			}
			if body.Brightness > 100 {
				body.Brightness = 100
			}
			lc := opt.LayoutStore.Get()
			lc.Brightness = body.Brightness
			if body.Persist && opt.LayoutPath != "" {
				if err := layout.SaveFile(opt.LayoutPath, lc); err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
					return
				}
			}
			opt.LayoutStore.Put(lc)
			if opt.Controller != nil {
				opt.Controller.ApplyLayout(lc)
				c.JSON(http.StatusOK, opt.Controller.State())
				return
			}
			c.JSON(http.StatusOK, gin.H{"ok": true})
		})

		// ── Logs ──────────────────────────────────────────────────────────────
		api.GET("/logs", func(c *gin.Context) {
			if opt.LogBuf == nil {
				c.JSON(http.StatusOK, gin.H{"lines": []string{}})
				return
			}
			limit, _ := strconv.Atoi(c.DefaultQuery("limit", "500"))
			c.JSON(http.StatusOK, gin.H{"lines": opt.LogBuf.Snapshot(limit)})
		})

		// ── Netdata Discovery & Data Proxy ────────────────────────────────────
		api.GET("/netdata/charts", func(c *gin.Context) {
			q := c.Query("q")
			limit, _ := strconv.Atoi(c.DefaultQuery("limit", "80"))
			_, cc, ok := resolveNodeClient(c.Query("node_id"), opt)
			if !ok {
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "no netdata node configured"})
				return
			}
			list, err := cc.SearchCharts(c.Request.Context(), q, limit)
			if err != nil {
				c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{"charts": list})
		})
		api.GET("/netdata/discovery", func(c *gin.Context) {
			_, cc, ok := resolveNodeClient(c.Query("node_id"), opt)
			if !ok {
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "no netdata node configured"})
				return
			}
			rows, err := cc.ListChartDiscovery(c.Request.Context())
			if err != nil {
				c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{"charts": rows})
		})
		serveChartMeta := func(c *gin.Context, id string) {
			id = strings.TrimPrefix(strings.TrimSpace(id), "/")
			if id == "" {
				c.JSON(http.StatusBadRequest, gin.H{"error": "missing chart id"})
				return
			}
			_, cc, ok := resolveNodeClient(c.Query("node_id"), opt)
			if !ok {
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "no netdata node configured"})
				return
			}
			ch, err := cc.ChartByID(c.Request.Context(), id)
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{
				"id":              ch.ID,
				"title":           ch.Title,
				"name":            ch.Name,
				"units":           ch.Units,
				"family":          ch.Family,
				"context":         ch.Context,
				"dimensions":      netdata.DimensionIDs(ch),
				"dimension_infos": netdata.DimensionInfos(ch),
				"dimension_meta":  ch.Dimensions,
			})
		}
		api.GET("/netdata/chart-meta", func(c *gin.Context) {
			serveChartMeta(c, c.Query("id"))
		})
		api.GET("/netdata/chart/*id", func(c *gin.Context) {
			serveChartMeta(c, c.Param("id"))
		})
		api.GET("/netdata/data", func(c *gin.Context) {
			chart := strings.TrimSpace(c.Query("chart"))
			if chart == "" {
				c.JSON(http.StatusBadRequest, gin.H{"error": "missing chart"})
				return
			}
			points, _ := strconv.Atoi(c.DefaultQuery("points", "90"))
			if points < 1 {
				points = 1
			}
			if points > 1200 {
				points = 1200
			}
			after := strings.TrimSpace(c.DefaultQuery("after", "-180"))
			if after == "" {
				after = "-180"
			}
			cl, cc, ok := resolveNodeClient(c.Query("node_id"), opt)
			if !ok {
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "no netdata node configured"})
				return
			}
			series, err := cl.FetchChartSeries(c.Request.Context(), chart, netdata.DataOpts{
				After:  after,
				Points: points,
			})
			if err != nil {
				c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
				return
			}
			if cc != nil {
				if ch, cerr := cc.ChartByID(c.Request.Context(), chart); cerr == nil {
					netdata.ApplyDimensionAliases(ch, series.Latest)
					netdata.ApplyDimensionAliases(ch, series.Series)
				}
			}
			c.JSON(http.StatusOK, series)
		})
	}

	r.Any("/proxy/:node_id/*filepath", func(c *gin.Context) {
		id := strings.TrimSpace(c.Param("node_id"))
		nf := opt.NodesStore.Get()
		n, ok := nf.ByID(id)
		if !ok {
			c.JSON(http.StatusNotFound, gin.H{"error": "unknown node"})
			return
		}
		target, err := url.Parse(n.BaseURL())
		if err != nil || target.Host == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid node url"})
			return
		}
		suffix := strings.TrimPrefix(c.Param("filepath"), "/")
		proxy := httputil.NewSingleHostReverseProxy(target)
		orig := proxy.Director
		proxy.Director = func(req *http.Request) {
			orig(req)
			req.URL.Path = "/" + suffix
			req.URL.RawQuery = c.Request.URL.RawQuery
			if strings.TrimSpace(n.APIKey) != "" {
				req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(n.APIKey))
			}
		}
		proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, e error) {
			w.WriteHeader(http.StatusBadGateway)
			_, _ = io.WriteString(w, e.Error())
		}
		proxy.ServeHTTP(c.Writer, c.Request)
	})

	r.NoRoute(func(c *gin.Context) {
		p := c.Request.URL.Path
		if strings.HasPrefix(p, "/api") || strings.HasPrefix(p, "/proxy") {
			c.Status(http.StatusNotFound)
			return
		}
		if strings.Contains(p, ".") && staticFS != nil {
			rel := strings.TrimPrefix(strings.TrimPrefix(p, "/"), "webui-dist/")
			if b, err := fs.ReadFile(staticFS, rel); err == nil {
				ct := http.DetectContentType(b)
				switch {
				case strings.HasSuffix(p, ".js"):
					ct = "application/javascript"
				case strings.HasSuffix(p, ".css"):
					ct = "text/css"
				case strings.HasSuffix(p, ".svg"):
					ct = "image/svg+xml"
				case strings.HasSuffix(p, ".woff2"):
					ct = "font/woff2"
				}
				c.Data(http.StatusOK, ct, b)
				return
			}
		}
		serveSPA(c)
	})

	srv := &http.Server{Addr: opt.Addr, Handler: r}
	go func() {
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
	}()
	go func() {
		log.Printf("server: listening on %s", opt.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("server: fatal: %v", err)
		}
	}()
	return nil
}
