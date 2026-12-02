//go:build linux

package drm

import (
	"fmt"
	"log"
	"os"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/unix"
)

const (
	drmIoctlBase = 'd'

	drmIocNone  = 0
	drmIocWrite = 1
	drmIocRead  = 2
	drmIocRW    = drmIocRead | drmIocWrite

	drmModeConnected     = 1
	drmModeTypePreferred = 1 << 3
	drmFormatXRGB8888    = 0x34325258 // 'X','R','2','4'
	drmPageFlipEvent     = 0x01
)

func ioc(dir, typ, nr, size uintptr) uintptr {
	return (dir << 30) | (size << 16) | (typ << 8) | nr
}

func ioctlPtr(fd int, req uintptr, arg unsafe.Pointer) error {
	for {
		_, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), req, uintptr(arg))
		if errno == syscall.EINTR {
			continue
		}
		if errno != 0 {
			return errno
		}
		return nil
	}
}

func ioctlNone(fd int, req uintptr) error {
	for {
		_, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), req, 0)
		if errno == syscall.EINTR {
			continue
		}
		if errno != 0 {
			return errno
		}
		return nil
	}
}

type drmModeCardRes struct {
	FBIDPtr        uint64
	CRTCIDPtr      uint64
	ConnectorIDPtr uint64
	EncoderIDPtr   uint64
	CountFBs       uint32
	CountCRTCs     uint32
	CountConns     uint32
	CountEncoders  uint32
	MinWidth       uint32
	MaxWidth       uint32
	MinHeight      uint32
	MaxHeight      uint32
}

type drmModeModeInfo struct {
	Clock      uint32
	HDisplay   uint16
	HSyncStart uint16
	HSyncEnd   uint16
	HTotal     uint16
	HSkew      uint16
	VDisplay   uint16
	VSyncStart uint16
	VSyncEnd   uint16
	VTotal     uint16
	VScan      uint16
	VRefresh   uint32
	Flags      uint32
	Type       uint32
	Name       [32]byte
}

type drmModeCRTC struct {
	SetConnectorsPtr uint64
	CountConnectors  uint32
	CRTCID           uint32
	FBID             uint32
	X                uint32
	Y                uint32
	GammaSize        uint32
	ModeValid        uint32
	Mode             drmModeModeInfo
}

type drmModeGetEncoder struct {
	EncoderID      uint32
	EncoderType    uint32
	CRTCID         uint32
	PossibleCRTCs  uint32
	PossibleClones uint32
}

type drmModeGetConnector struct {
	EncodersPtr     uint64
	ModesPtr        uint64
	PropsPtr        uint64
	PropValuesPtr   uint64
	CountModes      uint32
	CountProps      uint32
	CountEncoders   uint32
	EncoderID       uint32
	ConnectorID     uint32
	ConnectorType   uint32
	ConnectorTypeID uint32
	Connection      uint32
	MMWidth         uint32
	MMHeight        uint32
	Subpixel        uint32
	Pad             uint32
}

type drmModeFBCmd struct {
	FBID   uint32
	Width  uint32
	Height uint32
	Pitch  uint32
	BPP    uint32
	Depth  uint32
	Handle uint32
}

type drmModeFBCmd2 struct {
	FBID        uint32
	Width       uint32
	Height      uint32
	PixelFormat uint32
	Flags       uint32
	Handles     [4]uint32
	Pitches     [4]uint32
	Offsets     [4]uint32
	Modifier    [4]uint64
}

type drmModeCreateDumb struct {
	Height uint32
	Width  uint32
	BPP    uint32
	Flags  uint32
	Handle uint32
	Pitch  uint32
	Size   uint64
}

type drmModeMapDumb struct {
	Handle uint32
	Pad    uint32
	Offset uint64
}

type drmModeDestroyDumb struct {
	Handle uint32
}

type drmModeCRTCPageFlip struct {
	CRTCID   uint32
	FBID     uint32
	Flags    uint32
	Reserved uint32
	UserData uint64
}

