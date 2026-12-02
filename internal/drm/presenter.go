// Package drm provides a pure-Go direct Linux DRM/KMS (with fbdev and virtual fallbacks)
// double-buffered framebuffer presenter supporting instant rotation, brightness dimming, and 60fps cross-fades.
package drm

import (
	"context"
	"image"
	"math"
	"sync"
	"time"

	"naspanel/internal/core"
)

// Info describes the physical display hardware and active presenter state.
type Info struct {
	Backend       string `json:"backend"` // drm | fbdev | virtual
	Device        string `json:"device"`
	Connector     string `json:"connector"`
	NativeWidth   int    `json:"native_width"`
	NativeHeight  int    `json:"native_height"`
	RefreshHz     int    `json:"refresh_hz"`
	Pitch         int    `json:"pitch"`
	Rotation      int    `json:"rotation"`
	AutoRotate    bool   `json:"auto_rotate"`
	Brightness    int    `json:"brightness"`
	FramesPresented uint64 `json:"frames_presented"`
	LastFrameAt   int64  `json:"last_frame_at"`
	Error         string `json:"error,omitempty"`
}

// Options configures display initialization.
type Options struct {
	Device     string
	Connector  string
	DisableDRM bool
}

// Surface is the low-level pixel output target (DRM dumb buffer, fbdev mmap, or virtual sink).
type Surface interface {
	Info() Info
	// BackBuffer returns the writable XRGB8888 (B,G,R,X little-endian) back buffer and its row stride in bytes.
	BackBuffer() (buf []byte, width, height, pitch int)
	// Flip presents the back buffer to the physical display.
	Flip() error
	// Close releases buffers and restores the original display state.
	Close() error
}

// Presenter manages rotation, brightness, cross-fade transitions, and thread-safe frame presentation.
type Presenter struct {
	mu           sync.Mutex
	surface      Surface
	lastFrame    *image.RGBA
	rotation     int
	autoRotate   bool
	brightness   int
	framesCount  uint64
	lastFrameAt  int64
	lastErr      string
	closed       bool
}

// Open initializes the best available display surface (DRM -> fbdev -> virtual).
func Open(opt Options) *Presenter {
	surf := openPlatformSurface(opt)
	return &Presenter{
		surface:    surf,
		rotation:   0,
		autoRotate: true,
		brightness: 100,
	}
}

// Info returns a snapshot of physical display capabilities and live state.
func (p *Presenter) Info() Info {
	p.mu.Lock()
	defer p.mu.Unlock()
	info := p.surface.Info()
	info.Rotation = p.effectiveRotationLocked()
	info.AutoRotate = p.autoRotate
	info.Brightness = p.brightness
	info.FramesPresented = p.framesCount
	info.LastFrameAt = p.lastFrameAt
	if p.lastErr != "" {
		info.Error = p.lastErr
	}
	return info
}

func (p *Presenter) effectiveRotationLocked() int {
	if !p.autoRotate {
		return core.NormalizeRotationDegrees(p.rotation)
	}
	if p.rotation != 0 {
		return core.NormalizeRotationDegrees(p.rotation)
	}
	info := p.surface.Info()
	if p.lastFrame != nil {
		b := p.lastFrame.Bounds()
		lw, lh := b.Dx(), b.Dy()
		if lw > lh && info.NativeHeight > info.NativeWidth {
			return 90
		}
	} else if info.NativeHeight > info.NativeWidth {
		return 90
	}
	return 0
}

// SetRotation updates rotation immediately and re-presents the current frame with zero restart.
func (p *Presenter) SetRotation(deg int, auto bool) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.rotation = core.NormalizeRotationDegrees(deg)
	p.autoRotate = auto
	if p.lastFrame == nil || p.closed {
		return nil
	}
	return p.presentLocked(p.lastFrame)
}

