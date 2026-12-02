//go:build linux

package drm

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/unix"
)

const (
	fbiogetVScreenInfo = 0x4600
	fbiogetFScreenInfo = 0x4602
)

type fbBitfield struct {
	Offset   uint32
	Length   uint32
	MSBRight uint32
}

type fbVarScreenInfo struct {
	XRes         uint32
	YRes         uint32
	XResVirtual  uint32
	YResVirtual  uint32
	XOffset      uint32
	YOffset      uint32
	BitsPerPixel uint32
	Grayscale    uint32
	Red          fbBitfield
	Green        fbBitfield
	Blue         fbBitfield
	Transp       fbBitfield
	NonStd       uint32
	Activate     uint32
	Height       uint32
	Width        uint32
	AccelFlags   uint32
	Pixclock     uint32
	LeftMargin   uint32
	RightMargin  uint32
	UpperMargin  uint32
	LowerMargin  uint32
	HSyncLen     uint32
	VSyncLen     uint32
	Sync         uint32
	VMode        uint32
	Rotate       uint32
	Colorspace   uint32
	Reserved     [4]uint32
}

type fbFixScreenInfo struct {
	ID          [16]byte
	SmemStart   uint64
	SmemLen     uint32
	Type        uint32
	TypeAux     uint32
	Visual      uint32
	XPanStep    uint16
	YPanStep    uint16
	YWrapStep   uint16
	Pad         uint16
	LineLength  uint32
	MMIOStart   uint64
	MMIOLen     uint32
	Accel       uint32
	Caps        uint16
	Reserved    [2]uint16
}

type fbdevSurface struct {
	fd     int
	device string
	width  int
	height int
	pitch  int
	fbMem  []byte
	shadow []byte
}

func openFBDevSurface(device string) (*fbdevSurface, error) {
	fd, err := unix.Open(device, unix.O_RDWR|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	var vinfo fbVarScreenInfo
	if err := ioctlPtr(fd, fbiogetVScreenInfo, unsafe.Pointer(&vinfo)); err != nil {
		_ = unix.Close(fd)
		return nil, fmt.Errorf("FBIOGET_VSCREENINFO: %w", err)
	}
	if vinfo.BitsPerPixel != 32 {
		_ = unix.Close(fd)
		return nil, fmt.Errorf("fbdev unsupported bpp=%d", vinfo.BitsPerPixel)
	}
	var finfo fbFixScreenInfo
	if err := ioctlPtr(fd, fbiogetFScreenInfo, unsafe.Pointer(&finfo)); err != nil {
		_ = unix.Close(fd)
		return nil, fmt.Errorf("FBIOGET_FSCREENINFO: %w", err)
	}
	size := int(finfo.LineLength) * int(vinfo.YRes)
	if size <= 0 {
		_ = unix.Close(fd)
		return nil, fmt.Errorf("fbdev invalid geometry %dx%d", vinfo.XRes, vinfo.YRes)
	}
	mem, err := unix.Mmap(fd, 0, size, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_SHARED)
	if err != nil {
		_ = unix.Close(fd)
		return nil, fmt.Errorf("fbdev mmap: %w", err)
	}
	return &fbdevSurface{
		fd:     fd,
		device: device,
		width:  int(vinfo.XRes),
		height: int(vinfo.YRes),
		pitch:  int(finfo.LineLength),
		fbMem:  mem,
		shadow: make([]byte, size),
	}, nil
}

func (f *fbdevSurface) Info() Info {
	return Info{
		Backend:      "fbdev",
		Device:       f.device,
		Connector:    "fb0",
		NativeWidth:  f.width,
		NativeHeight: f.height,
		Pitch:        f.pitch,
	}
}

func (f *fbdevSurface) BackBuffer() ([]byte, int, int, int) {
	return f.shadow, f.width, f.height, f.pitch
}

func (f *fbdevSurface) Flip() error {
	copy(f.fbMem, f.shadow)
	return nil
}

func (f *fbdevSurface) Close() error {
	if f.fbMem != nil {
		_ = unix.Munmap(f.fbMem)
		f.fbMem = nil
	}
	return unix.Close(f.fd)
}
