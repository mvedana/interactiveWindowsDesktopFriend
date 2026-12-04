//go:build windows

package pet

import (
	"bytes"
	"fmt"
	"image"
	_ "image/png"
	"math"
	"math/rand"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

const (
	wmDestroy        = 0x0002
	wmSettingChange  = 0x001A
	wmDisplayChange  = 0x007E
	wmCommand        = 0x0111
	wmTimer          = 0x0113
	wmMouseMove      = 0x0200
	wmLButtonDown    = 0x0201
	wmLButtonUp      = 0x0202
	wmRButtonUp      = 0x0205
	wmLButtonDblClk  = 0x0203
	wmCaptureChanged = 0x0215
	wmApp            = 0x8000

	wsPopup     = 0x80000000
	wsExLayered = 0x00080000
	wsExToolWin = 0x00000080
	wsExTopmost = 0x00000008

	swHide      = 0
	swShow      = 5
	swpMoveOnly = 0x0015 // SWP_NOSIZE | SWP_NOZORDER | SWP_NOACTIVATE

	csHRedraw    = 0x0002
	csVRedraw    = 0x0001
	csDblClks    = 0x0008
	cwUseDefault = 0x80000000

	nifMessage = 0x00000001
	nifIcon    = 0x00000002
	nifTip     = 0x00000004
	nimAdd     = 0x00000000
	nimDelete  = 0x00000002

	mfString    = 0x00000000
	mfChecked   = 0x00000008
	mfSeparator = 0x00000800

	tpmRightButton = 0x0002
	tpmReturnCmd   = 0x0100

	monitorDefaultToNearest = 0x00000002

	dibRGBColors = 0
	biRGB        = 0
	ulwAlpha     = 0x00000002
	acSrcAlpha   = 0x01

	errorAlreadyExists = 183
	hgdiError          = ^uintptr(0)
)

const (
	menuPause = 100 + iota
	menuSmall
	menuMedium
	menuLarge
	menuFollow
	menuExtra
	menuSleep
	menuMoveMonitor
	menuReact
	menuHide
	menuExit
)

type point struct {
	X int32
	Y int32
}

type size struct {
	CX int32
	CY int32
}

type rect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
	Private uint32
}

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	Menu       *uint16
	Class      *uint16
	IconSmall  uintptr
}

type monitorInfo struct {
	Size    uint32
	Monitor rect
	Work    rect
	Flags   uint32
}

type bitmapInfoHeader struct {
	Size         uint32
	Width        int32
	Height       int32
	Planes       uint16
	Bits         uint16
	Compression  uint32
	ImageSize    uint32
	XPels        int32
	YPels        int32
	ClrUsed      uint32
	ClrImportant uint32
}

type bitmapInfo struct {
	Header bitmapInfoHeader
	Colors [1]uint32
}

