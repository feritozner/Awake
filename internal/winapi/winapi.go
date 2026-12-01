//go:build windows

package winapi

import (
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	// Cursor, input & display metrics
	procGetCursorPos              = user32.NewProc("GetCursorPos")
	procSendInput                 = user32.NewProc("SendInput")
	procGetSystemMetrics          = user32.NewProc("GetSystemMetrics")
	procSetProcessDpiAwarenessCtx = user32.NewProc("SetProcessDpiAwarenessContext")
	procSetProcessDPIAware        = user32.NewProc("SetProcessDPIAware")

	// Windowing, menus & icons
	ProcRegisterClassExW         = user32.NewProc("RegisterClassExW")
	ProcCreateWindowExW          = user32.NewProc("CreateWindowExW")
	ProcDefWindowProcW           = user32.NewProc("DefWindowProcW")
	ProcDestroyWindow            = user32.NewProc("DestroyWindow")
	ProcGetMessageW              = user32.NewProc("GetMessageW")
	ProcTranslateMessage         = user32.NewProc("TranslateMessage")
	ProcDispatchMessageW         = user32.NewProc("DispatchMessageW")
	ProcPostMessageW             = user32.NewProc("PostMessageW")
	ProcPostQuitMessage          = user32.NewProc("PostQuitMessage")
	ProcRegisterWindowMessageW   = user32.NewProc("RegisterWindowMessageW")
	ProcCreatePopupMenu          = user32.NewProc("CreatePopupMenu")
	ProcAppendMenuW              = user32.NewProc("AppendMenuW")
	ProcCheckMenuRadioItem       = user32.NewProc("CheckMenuRadioItem")
	ProcSetMenuDefaultItem       = user32.NewProc("SetMenuDefaultItem")
	ProcTrackPopupMenu           = user32.NewProc("TrackPopupMenu")
	ProcDestroyMenu              = user32.NewProc("DestroyMenu")
	ProcSetForegroundWindow      = user32.NewProc("SetForegroundWindow")
	ProcCreateIconFromResourceEx = user32.NewProc("CreateIconFromResourceEx")
	ProcCreateIconIndirect       = user32.NewProc("CreateIconIndirect")
	ProcDestroyIcon              = user32.NewProc("DestroyIcon")

	// System tray
	ProcShellNotifyIconW = shell32.NewProc("Shell_NotifyIconW")

	// GDI icon rendering
	ProcCreateDIBSection = gdi32.NewProc("CreateDIBSection")
	ProcCreateBitmap     = gdi32.NewProc("CreateBitmap")
	ProcDeleteObject     = gdi32.NewProc("DeleteObject")

	// Process & power management
	ProcGetModuleHandleW        = kernel32.NewProc("GetModuleHandleW")
	procCreateMutexW            = kernel32.NewProc("CreateMutexW")
	procCloseHandle             = kernel32.NewProc("CloseHandle")
	procSetThreadExecutionState = kernel32.NewProc("SetThreadExecutionState")
)

const (
	// Input constants
	inputMouse          = 0
	mouseEventfMove     = 0x0001
	mouseEventfAbsolute = 0x8000

	// System metrics
	smCxScreen = 0
	smCyScreen = 1

	// Execution state flags
	esContinuous      = 0x80000000
	esSystemRequired  = 0x00000001
	esDisplayRequired = 0x00000002

	// Window messages
	WMNull         = 0x0000
	WMDestroy      = 0x0002
	WMClose        = 0x0010
	WMApp          = 0x8000
	WMTrayCallback = WMApp + 1
	WMQuitApp      = WMApp + 2
	WMLButtonUp    = 0x0202
	WMRButtonUp    = 0x0205
	WMContextMenu  = 0x007B

	// Shell_NotifyIcon constants
	NIMAdd     = 0x00000000
	NIMModify  = 0x00000001
	NIMDelete  = 0x00000002
	NIFMessage = 0x00000001
	NIFIcon    = 0x00000002
	NIFTip     = 0x00000004

	// Menu flags
	MFByCommand    = 0x00000000
	MFString       = 0x00000000
	MFGrayed       = 0x00000001
	MFDisabled     = 0x00000002
	MFChecked      = 0x00000008
	MFPopup        = 0x00000010
	MFSeparator    = 0x00000800
	TPMLeftAlign   = 0x0000
	TPMBottomAlign = 0x0020
	TPMRightButton = 0x0002
	TPMNonotify    = 0x0080
	TPMReturnCmd   = 0x0100

	errorAlreadyExists syscall.Errno = 183
)