// SetBrightness updates display brightness (10..100) immediately and re-presents the current frame.
func (p *Presenter) SetBrightness(pct int) error {
	if pct < 10 {
		pct = 10
	}
	if pct > 100 {
		pct = 100
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.brightness == pct {
		return nil
	}
	p.brightness = pct
	if p.lastFrame == nil || p.closed {
		return nil
	}
	return p.presentLocked(p.lastFrame)
}

// Present blits an RGBA frame immediately to the physical display.
func (p *Presenter) Present(frame *image.RGBA) error {
	if frame == nil {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return nil
	}
	p.lastFrame = frame
	return p.presentLocked(frame)
}

// CrossFade smoothly blends from the previously displayed frame to next over duration (~60fps).
func (p *Presenter) CrossFade(ctx context.Context, next *image.RGBA, duration time.Duration) error {
	if next == nil {
		return nil
	}
	p.mu.Lock()
	prev := p.lastFrame
	closed := p.closed
	p.mu.Unlock()
	if closed {
		return nil
	}

	if prev == nil || duration <= 0 || prev.Bounds() != next.Bounds() {
		return p.Present(next)
	}

	b := next.Bounds()
	blendBuf := image.NewRGBA(b)
	start := time.Now()
	ticker := time.NewTicker(16 * time.Millisecond)
	defer ticker.Stop()

	for {
		elapsed := time.Since(start)
		t := float64(elapsed) / float64(duration)
		if t >= 1.0 {
			return p.Present(next)
		}
		eased := 0.5 - 0.5*math.Cos(t*math.Pi)
		blendRGBA(blendBuf, prev, next, eased)

		p.mu.Lock()
		if !p.closed {
			_ = p.presentLocked(blendBuf)
		}
		p.mu.Unlock()

		select {
		case <-ctx.Done():
			return p.Present(next)
		case <-ticker.C:
		}
	}
}

func (p *Presenter) presentLocked(frame *image.RGBA) error {
	dst, dstW, dstH, pitch := p.surface.BackBuffer()
	if len(dst) > 0 && dstW > 0 && dstH > 0 {
		rot := p.effectiveRotationLocked()
		BlitRGBAtoXRGB8888(frame, dst, dstW, dstH, pitch, rot, p.brightness)
	}
	err := p.surface.Flip()
	if err != nil {
		p.lastErr = err.Error()
		return err
	}
	p.lastErr = ""
	p.framesCount++
	p.lastFrameAt = time.Now().UnixMilli()
	return nil
}

// Close releases the underlying DRM/fbdev device cleanly.
func (p *Presenter) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return nil
	}
	p.closed = true
	return p.surface.Close()
}

func blendRGBA(dst, a, b *image.RGBA, alpha float64) {
	if alpha <= 0 {
		copy(dst.Pix, a.Pix)
		return
	}
	if alpha >= 1 {
		copy(dst.Pix, b.Pix)
		return
	}
	wB := uint32(alpha * 256.0)
	wA := 256 - wB
	dp := dst.Pix
	ap := a.Pix
	bp := b.Pix
	n := len(dp)
	for i := 0; i < n; i += 4 {
		dp[i+0] = byte((uint32(ap[i+0])*wA + uint32(bp[i+0])*wB) >> 8)
		dp[i+1] = byte((uint32(ap[i+1])*wA + uint32(bp[i+1])*wB) >> 8)
		dp[i+2] = byte((uint32(ap[i+2])*wA + uint32(bp[i+2])*wB) >> 8)
		dp[i+3] = 255
	}
}