type notifyIconData struct {
	Size        uint32
	Hwnd        uintptr
	ID          uint32
	Flags       uint32
	Callback    uint32
	Icon        uintptr
	Tip         [128]uint16
	State       uint32
	StateMask   uint32
	Info        [256]uint16
	Version     uint32
	InfoTitle   [64]uint16
	InfoFlags   uint32
	GUID        [16]byte
	BalloonIcon uintptr
}

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	procRegisterClassExW       = user32.NewProc("RegisterClassExW")
	procUnregisterClassW       = user32.NewProc("UnregisterClassW")
	procCreateWindowExW        = user32.NewProc("CreateWindowExW")
	procDefWindowProcW         = user32.NewProc("DefWindowProcW")
	procDestroyWindow          = user32.NewProc("DestroyWindow")
	procShowWindow             = user32.NewProc("ShowWindow")
	procSetWindowPos           = user32.NewProc("SetWindowPos")
	procSetTimer               = user32.NewProc("SetTimer")
	procKillTimer              = user32.NewProc("KillTimer")
	procGetMessageW            = user32.NewProc("GetMessageW")
	procTranslateMessage       = user32.NewProc("TranslateMessage")
	procDispatchMessageW       = user32.NewProc("DispatchMessageW")
	procPostQuitMessage        = user32.NewProc("PostQuitMessage")
	procLoadCursorW            = user32.NewProc("LoadCursorW")
	procLoadIconW              = user32.NewProc("LoadIconW")
	procCreateIconIndirect     = user32.NewProc("CreateIconIndirect")
	procDestroyIcon            = user32.NewProc("DestroyIcon")
	procCreatePopupMenu        = user32.NewProc("CreatePopupMenu")
	procAppendMenuW            = user32.NewProc("AppendMenuW")
	procTrackPopupMenu         = user32.NewProc("TrackPopupMenu")
	procDestroyMenu            = user32.NewProc("DestroyMenu")
	procSetForegroundWindow    = user32.NewProc("SetForegroundWindow")
	procGetCursorPos           = user32.NewProc("GetCursorPos")
	procMonitorFromPoint       = user32.NewProc("MonitorFromPoint")
	procMonitorFromWindow      = user32.NewProc("MonitorFromWindow")
	procGetMonitorInfoW        = user32.NewProc("GetMonitorInfoW")
	procGetDC                  = user32.NewProc("GetDC")
	procReleaseDC              = user32.NewProc("ReleaseDC")
	procUpdateLayeredWindow    = user32.NewProc("UpdateLayeredWindow")
	procSetProcessDPIAware     = user32.NewProc("SetProcessDPIAware")
	procSetProcessDpiContext   = user32.NewProc("SetProcessDpiAwarenessContext")
	procRegisterWindowMessageW = user32.NewProc("RegisterWindowMessageW")
	procMessageBoxW            = user32.NewProc("MessageBoxW")

	procCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	procCreateBitmap       = gdi32.NewProc("CreateBitmap")
	procCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	procSelectObject       = gdi32.NewProc("SelectObject")
	procDeleteObject       = gdi32.NewProc("DeleteObject")
	procDeleteDC           = gdi32.NewProc("DeleteDC")

	procShellNotifyIconW = shell32.NewProc("Shell_NotifyIconW")

	procGetModuleHandleW  = kernel32.NewProc("GetModuleHandleW")
	procCreateMutexW      = kernel32.NewProc("CreateMutexW")
	procCloseHandle       = kernel32.NewProc("CloseHandle")
	procGetLastError      = kernel32.NewProc("GetLastError")
	procOutputDebugString = kernel32.NewProc("OutputDebugStringW")
)

var (
	application    *petApp
	taskbarCreated uint32
)

type dibRenderer struct {
	dc          uintptr
	bitmap      uintptr
	oldBitmap   uintptr
	bits        unsafe.Pointer
	side        int
	retryAfter  time.Time
	lastMessage string
}

func createDIB(side int) (uintptr, unsafe.Pointer) {
	info := bitmapInfo{}
	info.Header.Size = uint32(unsafe.Sizeof(info.Header))
	info.Header.Width = int32(side)
	info.Header.Height = -int32(side)
	info.Header.Planes = 1
	info.Header.Bits = 32
	info.Header.Compression = biRGB

	var bits unsafe.Pointer
	bitmap, _, _ := procCreateDIBSection.Call(
		0,
		uintptr(unsafe.Pointer(&info)),
		dibRGBColors,
		uintptr(unsafe.Pointer(&bits)),
		0,
		0,
	)
	if bitmap == 0 || bits == nil {
		if bitmap != 0 {
			procDeleteObject.Call(bitmap)
		}
		return 0, nil
	}
	return bitmap, bits
}

func (r *dibRenderer) create(side int) bool {
	if side <= 0 {
		return false
	}
	if r.dc != 0 && r.bitmap != 0 && r.bits != nil && r.side == side {
		return true
	}
	if time.Now().Before(r.retryAfter) {
		return false
	}

	newDC, _, _ := procCreateCompatibleDC.Call(0)
	if newDC == 0 {
		r.fail("CreateCompatibleDC")
		return false
	}
	newBitmap, newBits := createDIB(side)
	if newBitmap == 0 {
		procDeleteDC.Call(newDC)
		r.fail("CreateDIBSection")
		return false
	}

	newOld, _, _ := procSelectObject.Call(newDC, newBitmap)
	if newOld == 0 || newOld == hgdiError {
		procDeleteObject.Call(newBitmap)
		procDeleteDC.Call(newDC)
		r.fail("SelectObject")
		return false
	}

	// Build the replacement first. The currently displayed DIB remains valid if
	// Windows has a transient allocation problem during a resize.
	r.dispose()
	r.dc = newDC
	r.bitmap = newBitmap
	r.oldBitmap = newOld
	r.bits = newBits
	r.side = side
	r.retryAfter = time.Time{}
	r.lastMessage = ""
	return true
}