type drmModeFBDirtyCmd struct {
	FBID     uint32
	Flags    uint32
	Color    uint32
	NumClips uint32
	ClipsPtr uint64
}

type dumbBuffer struct {
	handle uint32
	fbID   uint32
	width  int
	height int
	pitch  int
	size   uint64
	data   []byte
}

type drmSurface struct {
	fd        int
	device    string
	connName  string
	connID    uint32
	crtcID    uint32
	mode      drmModeModeInfo
	savedCRTC drmModeCRTC
	hasSaved  bool
	bufs      [2]dumbBuffer
	front     int
	crtcSet   bool
	useFlip   bool
}

func connectorTypeName(t uint32) string {
	switch t {
	case 1:
		return "VGA"
	case 2:
		return "DVI-I"
	case 3:
		return "DVI-D"
	case 4:
		return "DVI-A"
	case 10:
		return "DP"
	case 11:
		return "HDMI-A"
	case 12:
		return "HDMI-B"
	case 14:
		return "eDP"
	case 15:
		return "Virtual"
	case 16:
		return "DSI"
	case 18:
		return "Writeback"
	case 19:
		return "SPI"
	case 20:
		return "USB"
	default:
		return fmt.Sprintf("CONN-%d", t)
	}
}

func openPlatformSurface(opt Options) Surface {
	if opt.DisableDRM {
		log.Printf("drm: display output disabled via NASPANEL_DRM_DISABLE=1 (virtual mode)")
		return newVirtualSurface("disabled by config")
	}

	var candidates []string
	if strings.TrimSpace(opt.Device) != "" {
		candidates = []string{strings.TrimSpace(opt.Device)}
	} else {
		candidates = []string{"/dev/dri/card0", "/dev/dri/card1", "/dev/dri/card2"}
	}

	var lastErr error
	for _, dev := range candidates {
		if _, err := os.Stat(dev); err != nil {
			continue
		}
		s, err := openDRMSurface(dev, opt.Connector)
		if err == nil {
			log.Printf("drm: initialized %s connector=%s mode=%dx%d@%dHz pitch=%d",
				s.device, s.connName, s.mode.HDisplay, s.mode.VDisplay, s.mode.VRefresh, s.bufs[0].pitch)
			return s
		}
		lastErr = err
		log.Printf("drm: %s failed: %v", dev, err)
	}

	// Fallback to /dev/fb0 if DRM KMS unavailable
	if fb, err := openFBDevSurface("/dev/fb0"); err == nil {
		info := fb.Info()
		log.Printf("drm: falling back to fbdev %s mode=%dx%d pitch=%d", info.Device, info.NativeWidth, info.NativeHeight, info.Pitch)
		return fb
	} else if lastErr == nil {
		lastErr = err
	}

	msg := "no display device found"
	if lastErr != nil {
		msg = lastErr.Error()
	}
	log.Printf("drm: running in virtual display mode (%s)", msg)
	return newVirtualSurface(msg)
}