type Point struct {
	X, Y int32
}

type MouseInput struct {
	Dx          int32
	Dy          int32
	MouseData   uint32
	DwFlags     uint32
	Time        uint32
	DwExtraInfo uintptr
}

type Input struct {
	InputType uint32
	Mi        MouseInput
}

type GUID struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

type NotifyIconData struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UTimeoutVersion  uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         GUID
	HBalloonIcon     uintptr
}

type WndClassExW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type Msg struct {
	HWnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      Point
}

type BitmapInfoHeader struct {
	BiSize          uint32
	BiWidth         int32
	BiHeight        int32
	BiPlanes        uint16
	BiBitCount      uint16
	BiCompression   uint32
	BiSizeImage     uint32
	BiXPelsPerMeter int32
	BiYPelsPerMeter int32
	BiClrUsed       uint32
	BiClrImportant  uint32
}

type BitmapInfo struct {
	BmiHeader BitmapInfoHeader
	BmiColors [1]uint32
}

type IconInfo struct {
	FIcon    int32
	XHotspot uint32
	YHotspot uint32
	HbmMask  uintptr
	HbmColor uintptr
}

// EnableDPIAwareness ensures GetSystemMetrics and GetCursorPos operate in true physical pixels.
func EnableDPIAwareness() {
	if err := procSetProcessDpiAwarenessCtx.Find(); err == nil {
		// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = (DPI_AWARENESS_CONTEXT)-4
		ret, _, _ := procSetProcessDpiAwarenessCtx.Call(^uintptr(3))
		if ret != 0 {
			return
		}
	}
	if err := procSetProcessDPIAware.Find(); err == nil {
		procSetProcessDPIAware.Call()
	}
}

// AcquireSingleInstance creates a named mutex so only one instance of Awake runs at a time.
func AcquireSingleInstance() (uintptr, bool) {
	name, _ := syscall.UTF16PtrFromString("Local\\AwakeMouseSpinnerMutex")
	handle, _, err := procCreateMutexW.Call(0, 1, uintptr(unsafe.Pointer(name)))
	if handle == 0 {
		return 0, false
	}
	if err == errorAlreadyExists {
		procCloseHandle.Call(handle)
		return 0, false
	}
	return handle, true
}

func CloseHandle(handle uintptr) {
	if handle != 0 {
		procCloseHandle.Call(handle)
	}
}

func GetCursorPos() (Point, bool) {
	var p Point
	ret, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	return p, ret != 0
}

func GetPrimaryScreenSize() (int32, int32) {
	w, _, _ := procGetSystemMetrics.Call(smCxScreen)
	h, _, _ := procGetSystemMetrics.Call(smCyScreen)
	return int32(w), int32(h)
}

// MoveMouseAbsolute moves the cursor to exact physical pixel coordinates on the primary screen
// using SendInput so OS idle timers and applications register genuine hardware-like mouse input.
func MoveMouseAbsolute(x, y, screenW, screenH int32) {
	if screenW <= 0 || screenH <= 0 {
		return
	}
	normX := int32((int64(x)*65536 + int64(screenW)/2) / int64(screenW))
	normY := int32((int64(y)*65536 + int64(screenH)/2) / int64(screenH))

	in := Input{
		InputType: inputMouse,
		Mi: MouseInput{
			Dx:      normX,
			Dy:      normY,
			DwFlags: mouseEventfMove | mouseEventfAbsolute,
		},
	}
	procSendInput.Call(1, uintptr(unsafe.Pointer(&in)), unsafe.Sizeof(in))
}

func PreventSystemSleep(enable bool) {
	if enable {
		procSetThreadExecutionState.Call(esContinuous | esSystemRequired | esDisplayRequired)
	} else {
		procSetThreadExecutionState.Call(esContinuous)
	}
}