func (r *dibRenderer) fail(operation string) {
	code, _, _ := procGetLastError.Call()
	r.retryAfter = time.Now().Add(time.Second)
	message := fmt.Sprintf("%s: errore in %s (Win32 %d). Il disegno verrà ritentato.\n", "Desktop Friend", operation, code)
	if message != r.lastMessage {
		procOutputDebugString.Call(uintptr(unsafe.Pointer(utf16(message))))
		r.lastMessage = message
	}
}

func (r *dibRenderer) dispose() {
	if r.dc != 0 && r.oldBitmap != 0 {
		previous, _, _ := procSelectObject.Call(r.dc, r.oldBitmap)
		if previous == 0 || previous == hgdiError {
			// Destroy the DC first if Windows could not deselect the bitmap.
			procDeleteDC.Call(r.dc)
			r.dc = 0
		}
	}
	// A memory DC must be destroyed with DeleteDC. A bitmap must be destroyed
	// with DeleteObject, and only after it is no longer selected in the DC.
	if r.bitmap != 0 {
		procDeleteObject.Call(r.bitmap)
	}
	if r.dc != 0 {
		procDeleteDC.Call(r.dc)
	}
	r.dc = 0
	r.bitmap = 0
	r.oldBitmap = 0
	r.bits = nil
	r.side = 0
}

func (r *dibRenderer) draw(hwnd uintptr, frame image.Image, x, y, side int, mirror bool) bool {
	if frame == nil || time.Now().Before(r.retryAfter) || !r.create(side) {
		return false
	}

	pixels := unsafe.Slice((*byte)(r.bits), side*side*4)
	bounds := frame.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	for dy := 0; dy < side; dy++ {
		sy := bounds.Min.Y + (dy*height)/side
		for dx := 0; dx < side; dx++ {
			sxIndex := dx
			if mirror {
				sxIndex = side - 1 - dx
			}
			sx := bounds.Min.X + (sxIndex*width)/side
			r16, g16, b16, a16 := frame.At(sx, sy).RGBA()
			i := (dy*side + dx) * 4
			pixels[i+0] = byte(b16 >> 8)
			pixels[i+1] = byte(g16 >> 8)
			pixels[i+2] = byte(r16 >> 8)
			pixels[i+3] = byte(a16 >> 8)
		}
	}

	screenDC, _, _ := procGetDC.Call(0)
	if screenDC == 0 {
		r.fail("GetDC")
		return false
	}
	// A screen DC is borrowed with GetDC and must be returned with ReleaseDC;
	// DeleteDC is only for the compatible memory DC owned by dibRenderer.
	defer procReleaseDC.Call(0, screenDC)

	destination := point{X: int32(x), Y: int32(y)}
	dimensions := size{CX: int32(side), CY: int32(side)}
	source := point{}
	blend := uint32(255)<<16 | uint32(acSrcAlpha)<<24
	ok, _, _ := procUpdateLayeredWindow.Call(
		hwnd,
		screenDC,
		uintptr(unsafe.Pointer(&destination)),
		uintptr(unsafe.Pointer(&dimensions)),
		r.dc,
		uintptr(unsafe.Pointer(&source)),
		0,
		uintptr(unsafe.Pointer(&blend)),
		ulwAlpha,
	)
	runtime.KeepAlive(frame)
	if ok == 0 {
		r.fail("UpdateLayeredWindow")
		return false
	}
	r.retryAfter = time.Time{}
	r.lastMessage = ""
	return true
}

type renderedPose struct {
	x, y, side, frame int
	mode              string
	mirror            bool
}

type spriteFrame struct {
	image  image.Image
	bottom float64
}

func visibleBottom(frame image.Image) float64 {
	bounds := frame.Bounds()
	for y := bounds.Max.Y - 1; y >= bounds.Min.Y; y-- {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			_, _, _, alpha := frame.At(x, y).RGBA()
			if alpha >= 0x4000 {
				return float64(y+1-bounds.Min.Y) / float64(bounds.Dy())
			}
		}
	}
	return 0
}