func openDRMSurface(device, preferConnector string) (*drmSurface, error) {
	fd, err := unix.Open(device, unix.O_RDWR|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", device, err)
	}
	ok := false
	defer func() {
		if !ok {
			_ = unix.Close(fd)
		}
	}()

	// Attempt to acquire DRM master (ignore EACCES if already master or non-root with video group).
	setMasterReq := ioc(drmIocNone, drmIoctlBase, 0x1e, 0)
	if err := ioctlNone(fd, setMasterReq); err != nil {
		log.Printf("drm: SET_MASTER on %s: %v (continuing)", device, err)
	}

	// 1. Query DRM resources
	getResReq := ioc(drmIocRW, drmIoctlBase, 0xA0, unsafe.Sizeof(drmModeCardRes{}))
	var res drmModeCardRes
	if err := ioctlPtr(fd, getResReq, unsafe.Pointer(&res)); err != nil {
		return nil, fmt.Errorf("GETRESOURCES: %w", err)
	}
	if res.CountConns == 0 || res.CountCRTCs == 0 {
		return nil, fmt.Errorf("no DRM connectors or CRTCs")
	}

	crtcs := make([]uint32, res.CountCRTCs)
	conns := make([]uint32, res.CountConns)
	encs := make([]uint32, max(1, int(res.CountEncoders)))
	fbs := make([]uint32, max(1, int(res.CountFBs)))

	res.CRTCIDPtr = uint64(uintptr(unsafe.Pointer(&crtcs[0])))
	res.ConnectorIDPtr = uint64(uintptr(unsafe.Pointer(&conns[0])))
	if res.CountEncoders > 0 {
		res.EncoderIDPtr = uint64(uintptr(unsafe.Pointer(&encs[0])))
	}
	if res.CountFBs > 0 {
		res.FBIDPtr = uint64(uintptr(unsafe.Pointer(&fbs[0])))
	}
	if err := ioctlPtr(fd, getResReq, unsafe.Pointer(&res)); err != nil {
		return nil, fmt.Errorf("GETRESOURCES(fill): %w", err)
	}

	// 2. Find connected connector with modes
	getConnReq := ioc(drmIocRW, drmIoctlBase, 0xA7, unsafe.Sizeof(drmModeGetConnector{}))
	var chosenConn drmModeGetConnector
	var chosenModes []drmModeModeInfo
	var chosenEncs []uint32
	var chosenName string
	found := false

	for _, cid := range conns {
		var conn drmModeGetConnector
		conn.ConnectorID = cid
		if err := ioctlPtr(fd, getConnReq, unsafe.Pointer(&conn)); err != nil {
			continue
		}
		if conn.Connection != drmModeConnected || conn.CountModes == 0 {
			continue
		}
		name := fmt.Sprintf("%s-%d", connectorTypeName(conn.ConnectorType), conn.ConnectorTypeID)
		if preferConnector != "" && !strings.EqualFold(preferConnector, name) {
			continue
		}
		modes := make([]drmModeModeInfo, conn.CountModes)
		connEncs := make([]uint32, max(1, int(conn.CountEncoders)))
		props := make([]uint32, max(1, int(conn.CountProps)))
		propVals := make([]uint64, max(1, int(conn.CountProps)))

		conn.ModesPtr = uint64(uintptr(unsafe.Pointer(&modes[0])))
		if conn.CountEncoders > 0 {
			conn.EncodersPtr = uint64(uintptr(unsafe.Pointer(&connEncs[0])))
		}
		if conn.CountProps > 0 {
			conn.PropsPtr = uint64(uintptr(unsafe.Pointer(&props[0])))
			conn.PropValuesPtr = uint64(uintptr(unsafe.Pointer(&propVals[0])))
		}
		if err := ioctlPtr(fd, getConnReq, unsafe.Pointer(&conn)); err != nil {
			continue
		}
		chosenConn = conn
		chosenModes = modes
		chosenEncs = connEncs[:conn.CountEncoders]
		chosenName = name
		found = true
		break
	}
	if !found {
		return nil, fmt.Errorf("no connected DRM connector found on %s", device)
	}

	// 3. Pick preferred mode (fallback modes[0])
	mode := chosenModes[0]
	for _, m := range chosenModes {
		if m.Type&drmModeTypePreferred != 0 {
			mode = m
			break
		}
	}

	// 4. Find CRTC for connector
	getEncReq := ioc(drmIocRW, drmIoctlBase, 0xA6, unsafe.Sizeof(drmModeGetEncoder{}))
	var crtcID uint32
	if chosenConn.EncoderID != 0 {
		var enc drmModeGetEncoder
		enc.EncoderID = chosenConn.EncoderID
		if err := ioctlPtr(fd, getEncReq, unsafe.Pointer(&enc)); err == nil && enc.CRTCID != 0 {
			crtcID = enc.CRTCID
		}
	}
	if crtcID == 0 {
		for _, eid := range chosenEncs {
			var enc drmModeGetEncoder
			enc.EncoderID = eid
			if err := ioctlPtr(fd, getEncReq, unsafe.Pointer(&enc)); err != nil {
				continue
			}
			for i, cid := range crtcs {
				if enc.PossibleCRTCs&(1<<uint(i)) != 0 {
					crtcID = cid
					break
				}
			}
			if crtcID != 0 {
				break
			}
		}
	}
	if crtcID == 0 {
		return nil, fmt.Errorf("no usable CRTC for connector %s", chosenName)
	}

	// 5. Save original CRTC to restore on shutdown
	getCRTCReq := ioc(drmIocRW, drmIoctlBase, 0xA1, unsafe.Sizeof(drmModeCRTC{}))
	var saved drmModeCRTC
	saved.CRTCID = crtcID
	hasSaved := ioctlPtr(fd, getCRTCReq, unsafe.Pointer(&saved)) == nil

	// 6. Create double-buffered dumb buffers
	s := &drmSurface{
		fd:        fd,
		device:    device,
		connName:  chosenName,
		connID:    chosenConn.ConnectorID,
		crtcID:    crtcID,
		mode:      mode,
		savedCRTC: saved,
		hasSaved:  hasSaved,
		front:     0,
		useFlip:   true,
	}

	for i := 0; i < 2; i++ {
		db, err := createDumbBuffer(fd, int(mode.HDisplay), int(mode.VDisplay))
		if err != nil {
			for j := 0; j < i; j++ {
				destroyDumbBuffer(fd, &s.bufs[j])
			}
			return nil, fmt.Errorf("create dumb buffer %d: %w", i, err)
		}
		s.bufs[i] = db
	}

	// Prime the CRTC immediately with buffer 0 (black) so we verify DRM master & modeset right at startup!
	if err := s.setCRTC(s.bufs[0].fbID); err != nil {
		for i := 0; i < 2; i++ {
			destroyDumbBuffer(fd, &s.bufs[i])
		}
		return nil, fmt.Errorf("initial SETCRTC: %w", err)
	}
	s.crtcSet = true
	ok = true
	return s, nil
}

