package main

import (
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

func preferX11() {}

var (
	user32                = windows.NewLazySystemDLL("user32.dll")
	procGetWindowText     = user32.NewProc("GetWindowTextW")
	procGetWindowRect     = user32.NewProc("GetWindowRect")
	procGetWindow         = user32.NewProc("GetWindow")
	procIsIconic          = user32.NewProc("IsIconic")
	procMonitorFromWindow = user32.NewProc("MonitorFromWindow")
	procGetMonitorInfo    = user32.NewProc("GetMonitorInfoW")
	procGetWindowLongPtr  = user32.NewProc("GetWindowLongPtrW")
	procSetWindowLongPtr  = user32.NewProc("SetWindowLongPtrW")
	procSetWindowPos      = user32.NewProc("SetWindowPos")
	procGetPlacement      = user32.NewProc("GetWindowPlacement")
	procSetPlacement      = user32.NewProc("SetWindowPlacement")
	procShowWindow        = user32.NewProc("ShowWindow")
	procGetDpiForMonitor  = windows.NewLazySystemDLL("shcore.dll").NewProc("GetDpiForMonitor")
)

const (
	gwOwner              = 4
	monitorDefaultTo     = 1 // primary
	wsOverlappedWindow   = 0x00CF0000
	wsMaximize           = 0x01000000
	wsPopup              = 0x80000000
	swpNoSize            = 0x0001
	swpNoMove            = 0x0002
	swpNoZOrder          = 0x0004
	swpNoActivate        = 0x0010
	swpFrameChanged      = 0x0020
	swShowMaximized      = 3
	swShowNormalNoActive = 4
)

var (
	gwlStyle       = ^uintptr(15) // -16
	hwndTopmost    = ^uintptr(0)  // -1
	hwndNotTopmost = ^uintptr(1)  // -2
)

type winRect struct{ Left, Top, Right, Bottom int32 }

func (r winRect) screen() screenRect {
	return screenRect{int(r.Left), int(r.Top), int(r.Right - r.Left), int(r.Bottom - r.Top)}
}

type monitorInfo struct {
	Size          uint32
	Monitor, Work winRect
	Flags         uint32
}

type windowPlacement struct {
	Length, Flags, ShowCmd uint32
	MinX, MinY, MaxX, MaxY int32
	Normal                 winRect
}

// The window as it was before the mini map; guarded by App.miniMu.
var (
	miniHwnd      uintptr
	miniStyle     uintptr
	miniPlacement windowPlacement
)

func windowTextOf(hwnd uintptr) string {
	buf := make([]uint16, 256)
	_, _, _ = procGetWindowText.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return windows.UTF16ToString(buf)
}

func processName(pid uint32) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer func() { _ = windows.CloseHandle(h) }()
	buf := make([]uint16, windows.MAX_PATH)
	n := uint32(len(buf))
	if windows.QueryFullProcessImageName(h, 0, &buf[0], &n) != nil {
		return ""
	}
	return filepath.Base(windows.UTF16ToString(buf[:n]))
}

// What enumWindowsCallback found; guarded by App.miniMu. Not a local passed
// through EnumWindows: Go may move its stack during the callback.
var found struct {
	own, sim uintptr
	simRect  screenRect
}

// Created once: Go never frees syscall callbacks.
var enumWindowsCallback = syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
	if !windows.IsWindowVisible(windows.HWND(hwnd)) {
		return 1
	}
	var pid uint32
	_, _ = windows.GetWindowThreadProcessId(windows.HWND(hwnd), &pid)
	if pid == windows.GetCurrentProcessId() {
		if owner, _, _ := procGetWindow.Call(hwnd, gwOwner); owner == 0 && windowTextOf(hwnd) == windowTitle() {
			found.own = hwnd
		}
		return 1
	}
	if iconic, _, _ := procIsIconic.Call(hwnd); iconic != 0 {
		return 1
	}
	if !strings.HasPrefix(strings.ToLower(processName(pid)), "x-plane") {
		return 1
	}
	var r winRect
	_, _, _ = procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	if s := r.screen(); s.W*s.H > found.simRect.W*found.simRect.H {
		found.sim, found.simRect = hwnd, s
	}
	return 1
})

// miniWindowArea is the part of X-Plane's monitor the mini map may use (all
// of it in fullscreen, else without the taskbar) and that monitor's scaling.
func miniWindowArea() (screenRect, float64, error) {
	found.own, found.sim, found.simRect = 0, 0, screenRect{}
	_ = windows.EnumWindows(enumWindowsCallback, nil)
	if found.own == 0 {
		return screenRect{}, 1, errMiniMapWindow
	}
	miniHwnd = found.own
	// Without X-Plane: hwnd 0 gives the primary monitor.
	monitor, _, _ := procMonitorFromWindow.Call(found.sim, monitorDefaultTo)
	info := monitorInfo{}
	info.Size = uint32(unsafe.Sizeof(info))
	if ok, _, err := procGetMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info))); ok == 0 {
		return screenRect{}, 1, err
	}
	scale := 1.0
	var dpiX, dpiY uint32
	if procGetDpiForMonitor.Find() == nil {
		if hr, _, _ := procGetDpiForMonitor.Call(monitor, 0, uintptr(unsafe.Pointer(&dpiX)), uintptr(unsafe.Pointer(&dpiY))); hr == 0 && dpiX > 0 {
			scale = float64(dpiX) / 96
		}
	}
	if found.simRect.covers(info.Monitor.screen()) {
		return info.Monitor.screen(), scale, nil
	}
	return info.Work.screen(), scale, nil
}

func setWindowPos(after uintptr, r screenRect, flags uintptr) error {
	ok, _, err := procSetWindowPos.Call(miniHwnd, after, uintptr(r.X), uintptr(r.Y), uintptr(r.W), uintptr(r.H), flags)
	if ok == 0 {
		return err
	}
	return nil
}

func miniWindowEnter(r screenRect) error {
	miniPlacement = windowPlacement{}
	miniPlacement.Length = uint32(unsafe.Sizeof(miniPlacement))
	if ok, _, err := procGetPlacement.Call(miniHwnd, uintptr(unsafe.Pointer(&miniPlacement))); ok == 0 {
		return err
	}
	_, _, _ = procShowWindow.Call(miniHwnd, swShowNormalNoActive) // out of maximised
	miniStyle, _, _ = procGetWindowLongPtr.Call(miniHwnd, gwlStyle)
	_, _, _ = procSetWindowLongPtr.Call(miniHwnd, gwlStyle, miniStyle&^(wsOverlappedWindow|wsMaximize)|wsPopup)
	if err := setWindowPos(hwndTopmost, r, swpFrameChanged|swpNoActivate); err != nil {
		_ = miniWindowLeave()
		return err
	}
	// Again: moving to a monitor with another scaling makes Wails resize.
	return miniWindowMove(r)
}

func miniWindowMove(r screenRect) error {
	return setWindowPos(0, r, swpNoZOrder|swpNoActivate)
}

func miniWindowLeave() error {
	_, _, _ = procSetWindowLongPtr.Call(miniHwnd, gwlStyle, miniStyle)
	if err := setWindowPos(hwndNotTopmost, screenRect{}, swpNoMove|swpNoSize|swpFrameChanged); err != nil {
		return err
	}
	restore := func() error {
		if ok, _, err := procSetPlacement.Call(miniHwnd, uintptr(unsafe.Pointer(&miniPlacement))); ok == 0 {
			return err
		}
		return nil
	}
	if err := restore(); err != nil || miniPlacement.ShowCmd == swShowMaximized {
		return err
	}
	return restore() // again for the same scaling reason as above
}