type petApp struct {
	motion
	config    Config
	perch     windowPerch
	drag      petDrag
	hwnd      uintptr
	icon      uintptr
	frames    map[string][4]spriteFrame
	renderer  dibRenderer
	lastPose  renderedPose
	poseValid bool
	lastTick  time.Time
	paused    bool
	hidden    bool
	nid       notifyIconData
	mutex     uintptr
}

func loadFrames(readFrame FrameSource) (map[string][4]spriteFrame, error) {
	modes := []string{"idle", "walk", "run", "sit", "sleep", "jump", "stretch", "play"}
	result := make(map[string][4]spriteFrame, len(modes))
	for _, mode := range modes {
		var animation [4]spriteFrame
		for i := 0; i < 4; i++ {
			path := fmt.Sprintf("frames/%s_%d.png", mode, i)
			data, err := readFrame(path)
			if err != nil {
				return nil, fmt.Errorf("Impossibile aprire il fotogramma %s.", path)
			}
			decoded, _, err := image.Decode(bytes.NewReader(data))
			if err != nil {
				return nil, fmt.Errorf("Impossibile leggere il fotogramma %s.", path)
			}
			animation[i] = spriteFrame{image: decoded, bottom: visibleBottom(decoded)}
		}
		result[mode] = animation
	}
	return result, nil
}

func (p *petApp) currentWorkArea() rect {
	monitor, _, _ := procMonitorFromWindow.Call(p.hwnd, monitorDefaultToNearest)
	if monitor == 0 {
		return rect{Right: 1920, Bottom: 1080}
	}
	info := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	ok, _, _ := procGetMonitorInfoW.Call(monitor, uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return rect{Right: 1920, Bottom: 1080}
	}
	return info.Work
}

func mouse() (point, bool) {
	var cursor point
	ok, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&cursor)))
	return cursor, ok != 0
}

func workAreaAt(cursor point) rect {
	packed := uintptr(uint64(uint32(cursor.X)) | uint64(uint32(cursor.Y))<<32)
	monitor, _, _ := procMonitorFromPoint.Call(packed, monitorDefaultToNearest)
	info := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	if monitor != 0 {
		if ok, _, _ := procGetMonitorInfoW.Call(monitor, uintptr(unsafe.Pointer(&info))); ok != 0 {
			return info.Work
		}
	}
	return rect{Right: 1920, Bottom: 1080}
}

func (p *petApp) tick(now time.Time) {
	previous := p.lastTick
	p.lastTick = now
	if p.hidden || p.drag.pressed {
		return
	}
	if p.perch.active() {
		p.tickPerch(now, bounded(now.Sub(previous).Seconds(), 0, .075))
	} else if !p.paused && !previous.IsZero() {
		cursor, ok := p.trackingCursor()
		p.step(now.Sub(previous).Seconds(), cursor, ok, workAreaAt, rand.Float64)
	}
	p.render()
}

func (p *petApp) currentPose() renderedPose {
	frame := p.animation()
	side := p.side
	if p.perch.support.hwnd != 0 {
		_, _, side = p.perchLimits()
	}
	offset := float64(side) * p.config.FeetOffset
	if p.drag.active || p.perch.active() || (!p.extra && p.mode != "jump") {
		// In the locked mode, align the visible artwork instead of its transparent canvas.
		if bottom := p.frames[p.mode][frame].bottom; bottom > 0 {
			offset = math.Ceil(float64(side) * bottom)
		}
	}
	return renderedPose{
		x:    int(math.Round(p.x - float64(side)/2)),
		y:    int(math.Round(p.y - offset)),
		side: side, frame: frame, mode: p.mode, mirror: p.mirror,
	}
}

func (p *petApp) trackingCursor() (point, bool) {
	if !p.followMouse {
		return point{}, false
	}
	cursor, ok := mouse()
	return cursor, ok && !p.pointerOverCharacter(cursor)
}

func (p *petApp) pointerOverCharacter(cursor point) bool {
	pose := p.currentPose()
	if p.poseValid {
		pose = p.lastPose
	}
	x, y := int(cursor.X), int(cursor.Y)
	return x >= pose.x && x < pose.x+pose.side && y >= pose.y && y < pose.y+pose.side
}