func createDumbBuffer(fd, width, height int) (dumbBuffer, error) {
	createReq := ioc(drmIocRW, drmIoctlBase, 0xB2, unsafe.Sizeof(drmModeCreateDumb{}))
	var creq drmModeCreateDumb
	creq.Width = uint32(width)
	creq.Height = uint32(height)
	creq.BPP = 32
	if err := ioctlPtr(fd, createReq, unsafe.Pointer(&creq)); err != nil {
		return dumbBuffer{}, fmt.Errorf("CREATE_DUMB: %w", err)
	}

	// Register framebuffer with ADDFB2 (XR24), fallback to legacy ADDFB
	var fbID uint32
	addFB2Req := ioc(drmIocRW, drmIoctlBase, 0xB8, unsafe.Sizeof(drmModeFBCmd2{}))
	var fb2 drmModeFBCmd2
	fb2.Width = uint32(width)
	fb2.Height = uint32(height)
	fb2.PixelFormat = drmFormatXRGB8888
	fb2.Handles[0] = creq.Handle
	fb2.Pitches[0] = creq.Pitch
	fb2.Offsets[0] = 0
	if err := ioctlPtr(fd, addFB2Req, unsafe.Pointer(&fb2)); err == nil {
		fbID = fb2.FBID
	} else {
		addFBReq := ioc(drmIocRW, drmIoctlBase, 0xAE, unsafe.Sizeof(drmModeFBCmd{}))
		var fb1 drmModeFBCmd
		fb1.Width = uint32(width)
		fb1.Height = uint32(height)
		fb1.Pitch = creq.Pitch
		fb1.BPP = 32
		fb1.Depth = 24
		fb1.Handle = creq.Handle
		if err2 := ioctlPtr(fd, addFBReq, unsafe.Pointer(&fb1)); err2 != nil {
			destroyReq := ioc(drmIocRW, drmIoctlBase, 0xB4, unsafe.Sizeof(drmModeDestroyDumb{}))
			d := drmModeDestroyDumb{Handle: creq.Handle}
			_ = ioctlPtr(fd, destroyReq, unsafe.Pointer(&d))
			return dumbBuffer{}, fmt.Errorf("ADDFB2(%v) & ADDFB(%v)", err, err2)
		}
		fbID = fb1.FBID
	}

	// Map dumb buffer into userspace memory
	mapReq := ioc(drmIocRW, drmIoctlBase, 0xB3, unsafe.Sizeof(drmModeMapDumb{}))
	var mreq drmModeMapDumb
	mreq.Handle = creq.Handle
	if err := ioctlPtr(fd, mapReq, unsafe.Pointer(&mreq)); err != nil {
		rmFBReq := ioc(drmIocRW, drmIoctlBase, 0xAF, unsafe.Sizeof(fbID))
		_ = ioctlPtr(fd, rmFBReq, unsafe.Pointer(&fbID))
		destroyReq := ioc(drmIocRW, drmIoctlBase, 0xB4, unsafe.Sizeof(drmModeDestroyDumb{}))
		d := drmModeDestroyDumb{Handle: creq.Handle}
		_ = ioctlPtr(fd, destroyReq, unsafe.Pointer(&d))
		return dumbBuffer{}, fmt.Errorf("MAP_DUMB: %w", err)
	}

	data, err := unix.Mmap(fd, int64(mreq.Offset), int(creq.Size), unix.PROT_READ|unix.PROT_WRITE, unix.MAP_SHARED)
	if err != nil {
		rmFBReq := ioc(drmIocRW, drmIoctlBase, 0xAF, unsafe.Sizeof(fbID))
		_ = ioctlPtr(fd, rmFBReq, unsafe.Pointer(&fbID))
		destroyReq := ioc(drmIocRW, drmIoctlBase, 0xB4, unsafe.Sizeof(drmModeDestroyDumb{}))
		d := drmModeDestroyDumb{Handle: creq.Handle}
		_ = ioctlPtr(fd, destroyReq, unsafe.Pointer(&d))
		return dumbBuffer{}, fmt.Errorf("mmap dumb buffer: %w", err)
	}

	return dumbBuffer{
		handle: creq.Handle,
		fbID:   fbID,
		width:  width,
		height: height,
		pitch:  int(creq.Pitch),
		size:   creq.Size,
		data:   data,
	}, nil
}

