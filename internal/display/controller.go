// Package display manages scene rotation, manual pin/navigation, brightness/night-mode scheduling,
// and coordinates updates between the LayoutStore, DRM Presenter, and Chromium renderer.
package display

import (
	"context"
	"sync"
	"time"

	"naspanel/internal/core"
	"naspanel/internal/drm"
	"naspanel/internal/layout"
)

// State represents the live display playback & hardware status.
type State struct {
	SceneIndex          int      `json:"scene_index"`
	SceneID             string   `json:"scene_id"`
	SceneName           string   `json:"scene_name"`
	SceneCount          int      `json:"scene_count"`
	Paused              bool     `json:"paused"`
	Rotation            int      `json:"rotation"`
	AutoRotate          bool     `json:"auto_rotate"`
	Brightness          int      `json:"brightness"`
	EffectiveBrightness int      `json:"effective_brightness"`
	NightModeActive     bool     `json:"night_mode_active"`
	DRM                 drm.Info `json:"drm"`
	RendererStatus      string   `json:"renderer_status"`
	RendererError       string   `json:"renderer_error,omitempty"`
}

// Controller coordinates scene carousel timing, hot display overrides, and change notifications.
type Controller struct {
	LayoutStore    *layout.Store
	Presenter      *drm.Presenter
	RotateOverride bool
	OverrideDeg    int

	mu             sync.Mutex
	sceneIdx       int
	paused         bool
	lastSwitch     time.Time
	rendererStatus string
	rendererErr    string

	subMu sync.Mutex
	subs  map[uint64]chan State
	seq   uint64

	sceneChangedCh chan int
}

// NewController creates a Display Controller bound to a LayoutStore and DRM Presenter.
func NewController(ls *layout.Store, p *drm.Presenter, rotateOverride bool, overrideDeg int) *Controller {
	c := &Controller{
		LayoutStore:    ls,
		Presenter:      p,
		RotateOverride: rotateOverride,
		OverrideDeg:    core.NormalizeRotationDegrees(overrideDeg),
		lastSwitch:     time.Now(),
		rendererStatus: "starting",
		subs:           make(map[uint64]chan State),
		sceneChangedCh: make(chan int, 8),
	}
	c.ApplyLayout(ls.Get())
	return c
}

// SceneChangedChan returns a channel notified whenever the active scene index changes.
func (c *Controller) SceneChangedChan() <-chan int {
	return c.sceneChangedCh
}

// Subscribe receives State updates whenever scene, playback, or hardware settings change.
func (c *Controller) Subscribe() (<-chan State, func()) {
	ch := make(chan State, 8)
	c.subMu.Lock()
	c.seq++
	id := c.seq
	c.subs[id] = ch
	c.subMu.Unlock()

	return ch, func() {
		c.subMu.Lock()
		delete(c.subs, id)
		close(ch)
		c.subMu.Unlock()
	}
}

func (c *Controller) broadcast() {
	st := c.State()
	c.subMu.Lock()
	for _, ch := range c.subs {
		select {
		case ch <- st:
		default:
			select {
			case <-ch:
			default:
			}
			select {
			case ch <- st:
			default:
			}
		}
	}
	c.subMu.Unlock()
}

func (c *Controller) notifySceneChange(idx int) {
	select {
	case c.sceneChangedCh <- idx:
	default:
		select {
		case <-c.sceneChangedCh:
		default:
		}
		select {
		case c.sceneChangedCh <- idx:
		default:
		}
	}
}

// SetRendererStatus updates the Chromium renderer health string.
func (c *Controller) SetRendererStatus(status, errMsg string) {
	c.mu.Lock()
	changed := c.rendererStatus != status || c.rendererErr != errMsg
	c.rendererStatus = status
	c.rendererErr = errMsg
	c.mu.Unlock()
	if changed {
		c.broadcast()
	}
}

// ApplyLayout pushes rotation and brightness from a LayoutConfig directly to the DRM Presenter (zero restart!).
func (c *Controller) ApplyLayout(lc layout.LayoutConfig) {
	c.mu.Lock()
	if len(lc.Scenes) == 0 {
		c.sceneIdx = 0
	} else if c.sceneIdx >= len(lc.Scenes) {
		c.sceneIdx = 0
		c.lastSwitch = time.Now()
	}
	c.mu.Unlock()

	rot := lc.LayoutRotation
	auto := lc.EffectiveAutoRotate()
	if c.RotateOverride {
		rot = c.OverrideDeg
		auto = false
	}
	if c.Presenter != nil {
		_ = c.Presenter.SetRotation(rot, auto)
		effB, _ := computeEffectiveBrightness(lc, time.Now())
		_ = c.Presenter.SetBrightness(effB)
	}
	c.broadcast()
}