func (p *petApp) render() {
	if p.hidden || p.hwnd == 0 {
		return
	}
	pose := p.currentPose()
	if p.poseValid {
		if pose == p.lastPose {
			return
		}
		if pose.side == p.lastPose.side && pose.mode == p.lastPose.mode &&
			pose.frame == p.lastPose.frame && pose.mirror == p.lastPose.mirror {
			ok, _, _ := procSetWindowPos.Call(p.hwnd, 0, uintptr(pose.x), uintptr(pose.y), 0, 0, swpMoveOnly)
			if ok != 0 {
				p.lastPose = pose
				return
			}
		}
	}
	if p.renderer.draw(p.hwnd, p.frames[pose.mode][pose.frame].image, pose.x, pose.y, pose.side, pose.mirror) {
		p.lastPose, p.poseValid = pose, true
	}
}

func (p *petApp) react() {
	if p.hidden {
		p.toggleHidden()
	}
	p.motion.react()
	if p.perch.support.hwnd != 0 {
		p.perch.reacting = true
	}
	p.render()
}

func (p *petApp) sleepOnTaskbar() {
	p.perch = windowPerch{}
	p.x = bounded(p.x, p.left(), p.right())
	p.y = p.floor()
	p.vx, p.vy = 0, 0
	p.sleepOnArrival = false
	p.change("sleep", 40)
	p.render()
}

func (p *petApp) resize(side int) {
	if side <= 0 || side == p.side {
		return
	}
	p.side = side
	if p.perch.support.hwnd != 0 {
		p.fitOnPerch()
	} else if p.perch.falling {
		p.x = bounded(p.x, p.left(), p.right())
	} else if p.extra {
		p.x = bounded(p.x, p.left(), p.right())
		p.targetX = bounded(p.targetX, p.left(), p.right())
		p.y = bounded(p.y, p.ceiling(), p.floor())
		p.targetY = bounded(p.targetY, p.ceiling(), p.floor())
	} else {
		p.x = bounded(p.x, p.left(), p.right())
		p.targetX = bounded(p.targetX, p.left(), p.right())
		p.pinToFloor()
	}
	p.poseValid = false
	p.render()
}

func (p *petApp) moveToCursorMonitor() {
	p.perch = windowPerch{}
	cursor, ok := mouse()
	if ok {
		p.area = workAreaAt(cursor)
		p.x = bounded(float64(cursor.X), p.left(), p.right())
	} else {
		p.area = p.currentWorkArea()
		p.x = (p.left() + p.right()) / 2
	}
	p.y = p.floor()
	p.targetX, p.targetY = p.x, p.y
	p.vx, p.vy = 0, 0
	p.sleepOnArrival = false
	p.render()
}

func (p *petApp) toggleHidden() {
	p.hidden = !p.hidden
	if p.hidden {
		procShowWindow.Call(p.hwnd, swHide)
	} else {
		procShowWindow.Call(p.hwnd, swShow)
		p.lastTick = time.Now()
		p.poseValid = false
		p.render()
	}
}

func (p *petApp) addTray() {
	p.nid = notifyIconData{}
	p.nid.Size = uint32(unsafe.Sizeof(p.nid))
	p.nid.Hwnd = p.hwnd
	p.nid.ID = 1
	p.nid.Flags = nifMessage | nifIcon | nifTip
	p.nid.Callback = wmApp + 1
	p.nid.Icon = p.icon
	tip, _ := syscall.UTF16FromString(p.config.Title + " - clic destro per le opzioni")
	copy(p.nid.Tip[:], tip)
	procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&p.nid)))
}

func (p *petApp) removeTray() {
	if p.nid.Hwnd != 0 {
		procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&p.nid)))
		p.nid = notifyIconData{}
	}
}

func menuFlags(checked bool) uintptr {
	if checked {
		return mfString | mfChecked
	}
	return mfString
}

func appendMenu(menu uintptr, flags uintptr, id uintptr, label string) {
	procAppendMenuW.Call(menu, flags, id, uintptr(unsafe.Pointer(utf16(label))))
}

