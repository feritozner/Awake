//go:build windows

package tray

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"awake/internal/config"
	"awake/internal/spinner"
	"awake/internal/winapi"
)

const (
	menuCmdStart       = 1001
	menuCmdStop        = 1002
	menuCmdExit        = 1003
	menuCmdTimeoutBase = 2000

	trayIconID = 1

	errorClassAlreadyExists syscall.Errno = 1410
)

type App struct {
	spinner          *spinner.Spinner
	cancel           context.CancelFunc
	mu               sync.Mutex
	hwnd             uintptr
	quitRequested    bool
	iconActive       uintptr
	iconStopped      uintptr
	wmTaskbarCreated uint32
}

var activeTrayApp *App

func New(sp *spinner.Spinner, cancel context.CancelFunc) *App {
	return &App{
		spinner: sp,
		cancel:  cancel,
	}
}

func (t *App) getHWND() uintptr {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.hwnd
}

func (t *App) RequestQuit() {
	t.mu.Lock()
	t.quitRequested = true
	hwnd := t.hwnd
	t.mu.Unlock()

	if hwnd != 0 {
		winapi.ProcPostMessageW.Call(hwnd, winapi.WMQuitApp, 0, 0)
	}
}

func (t *App) Run() error {
	t.mu.Lock()
	if t.quitRequested {
		t.mu.Unlock()
		t.cancel()
		return nil
	}
	t.mu.Unlock()

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	activeTrayApp = t

	t.iconActive = CreateTrayIcon(true)
	t.iconStopped = CreateTrayIcon(false)
	defer func() {
		if t.iconActive != 0 {
			winapi.ProcDestroyIcon.Call(t.iconActive)
		}
		if t.iconStopped != 0 {
			winapi.ProcDestroyIcon.Call(t.iconStopped)
		}
	}()

	taskbarMsgName, _ := syscall.UTF16PtrFromString("TaskbarCreated")
	msgID, _, _ := winapi.ProcRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(taskbarMsgName)))
	t.wmTaskbarCreated = uint32(msgID)

	hInstance, _, _ := winapi.ProcGetModuleHandleW.Call(0)
	className, _ := syscall.UTF16PtrFromString("AwakeSystemTrayWindowClass")
	wndTitle, _ := syscall.UTF16PtrFromString("Awake")

	wcx := winapi.WndClassExW{
		CbSize:        uint32(unsafe.Sizeof(winapi.WndClassExW{})),
		LpfnWndProc:   syscall.NewCallback(trayWndProc),
		HInstance:     hInstance,
		HIcon:         t.iconActive,
		HIconSm:       t.iconActive,
		LpszClassName: className,
	}

	if atom, _, err := winapi.ProcRegisterClassExW.Call(uintptr(unsafe.Pointer(&wcx))); atom == 0 && err != errorClassAlreadyExists {
		return err
	}

	hwnd, _, err := winapi.ProcCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(wndTitle)),
		0,
		0, 0, 0, 0,
		0, 0, hInstance, 0,
	)
	if hwnd == 0 {
		return err
	}

	t.mu.Lock()
	if t.quitRequested {
		t.mu.Unlock()
		winapi.ProcDestroyWindow.Call(hwnd)
		t.cancel()
		return nil
	}
	t.hwnd = hwnd
	t.mu.Unlock()

	t.addOrUpdateTrayIcon(winapi.NIMAdd)
	defer t.removeTrayIcon()

	winapi.PreventSystemSleep(t.spinner.IsEnabled())
	defer winapi.PreventSystemSleep(false)

	var m winapi.Msg
	for {
		ret, _, _ := winapi.ProcGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		winapi.ProcTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		winapi.ProcDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}

	t.cancel()
	return nil
}