func computeEffectiveBrightness(lc layout.LayoutConfig, now time.Time) (int, bool) {
	base := lc.EffectiveBrightness()
	nm := lc.NightMode
	if nm == nil || !nm.Enabled {
		return base, false
	}
	h := now.Hour()
	start := nm.StartHour
	end := nm.EndHour
	inNight := false
	if start == end {
		inNight = true
	} else if start < end {
		inNight = h >= start && h < end
	} else {
		// Overnight range e.g. 23 -> 7
		inNight = h >= start || h < end
	}
	if !inNight {
		return base, false
	}
	nb := nm.Brightness
	if nb < 10 {
		nb = 10
	}
	if nb > 100 {
		nb = 100
	}
	return nb, true
}

// State returns the full live display state snapshot.
func (c *Controller) State() State {
	lc := c.LayoutStore.Get()
	c.mu.Lock()
	idx := c.sceneIdx
	paused := c.paused
	rStatus := c.rendererStatus
	rErr := c.rendererErr
	c.mu.Unlock()

	if len(lc.Scenes) == 0 {
		idx = 0
	} else if idx < 0 || idx >= len(lc.Scenes) {
		idx = 0
	}
	var scID, scName string
	if len(lc.Scenes) > 0 {
		scID = lc.Scenes[idx].ID
		scName = lc.Scenes[idx].Name
	}

	effB, nightActive := computeEffectiveBrightness(lc, time.Now())
	var drmInfo drm.Info
	if c.Presenter != nil {
		drmInfo = c.Presenter.Info()
	}

	return State{
		SceneIndex:          idx,
		SceneID:             scID,
		SceneName:           scName,
		SceneCount:          len(lc.Scenes),
		Paused:              paused,
		Rotation:            drmInfo.Rotation,
		AutoRotate:          lc.EffectiveAutoRotate() && !c.RotateOverride,
		Brightness:          lc.EffectiveBrightness(),
		EffectiveBrightness: effB,
		NightModeActive:     nightActive,
		DRM:                 drmInfo,
		RendererStatus:      rStatus,
		RendererError:       rErr,
	}
}

// ActiveSceneIndex returns the currently displayed scene index.
func (c *Controller) ActiveSceneIndex() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.sceneIdx
}

// SetScene jumps directly to a scene index (optionally pausing rotation).
func (c *Controller) SetScene(idx int) {
	lc := c.LayoutStore.Get()
	if len(lc.Scenes) == 0 {
		return
	}
	n := len(lc.Scenes)
	idx = ((idx % n) + n) % n
	c.mu.Lock()
	changed := c.sceneIdx != idx
	c.sceneIdx = idx
	c.lastSwitch = time.Now()
	c.mu.Unlock()
	if changed {
		c.notifySceneChange(idx)
	}
	c.broadcast()
}

// NextScene advances to the next scene.
func (c *Controller) NextScene() {
	c.mu.Lock()
	cur := c.sceneIdx
	c.mu.Unlock()
	c.SetScene(cur + 1)
}

// PrevScene goes back to the previous scene.
func (c *Controller) PrevScene() {
	c.mu.Lock()
	cur := c.sceneIdx
	c.mu.Unlock()
	c.SetScene(cur - 1)
}

// SetPaused pauses or resumes automatic scene rotation.
func (c *Controller) SetPaused(paused bool) {
	c.mu.Lock()
	c.paused = paused
	if !paused {
		c.lastSwitch = time.Now()
	}
	c.mu.Unlock()
	c.broadcast()
}

// Run ticks scene rotation and night-mode brightness evaluation until ctx is canceled.
func (c *Controller) Run(ctx context.Context) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	lastEffBrightness := -1

	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			lc := c.LayoutStore.Get()

			// Periodically enforce night-mode brightness schedule
			effB, _ := computeEffectiveBrightness(lc, now)
			if effB != lastEffBrightness {
				lastEffBrightness = effB
				if c.Presenter != nil {
					_ = c.Presenter.SetBrightness(effB)
				}
				c.broadcast()
			}

			if len(lc.Scenes) <= 1 {
				continue
			}

			c.mu.Lock()
			paused := c.paused
			idx := c.sceneIdx
			elapsed := now.Sub(c.lastSwitch).Seconds()
			c.mu.Unlock()

			if paused {
				continue
			}

			dur := lc.SwitchIntervalSecs
			if dur <= 0 {
				dur = 12
			}
			if idx >= 0 && idx < len(lc.Scenes) && lc.Scenes[idx].Duration > 0 {
				dur = lc.Scenes[idx].Duration
			}
			if elapsed >= dur {
				nextIdx := (idx + 1) % len(lc.Scenes)
				c.mu.Lock()
				c.sceneIdx = nextIdx
				c.lastSwitch = now
				c.mu.Unlock()
				c.notifySceneChange(nextIdx)
				c.broadcast()
			}
		}
	}
}
