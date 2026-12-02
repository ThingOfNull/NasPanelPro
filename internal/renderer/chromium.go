package renderer

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"log"
	"os"
	"os/exec"
	"sync"
	"time"

	"naspanel/internal/display"
	"naspanel/internal/drm"
	"naspanel/internal/layout"
)

// Options configures the headless Chromium renderer bridge.
type Options struct {
	ChromiumBin string
	CDPPort     int
	DisplayURL  string
	LayoutStore *layout.Store
	Controller  *display.Controller
	Presenter   *drm.Presenter
}

// Service manages headless Chromium lifecycle, lossless frame capture, DRM presentation, and screenshot caching.
type Service struct {
	opt Options

	pngMu     sync.RWMutex
	latestPNG []byte

	captureWake chan bool // true = scene transition cross-fade
}

// NewService constructs a Chromium renderer bridge.
func NewService(opt Options) *Service {
	if opt.CDPPort <= 0 {
		opt.CDPPort = 9222
	}
	return &Service{
		opt:         opt,
		captureWake: make(chan bool, 4),
	}
}

// LatestPNG returns the most recent rendered lossless PNG frame (for live WebUI mirroring).
func (s *Service) LatestPNG() []byte {
	s.pngMu.RLock()
	defer s.pngMu.RUnlock()
	if len(s.latestPNG) == 0 {
		return nil
	}
	out := make([]byte, len(s.latestPNG))
	copy(out, s.latestPNG)
	return out
}

// TriggerCapture requests an immediate frame capture (e.g. after layout edit or scene change).
func (s *Service) TriggerCapture(crossFade bool) {
	select {
	case s.captureWake <- crossFade:
	default:
	}
}

func findChromiumBinary(configured string) string {
	candidates := []string{}
	if configured != "" {
		candidates = append(candidates, configured)
	}
	candidates = append(candidates,
		"/usr/bin/chromium",
		"/usr/bin/chromium-browser",
		"/usr/bin/google-chrome",
		"/usr/bin/google-chrome-stable",
	)
	for _, p := range candidates {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	for _, name := range []string{"chromium", "chromium-browser", "google-chrome"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	return ""
}

// Run supervises Chromium and pushes captured frames to the DRM presenter until ctx is canceled.
func (s *Service) Run(ctx context.Context) {
	bin := findChromiumBinary(s.opt.ChromiumBin)
	if bin == "" {
		msg := "chromium binary not found; physical display rendering disabled"
		log.Printf("renderer: %s", msg)
		if s.opt.Controller != nil {
			s.opt.Controller.SetRendererStatus("unavailable", msg)
		}
		<-ctx.Done()
		return
	}

	// Listen for scene switches from Controller to trigger immediate cross-fade captures
	if s.opt.Controller != nil {
		go func() {
			ch := s.opt.Controller.SceneChangedChan()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ch:
					s.TriggerCapture(true)
				}
			}
		}()
	}

	// Listen for layout edits to trigger instant captures
	if s.opt.LayoutStore != nil {
		unsub := s.opt.LayoutStore.Subscribe(func(_ layout.LayoutConfig) {
			s.TriggerCapture(false)
		})
		defer unsub()
	}

	for {
		if ctx.Err() != nil {
			return
		}
		err := s.runSession(ctx, bin)
		if ctx.Err() != nil {
			return
		}
		log.Printf("renderer: chromium session ended (%v); restarting in 2s", err)
		if s.opt.Controller != nil {
			s.opt.Controller.SetRendererStatus("restarting", fmt.Sprint(err))
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(2 * time.Second):
		}
	}
}