func (t *App) buildNotifyIconData() winapi.NotifyIconData {
	running := t.spinner.IsEnabled()
	shortTimeout := config.FormatShort(t.spinner.IdleTimeout())

	icon := t.iconActive
	tipText := fmt.Sprintf("Awake — Running (Idle: %s)", shortTimeout)
	if !running {
		icon = t.iconStopped
		tipText = fmt.Sprintf("Awake — Stopped (Idle: %s)", shortTimeout)
	}

	var nid winapi.NotifyIconData
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = t.getHWND()
	nid.UID = trayIconID
	nid.UFlags = winapi.NIFMessage | winapi.NIFIcon | winapi.NIFTip
	nid.UCallbackMessage = winapi.WMTrayCallback
	nid.HIcon = icon

	utf16Tip, _ := syscall.UTF16FromString(tipText)
	copy(nid.SzTip[:], utf16Tip)
	return nid
}

func (t *App) addOrUpdateTrayIcon(action uint32) {
	nid := t.buildNotifyIconData()
	if nid.HWnd == 0 {
		return
	}
	winapi.ProcShellNotifyIconW.Call(uintptr(action), uintptr(unsafe.Pointer(&nid)))
}

func (t *App) removeTrayIcon() {
	t.mu.Lock()
	hwnd := t.hwnd
	t.hwnd = 0
	t.mu.Unlock()

	if hwnd == 0 {
		return
	}
	var nid winapi.NotifyIconData
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = hwnd
	nid.UID = trayIconID
	winapi.ProcShellNotifyIconW.Call(winapi.NIMDelete, uintptr(unsafe.Pointer(&nid)))
}

func (t *App) setRunning(enable bool) {
	t.spinner.SetEnabled(enable)
	winapi.PreventSystemSleep(enable)
	t.addOrUpdateTrayIcon(winapi.NIMModify)
}

func (t *App) setIdleTimeout(d time.Duration) {
	t.spinner.SetIdleTimeout(d)
	t.addOrUpdateTrayIcon(winapi.NIMModify)
}

func (t *App) buildTimeoutSubmenu() uintptr {
	hSubMenu, _, _ := winapi.ProcCreatePopupMenu.Call()
	if hSubMenu == 0 {
		return 0
	}

	currentTimeout := t.spinner.IdleTimeout()
	selectedCmd := uintptr(menuCmdTimeoutBase)

	for i, opt := range config.IdleTimeoutOptions {
		cmdID := uintptr(menuCmdTimeoutBase + i)
		labelPtr, _ := syscall.UTF16PtrFromString(opt.Label)
		winapi.ProcAppendMenuW.Call(hSubMenu, winapi.MFString, cmdID, uintptr(unsafe.Pointer(labelPtr)))
		if opt.Duration == currentTimeout {
			selectedCmd = cmdID
		}
	}

	lastCmd := uintptr(menuCmdTimeoutBase + len(config.IdleTimeoutOptions) - 1)
	winapi.ProcCheckMenuRadioItem.Call(hSubMenu, menuCmdTimeoutBase, lastCmd, selectedCmd, winapi.MFByCommand)
	return hSubMenu
}