func destroyDumbBuffer(fd int, db *dumbBuffer) {
	if db.data != nil {
		_ = unix.Munmap(db.data)
		db.data = nil
	}
	if db.fbID != 0 {
		rmFBReq := ioc(drmIocRW, drmIoctlBase, 0xAF, unsafe.Sizeof(db.fbID))
		_ = ioctlPtr(fd, rmFBReq, unsafe.Pointer(&db.fbID))
		db.fbID = 0
	}
	if db.handle != 0 {
		destroyReq := ioc(drmIocRW, drmIoctlBase, 0xB4, unsafe.Sizeof(drmModeDestroyDumb{}))
		d := drmModeDestroyDumb{Handle: db.handle}
		_ = ioctlPtr(fd, destroyReq, unsafe.Pointer(&d))
		db.handle = 0
	}
}

func (s *drmSurface) setCRTC(fbID uint32) error {
	setCRTCReq := ioc(drmIocRW, drmIoctlBase, 0xA2, unsafe.Sizeof(drmModeCRTC{}))
	connID := s.connID
	var crtc drmModeCRTC
	crtc.SetConnectorsPtr = uint64(uintptr(unsafe.Pointer(&connID)))
	crtc.CountConnectors = 1
	crtc.CRTCID = s.crtcID
	crtc.FBID = fbID
	crtc.ModeValid = 1
	crtc.Mode = s.mode
	return ioctlPtr(s.fd, setCRTCReq, unsafe.Pointer(&crtc))
}