func (s *Service) runSession(ctx context.Context, bin string) error {
	lc := s.opt.LayoutStore.Get()
	w, h := lc.ScreenWidth, lc.ScreenHeight
	if w <= 0 {
		w = 1280
	}
	if h <= 0 {
		h = 480
	}

	userDataDir, err := os.MkdirTemp("", "naspanel-chrome-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(userDataDir)

	args := []string{
		"--headless=new",
		"--no-sandbox",
		"--disable-setuid-sandbox",
		"--disable-dev-shm-usage",
		"--disable-gpu",
		"--disable-software-rasterizer",
		"--disable-extensions",
		"--disable-background-networking",
		"--disable-default-apps",
		"--disable-sync",
		"--disable-translate",
		"--no-first-run",
		"--metrics-recording-only",
		"--mute-audio",
		"--hide-scrollbars",
		"--force-device-scale-factor=1",
		"--font-render-hinting=none",
		fmt.Sprintf("--user-data-dir=%s", userDataDir),
		fmt.Sprintf("--remote-debugging-port=%d", s.opt.CDPPort),
		"--remote-debugging-address=127.0.0.1",
		fmt.Sprintf("--window-size=%d,%d", w, h),
		"about:blank",
	}

	cmdCtx, cancelCmd := context.WithCancel(ctx)
	defer cancelCmd()

	cmd := exec.CommandContext(cmdCtx, bin, args...)
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start chromium: %w", err)
	}
	procDone := make(chan error, 1)
	go func() {
		procDone <- cmd.Wait()
	}()

	defer func() {
		cancelCmd()
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		select {
		case <-procDone:
		case <-time.After(2 * time.Second):
		}
	}()

	// Wait for CDP endpoint to come up
	var cdp *CDPClient
	var dialErr error
	for i := 0; i < 40; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-procDone:
			return fmt.Errorf("chromium exited prematurely: %v", err)
		default:
		}
		cdp, dialErr = DialCDP(ctx, s.opt.CDPPort)
		if dialErr == nil {
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	if cdp == nil {
		return fmt.Errorf("dial CDP failed: %w", dialErr)
	}
	defer cdp.Close()

	if err := cdp.SetViewport(ctx, w, h); err != nil {
		return fmt.Errorf("set viewport: %w", err)
	}
	if err := cdp.Navigate(ctx, s.opt.DisplayURL); err != nil {
		return fmt.Errorf("navigate %s: %w", s.opt.DisplayURL, err)
	}

	// Wait up to 15s for the React display page & fonts to report ready
	ready := false
	for i := 0; i < 60; i++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		raw, err := cdp.Eval(ctx, "Boolean(window.__NASPANEL_READY)", false)
		if err == nil && bytes.Contains(raw, []byte(`"value":true`)) {
			ready = true
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	if !ready {
		log.Printf("renderer: display page did not signal ready within 15s; proceeding with capture")
	}

	log.Printf("renderer: headless Chromium active (%dx%d -> %s)", w, h, s.opt.DisplayURL)
	if s.opt.Controller != nil {
		s.opt.Controller.SetRendererStatus("running", "")
	}

	lastW, lastH := w, h
	lastScene := -1
	consecErrors := 0

	captureAndPresent := func(wantFade bool) error {
		curLayout := s.opt.LayoutStore.Get()
		cw, ch := curLayout.ScreenWidth, curLayout.ScreenHeight
		if cw <= 0 {
			cw = 1280
		}
		if ch <= 0 {
			ch = 480
		}
		if cw != lastW || ch != lastH {
			if err := cdp.SetViewport(ctx, cw, ch); err != nil {
				return err
			}
			lastW, lastH = cw, ch
		}

		sceneIdx := 0
		if s.opt.Controller != nil {
			sceneIdx = s.opt.Controller.ActiveSceneIndex()
		}
		// Synchronize scene index & wait for 2 animation frames so React paint is guaranteed committed
		syncJS := fmt.Sprintf("window.__naspanelWaitPaint ? window.__naspanelWaitPaint(%d) : Promise.resolve(true)", sceneIdx)
		_, _ = cdp.Eval(ctx, syncJS, true)

		pngBytes, err := cdp.CapturePNG(ctx)
		if err != nil {
			return err
		}

		s.pngMu.Lock()
		s.latestPNG = pngBytes
		s.pngMu.Unlock()

		rgba, err := decodePNGToRGBA(pngBytes)
		if err != nil {
			return err
		}

		if s.opt.Presenter != nil {
			doFade := wantFade && lastScene >= 0 && lastScene != sceneIdx && curLayout.Transition != "none"
			if doFade {
				if err := s.opt.Presenter.CrossFade(ctx, rgba, 420*time.Millisecond); err != nil {
					log.Printf("renderer: DRM crossfade error: %v", err)
				}
			} else {
				if err := s.opt.Presenter.Present(rgba); err != nil {
					log.Printf("renderer: DRM present error: %v", err)
				}
			}
		}
		lastScene = sceneIdx
		return nil
	}

	// Capture initial frame immediately
	if err := captureAndPresent(false); err != nil {
		return fmt.Errorf("initial capture: %w", err)
	}

	for {
		interval := time.Duration(s.opt.LayoutStore.Ptr().EffectiveRefreshMS()) * time.Millisecond
		timer := time.NewTimer(interval)
		wantFade := false

		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case err := <-procDone:
			timer.Stop()
			return fmt.Errorf("chromium exited: %v", err)
		case fade := <-s.captureWake:
			timer.Stop()
			wantFade = fade
		case <-timer.C:
		}

		if err := captureAndPresent(wantFade); err != nil {
			consecErrors++
			log.Printf("renderer: capture error (%d/3): %v", consecErrors, err)
			if consecErrors >= 3 {
				return fmt.Errorf("3 consecutive capture failures: %w", err)
			}
		} else {
			consecErrors = 0
		}
	}
}

func decodePNGToRGBA(b []byte) (*image.RGBA, error) {
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	if rgba, ok := img.(*image.RGBA); ok && rgba.Bounds().Min == (image.Point{}) {
		return rgba, nil
	}
	bounds := img.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	draw.Draw(dst, dst.Bounds(), img, bounds.Min, draw.Src)
	return dst, nil
}