func (p *petApp) popup() {
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)

	pauseLabel := "Metti in pausa"
	if p.paused {
		pauseLabel = "Riprendi"
	}
	appendMenu(menu, mfString, menuPause, pauseLabel)
	appendMenu(menu, mfSeparator, 0, "")
	appendMenu(menu, menuFlags(p.side == p.config.SmallSize), menuSmall, "Dimensione piccola")
	appendMenu(menu, menuFlags(p.side == p.config.MediumSize), menuMedium, "Dimensione media")
	appendMenu(menu, menuFlags(p.side == p.config.LargeSize), menuLarge, "Dimensione grande")
	appendMenu(menu, mfSeparator, 0, "")
	appendMenu(menu, menuFlags(p.followMouse), menuFollow, "Segui sempre il puntatore")
	appendMenu(menu, menuFlags(p.extra), menuExtra, "Consenti movimento sopra la barra")
	appendMenu(menu, mfString, menuSleep, "Dormi sulla barra delle applicazioni")
	appendMenu(menu, mfString, menuMoveMonitor, "Sposta sul monitor del puntatore")
	appendMenu(menu, mfString, menuReact, "Gioca / Reagisci")
	appendMenu(menu, mfSeparator, 0, "")
	visibilityLabel := "Nascondi personaggio"
	if p.hidden {
		visibilityLabel = "Mostra personaggio"
	}
	appendMenu(menu, mfString, menuHide, visibilityLabel)
	appendMenu(menu, mfString, menuExit, "Esci")

	var cursor point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&cursor)))
	procSetForegroundWindow.Call(p.hwnd)
	command, _, _ := procTrackPopupMenu.Call(menu, tpmRightButton|tpmReturnCmd, uintptr(cursor.X), uintptr(cursor.Y), 0, p.hwnd, 0)
	p.command(int(command))
}

func (p *petApp) command(command int) {
	switch command {
	case menuPause:
		p.paused = !p.paused
		p.lastTick = time.Now()
	case menuSmall:
		p.resize(p.config.SmallSize)
	case menuMedium:
		p.resize(p.config.MediumSize)
	case menuLarge:
		p.resize(p.config.LargeSize)
	case menuFollow:
		p.followMouse = !p.followMouse
		if !p.followMouse && !p.perch.active() {
			p.change("idle", 2)
		}
	case menuExtra:
		if p.drag.active || p.perch.active() {
			p.extra = !p.extra
		} else {
			p.setVerticalMovement(!p.extra)
		}
		p.render()
	case menuSleep:
		p.sleepOnTaskbar()
	case menuMoveMonitor:
		p.moveToCursorMonitor()
	case menuReact:
		p.react()
	case menuHide:
		p.toggleHidden()
	case menuExit:
		procDestroyWindow.Call(p.hwnd)
	}
}

func lowWord(value uintptr) int {
	return int(value & 0xffff)
}

func wndProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	if application != nil && taskbarCreated != 0 && message == taskbarCreated {
		application.addTray()
		return 0
	}
	if application == nil {
		result, _, _ := procDefWindowProcW.Call(hwnd, uintptr(message), wParam, lParam)
		return result
	}

	switch message {
	case wmTimer:
		application.tick(time.Now())
		return 0
	case wmLButtonDown, wmLButtonDblClk:
		if cursor, ok := mouse(); ok {
			application.pressCharacter(cursor)
			procSetCapture.Call(hwnd)
			if capture, _, _ := procGetCapture.Call(); capture != hwnd {
				application.drag = petDrag{}
			}
		}
		return 0
	case wmMouseMove:
		if application.drag.pressed {
			if cursor, ok := mouse(); ok {
				application.dragCharacter(cursor)
			}
		}
		return 0
	case wmLButtonUp:
		if application.drag.pressed {
			cursor, ok := mouse()
			if !ok {
				cursor = application.drag.start
			}
			application.releaseCharacter(cursor)
			procReleaseCapture.Call()
		} else {
			application.react()
		}
		return 0
	case wmCaptureChanged:
		if application.drag.active {
			application.beginFall(0)
		}
		application.drag = petDrag{}
		return 0
	case wmRButtonUp:
		application.popup()
		return 0
	case wmCommand:
		application.command(lowWord(wParam))
		return 0
	case wmDisplayChange, wmSettingChange:
		if application.perch.active() || application.drag.active {
			application.area = workAreaAt(point{X: int32(application.x), Y: int32(application.y)})
		} else {
			application.moveToCursorMonitor()
		}
		return 0
	case wmApp + 1:
		switch uint32(lParam) {
		case wmRButtonUp:
			application.popup()
		case wmLButtonDblClk:
			if application.hidden {
				application.toggleHidden()
			} else {
				application.react()
			}
		}
		return 0
	case wmDestroy:
		procKillTimer.Call(hwnd, 1)
		application.removeTray()
		application.hwnd = 0
		application.renderer.dispose()
		if application.mutex != 0 {
			procCloseHandle.Call(application.mutex)
			application.mutex = 0
		}
		procPostQuitMessage.Call(0)
		return 0
	}

	result, _, _ := procDefWindowProcW.Call(hwnd, uintptr(message), wParam, lParam)
	return result
}