func (s *drmSurface) Info() Info {
	return Info{
		Backend:      "drm",
		Device:       s.device,
		Connector:    s.connName,
		NativeWidth:  int(s.mode.HDisplay),
		NativeHeight: int(s.mode.VDisplay),
		RefreshHz:    int(s.mode.VRefresh),
		Pitch:        s.bufs[0].pitch,
	}
}

func (s *drmSurface) BackBuffer() ([]byte, int, int, int) {
	back := s.front ^ 1
	b := &s.bufs[back]
	return b.data, b.width, b.height, b.pitch
}

func (s *drmSurface) Flip() error {
	back := s.front ^ 1
	fbID := s.bufs[back].fbID

	// Notify dirty damage (harmless ENOSYS on drivers that don't need it, essential on USB/UDL)
	dirtyReq := ioc(drmIocRW, drmIoctlBase, 0xB1, unsafe.Sizeof(drmModeFBDirtyCmd{}))
	dirty := drmModeFBDirtyCmd{FBID: fbID}
	_ = ioctlPtr(s.fd, dirtyReq, unsafe.Pointer(&dirty))

	if s.useFlip && s.crtcSet {
		flipReq := ioc(drmIocRW, drmIoctlBase, 0xB0, unsafe.Sizeof(drmModeCRTCPageFlip{}))
		flip := drmModeCRTCPageFlip{
			CRTCID: s.crtcID,
			FBID:   fbID,
			Flags:  drmPageFlipEvent,
		}
		err := ioctlPtr(s.fd, flipReq, unsafe.Pointer(&flip))
		if err == unix.EBUSY {
			// Previous vblank flip still pending; drain once and retry
			pfd := []unix.PollFd{{Fd: int32(s.fd), Events: unix.POLLIN}}
			if n, perr := unix.Poll(pfd, 32); perr == nil && n > 0 {
				var evBuf [128]byte
				_, _ = unix.Read(s.fd, evBuf[:])
			}
			err = ioctlPtr(s.fd, flipReq, unsafe.Pointer(&flip))
		}
		if err == nil {
			// Wait up to 80ms for vsync flip completion event to drain cleanly
			pfd := []unix.PollFd{{Fd: int32(s.fd), Events: unix.POLLIN}}
			if n, perr := unix.Poll(pfd, 80); perr == nil && n > 0 {
				var evBuf [128]byte
				_, _ = unix.Read(s.fd, evBuf[:])
			}
			s.front = back
			return nil
		}
		// Only permanently disable page-flip if driver does not support it; transient errors fall back for this frame.
		if err == unix.ENOTSUP || err == unix.ENOSYS || err == unix.EINVAL || err == unix.EOPNOTSUPP {
			s.useFlip = false
		}
	}

	if err := s.setCRTC(fbID); err != nil {
		return err
	}
	s.crtcSet = true
	s.front = back
	return nil
}

func (s *drmSurface) Close() error {
	if s.hasSaved && s.savedCRTC.FBID != 0 {
		setCRTCReq := ioc(drmIocRW, drmIoctlBase, 0xA2, unsafe.Sizeof(drmModeCRTC{}))
		connID := s.connID
		restore := s.savedCRTC
		restore.SetConnectorsPtr = uint64(uintptr(unsafe.Pointer(&connID)))
		restore.CountConnectors = 1
		_ = ioctlPtr(s.fd, setCRTCReq, unsafe.Pointer(&restore))
	}
	for i := 0; i < 2; i++ {
		destroyDumbBuffer(s.fd, &s.bufs[i])
	}
	dropMasterReq := ioc(drmIocNone, drmIoctlBase, 0x1f, 0)
	_ = ioctlNone(s.fd, dropMasterReq)
	return unix.Close(s.fd)
}