func (t *App) showContextMenu() {
	hMenu, _, _ := winapi.ProcCreatePopupMenu.Call()
	if hMenu == 0 {
		return
	}
	// Destroying hMenu automatically destroys any attached submenus (hSubMenu)
	defer winapi.ProcDestroyMenu.Call(hMenu)

	running := t.spinner.IsEnabled()
	shortTimeout := config.FormatShort(t.spinner.IdleTimeout())

	statusText := fmt.Sprintf("Awake: Running (Idle: %s)", shortTimeout)
	if !running {
		statusText = fmt.Sprintf("Awake: Stopped (Idle: %s)", shortTimeout)
	}
	statusPtr, _ := syscall.UTF16PtrFromString(statusText)
	startPtr, _ := syscall.UTF16PtrFromString("Start")
	stopPtr, _ := syscall.UTF16PtrFromString("Stop")
	timeoutMenuPtr, _ := syscall.UTF16PtrFromString(fmt.Sprintf("Idle Timeout (%s)", shortTimeout))
	exitPtr, _ := syscall.UTF16PtrFromString("Exit")

	// Status header
	winapi.ProcAppendMenuW.Call(hMenu, winapi.MFString|winapi.MFDisabled|winapi.MFGrayed, 0, uintptr(unsafe.Pointer(statusPtr)))
	winapi.ProcAppendMenuW.Call(hMenu, winapi.MFSeparator, 0, 0)

	// Start / Stop controls
	if running {
		winapi.ProcAppendMenuW.Call(hMenu, winapi.MFString|winapi.MFChecked|winapi.MFDisabled|winapi.MFGrayed, menuCmdStart, uintptr(unsafe.Pointer(startPtr)))
		winapi.ProcAppendMenuW.Call(hMenu, winapi.MFString, menuCmdStop, uintptr(unsafe.Pointer(stopPtr)))
		winapi.ProcSetMenuDefaultItem.Call(hMenu, menuCmdStop, 0)
	} else {
		winapi.ProcAppendMenuW.Call(hMenu, winapi.MFString, menuCmdStart, uintptr(unsafe.Pointer(startPtr)))
		winapi.ProcAppendMenuW.Call(hMenu, winapi.MFString|winapi.MFDisabled|winapi.MFGrayed, menuCmdStop, uintptr(unsafe.Pointer(stopPtr)))
		winapi.ProcSetMenuDefaultItem.Call(hMenu, menuCmdStart, 0)
	}

	// Idle Timeout cascading submenu (10s default up to 5m)
	if hSubMenu := t.buildTimeoutSubmenu(); hSubMenu != 0 {
		winapi.ProcAppendMenuW.Call(hMenu, winapi.MFSeparator, 0, 0)
		ret, _, _ := winapi.ProcAppendMenuW.Call(hMenu, winapi.MFPopup, hSubMenu, uintptr(unsafe.Pointer(timeoutMenuPtr)))
		if ret == 0 {
			winapi.ProcDestroyMenu.Call(hSubMenu)
		}
	}

	winapi.ProcAppendMenuW.Call(hMenu, winapi.MFSeparator, 0, 0)
	winapi.ProcAppendMenuW.Call(hMenu, winapi.MFString, menuCmdExit, uintptr(unsafe.Pointer(exitPtr)))

	pt, ok := winapi.GetCursorPos()
	if !ok {
		return
	}

	hwnd := t.getHWND()
	if hwnd == 0 {
		return
	}

	winapi.ProcSetForegroundWindow.Call(hwnd)

	flags := uintptr(winapi.TPMLeftAlign | winapi.TPMBottomAlign | winapi.TPMRightButton | winapi.TPMNonotify | winapi.TPMReturnCmd)
	cmd, _, _ := winapi.ProcTrackPopupMenu.Call(
		hMenu,
		flags,
		uintptr(pt.X),
		uintptr(pt.Y),
		0,
		hwnd,
		0,
	)

	winapi.ProcPostMessageW.Call(hwnd, winapi.WMNull, 0, 0)

	switch {
	case cmd == menuCmdStart:
		t.setRunning(true)
	case cmd == menuCmdStop:
		t.setRunning(false)
	case cmd == menuCmdExit:
		winapi.ProcDestroyWindow.Call(hwnd)
	case cmd >= menuCmdTimeoutBase && cmd < uintptr(menuCmdTimeoutBase+len(config.IdleTimeoutOptions)):
		idx := int(cmd - menuCmdTimeoutBase)
		t.setIdleTimeout(config.IdleTimeoutOptions[idx].Duration)
	}
}

func trayWndProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	app := activeTrayApp
	if app != nil && app.wmTaskbarCreated != 0 && message == app.wmTaskbarCreated {
		app.addOrUpdateTrayIcon(winapi.NIMAdd)
		return 0
	}

	switch message {
	case winapi.WMTrayCallback:
		event := uint32(lParam & 0xFFFF)
		if event == winapi.WMRButtonUp || event == winapi.WMLButtonUp || event == winapi.WMContextMenu {
			if app != nil {
				app.showContextMenu()
			}
		}
		return 0

	case winapi.WMQuitApp, winapi.WMClose:
		winapi.ProcDestroyWindow.Call(hwnd)
		return 0

	case winapi.WMDestroy:
		if app != nil {
			app.removeTrayIcon()
		}
		winapi.ProcPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := winapi.ProcDefWindowProcW.Call(hwnd, uintptr(message), wParam, lParam)
	return ret
}