// BlitRGBAtoXRGB8888 converts an RGBA image into a 32-bit little-endian XRGB8888 (B,G,R,X) framebuffer
// with exact rotation (0/90/180/270 CW), hardware pitch padding, aspect-preserving scaling if sizes differ,
// and zero-overhead fixed-point brightness dimming.
func BlitRGBAtoXRGB8888(src *image.RGBA, dst []byte, dstW, dstH, dstPitch, rotDeg, brightness int) {
	if src == nil || len(dst) == 0 || dstW <= 0 || dstH <= 0 || dstPitch < dstW*4 {
		return
	}
	rot := core.NormalizeRotationDegrees(rotDeg)
	if brightness <= 0 || brightness > 100 {
		brightness = 100
	}
	mul := uint32(brightness*256) / 100
	fullBright := brightness == 100

	srcW := src.Bounds().Dx()
	srcH := src.Bounds().Dy()
	if srcW <= 0 || srcH <= 0 {
		return
	}
	sPix := src.Pix
	sStride := src.Stride

	// Fast 1:1 exact-pixel paths (zero interpolation blur!)
	if rot == 0 && srcW == dstW && srcH == dstH {
		for y := 0; y < dstH; y++ {
			sRow := y * sStride
			dRow := y * dstPitch
			for x := 0; x < dstW; x++ {
				si := sRow + x*4
				di := dRow + x*4
				r, g, b := sPix[si], sPix[si+1], sPix[si+2]
				if !fullBright {
					r = byte((uint32(r) * mul) >> 8)
					g = byte((uint32(g) * mul) >> 8)
					b = byte((uint32(b) * mul) >> 8)
				}
				dst[di+0] = b
				dst[di+1] = g
				dst[di+2] = r
				dst[di+3] = 0
			}
		}
		return
	}

	if rot == 90 && srcW == dstH && srcH == dstW {
		// 90 deg CW: logical (sx, sy) -> physical (dstW - 1 - sy, sx)
		// Inverse: physical (dx, dy) -> logical (dy, dstW - 1 - dx)
		for dy := 0; dy < dstH; dy++ {
			dRow := dy * dstPitch
			sx := dy
			sxOff := sx * 4
			for dx := 0; dx < dstW; dx++ {
				sy := dstW - 1 - dx
				si := sy*sStride + sxOff
				di := dRow + dx*4
				r, g, b := sPix[si], sPix[si+1], sPix[si+2]
				if !fullBright {
					r = byte((uint32(r) * mul) >> 8)
					g = byte((uint32(g) * mul) >> 8)
					b = byte((uint32(b) * mul) >> 8)
				}
				dst[di+0] = b
				dst[di+1] = g
				dst[di+2] = r
				dst[di+3] = 0
			}
		}
		return
	}

	if rot == 270 && srcW == dstH && srcH == dstW {
		// 270 deg CW (90 deg CCW): logical (sx, sy) -> physical (sy, dstH - 1 - sx)
		// Inverse: physical (dx, dy) -> logical (dstH - 1 - dy, dx)
		for dy := 0; dy < dstH; dy++ {
			dRow := dy * dstPitch
			sx := dstH - 1 - dy
			sxOff := sx * 4
			for dx := 0; dx < dstW; dx++ {
				sy := dx
				si := sy*sStride + sxOff
				di := dRow + dx*4
				r, g, b := sPix[si], sPix[si+1], sPix[si+2]
				if !fullBright {
					r = byte((uint32(r) * mul) >> 8)
					g = byte((uint32(g) * mul) >> 8)
					b = byte((uint32(b) * mul) >> 8)
				}
				dst[di+0] = b
				dst[di+1] = g
				dst[di+2] = r
				dst[di+3] = 0
			}
		}
		return
	}

	if rot == 180 && srcW == dstW && srcH == dstH {
		for dy := 0; dy < dstH; dy++ {
			sRow := (dstH - 1 - dy) * sStride
			dRow := dy * dstPitch
			for dx := 0; dx < dstW; dx++ {
				si := sRow + (dstW-1-dx)*4
				di := dRow + dx*4
				r, g, b := sPix[si], sPix[si+1], sPix[si+2]
				if !fullBright {
					r = byte((uint32(r) * mul) >> 8)
					g = byte((uint32(g) * mul) >> 8)
					b = byte((uint32(b) * mul) >> 8)
				}
				dst[di+0] = b
				dst[di+1] = g
				dst[di+2] = r
				dst[di+3] = 0
			}
		}
		return
	}

	// General fallback: aspect-preserving letterboxed scaling + rotation
	// Clear destination to black first.
	for i := range dst {
		dst[i] = 0
	}
	targetW, targetH := dstW, dstH
	if rot == 90 || rot == 270 {
		targetW, targetH = dstH, dstW
	}
	scaleX := float64(targetW) / float64(srcW)
	scaleY := float64(targetH) / float64(srcH)
	scale := math.Min(scaleX, scaleY)
	scaledW := int(math.Round(float64(srcW) * scale))
	scaledH := int(math.Round(float64(srcH) * scale))
	offX := (targetW - scaledW) / 2
	offY := (targetH - scaledH) / 2

	for ly := 0; ly < scaledH; ly++ {
		sy := (ly * srcH) / scaledH
		if sy >= srcH {
			sy = srcH - 1
		}
		ty := offY + ly
		for lx := 0; lx < scaledW; lx++ {
			sx := (lx * srcW) / scaledW
			if sx >= srcW {
				sx = srcW - 1
			}
			tx := offX + lx
			var dx, dy int
			switch rot {
			case 90:
				dx = dstW - 1 - ty
				dy = tx
			case 180:
				dx = dstW - 1 - tx
				dy = dstH - 1 - ty
			case 270:
				dx = ty
				dy = dstH - 1 - tx
			default:
				dx = tx
				dy = ty
			}
			if dx < 0 || dx >= dstW || dy < 0 || dy >= dstH {
				continue
			}
			si := sy*sStride + sx*4
			di := dy*dstPitch + dx*4
			r, g, b := sPix[si], sPix[si+1], sPix[si+2]
			if !fullBright {
				r = byte((uint32(r) * mul) >> 8)
				g = byte((uint32(g) * mul) >> 8)
				b = byte((uint32(b) * mul) >> 8)
			}
			dst[di+0] = b
			dst[di+1] = g
			dst[di+2] = r
			dst[di+3] = 0
		}
	}
}

// virtualSurface is a no-op sink used when no DRM/fbdev display is attached or DRM is disabled.
type virtualSurface struct {
	info Info
}

func newVirtualSurface(reason string) Surface {
	return &virtualSurface{
		info: Info{
			Backend:      "virtual",
			Connector:    "virtual",
			NativeWidth:  1280,
			NativeHeight: 480,
			Error:        reason,
		},
	}
}

func (v *virtualSurface) Info() Info                       { return v.info }
func (v *virtualSurface) BackBuffer() ([]byte, int, int, int) { return nil, 0, 0, 0 }
func (v *virtualSurface) Flip() error                      { return nil }
func (v *virtualSurface) Close() error                     { return nil }