func utf16(value string) *uint16 {
	result, _ := syscall.UTF16PtrFromString(value)
	return result
}

func showStartupError(title string, err error) {
	procMessageBoxW.Call(0, uintptr(unsafe.Pointer(utf16(err.Error()))), uintptr(unsafe.Pointer(utf16("Errore di "+title))), 0x10)
}

// Run opens the selected desktop character and handles its Windows messages.
func Run(cfg Config, readFrame FrameSource) {
	runtime.LockOSThread()
	procSetProcessDpiContext.Call(^uintptr(3)) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 (-4)
	procSetProcessDPIAware.Call()

	mutex, _, mutexError := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(utf16(cfg.MutexName))))
	if mutex == 0 {
		return
	}
	if mutexError == syscall.Errno(errorAlreadyExists) {
		procCloseHandle.Call(mutex)
		return
	}

	frames, err := loadFrames(readFrame)
	if err != nil {
		procCloseHandle.Call(mutex)
		showStartupError(cfg.Title, err)
		return
	}

	instance, _, _ := procGetModuleHandleW.Call(0)
	cursor, _, _ := procLoadCursorW.Call(0, 32649)
	icon := makeCharacterIcon(frames["sit"][0].image)
	if icon != 0 {
		defer procDestroyIcon.Call(icon)
	} else {
		icon, _, _ = procLoadIconW.Call(0, 32512)
	}
	className := utf16(cfg.WindowClass)
	class := wndClassEx{
		Size:      uint32(unsafe.Sizeof(wndClassEx{})),
		Style:     csHRedraw | csVRedraw | csDblClks,
		WndProc:   syscall.NewCallback(wndProc),
		Instance:  instance,
		Icon:      icon,
		IconSmall: icon,
		Cursor:    cursor,
		Class:     className,
	}
	if atom, _, _ := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&class))); atom == 0 {
		procCloseHandle.Call(mutex)
		showStartupError(cfg.Title, fmt.Errorf("Impossibile registrare la finestra del personaggio."))
		return
	}
	defer func() {
		procUnregisterClassW.Call(uintptr(unsafe.Pointer(className)), instance)
	}()

	application = &petApp{
		config:   cfg,
		motion:   motion{side: cfg.MediumSize, mode: "idle", until: 2.5, extra: cfg.RoamByDefault, human: cfg.Human},
		frames:   frames,
		mutex:    mutex,
		icon:     icon,
		lastTick: time.Now(),
	}

	hwnd, _, _ := procCreateWindowExW.Call(
		wsExLayered|wsExToolWin|wsExTopmost,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(utf16(cfg.Title))),
		wsPopup,
		cwUseDefault,
		cwUseDefault,
		uintptr(cfg.MediumSize),
		uintptr(cfg.MediumSize),
		0,
		0,
		instance,
		0,
	)
	if hwnd == 0 {
		procCloseHandle.Call(mutex)
		application = nil
		showStartupError(cfg.Title, fmt.Errorf("Impossibile creare la finestra del personaggio."))
		return
	}
	application.hwnd = hwnd
	defer func() {
		if application.hwnd != 0 {
			procDestroyWindow.Call(application.hwnd)
		}
	}()
	application.moveToCursorMonitor()
	application.lastTick = time.Now()
	application.addTray()
	taskbarCreatedValue, _, _ := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(utf16("TaskbarCreated"))))
	taskbarCreated = uint32(taskbarCreatedValue)
	procSetTimer.Call(hwnd, 1, 16, 0)
	procShowWindow.Call(hwnd, swShow)
	application.render()

	var message msg
	for {
		result, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&message)), 0, 0, 0)
		if int32(result) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&message)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&message)))
	}
}
