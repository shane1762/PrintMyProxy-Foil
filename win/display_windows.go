package main

import (
	"encoding/json"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"unsafe"
)

type screenRect struct{ left, top, right, bottom int32 }

var user32DPI = windows.NewLazySystemDLL("user32.dll")
var controlsDPI = windows.NewLazySystemDLL("comctl32.dll")
var nextMessage = controlsDPI.NewProc("DefSubclassProc")
var setPosition = user32DPI.NewProc("SetWindowPos")

func desktopSize() (uint, uint) {
	var area screenRect
	var width, height, dpi uint
	if proc := user32DPI.NewProc("GetDpiForSystem"); proc.Find() == nil {
		value, _, _ := proc.Call()
		dpi = uint(value)
	}
	// SPI_GETWORKAREA reports physical pixels for a per-monitor-aware process.
	if ok, _, _ := user32DPI.NewProc("SystemParametersInfoW").Call(0x30, 0, uintptr(unsafe.Pointer(&area)), 0); ok != 0 {
		width = uint(area.right - area.left)
		height = uint(area.bottom - area.top)
	}
	return initialSize(dpi, width, height)
}

// go-webview2 already resizes its controller on WM_SIZE. Accept the OS
// recommendation on WM_DPICHANGED so that WM_SIZE uses the new pixel bounds.
func watchDisplay(hwnd uintptr, recoverWorkspace func()) {
	// A native system-menu action remains accessible when the renderer has exited.
	const recoverID = 0x7A10
	menu, _, _ := user32DPI.NewProc("GetSystemMenu").Call(hwnd, 0)
	if menu != 0 {
		title, _ := windows.UTF16PtrFromString("Recover workspace…")
		user32DPI.NewProc("AppendMenuW").Call(menu, 0, recoverID, uintptr(unsafe.Pointer(title)))
	}
	callback := windows.NewCallback(func(h, msg, wp, lp, id, ref uintptr) uintptr {
		if msg == 0x112 && wp&0xfff0 == recoverID {
			title, _ := windows.UTF16PtrFromString("Print My Proxy • Recovery")
			question, _ := windows.UTF16PtrFromString("Reload the workspace from Home? Use this after a page crash. Unsaved changes since the last draft may be lost. Check active print jobs before retrying.")
			answer, _, _ := user32DPI.NewProc("MessageBoxW").Call(h, uintptr(unsafe.Pointer(question)), uintptr(unsafe.Pointer(title)), 0x134)
			if answer == 6 {
				recoverWorkspace()
			}
			return 0
		}
		if msg == 0x10 || msg == 2 || msg == 0x232 {
			savePlacement(h)
		}
		if msg == 0x02e0 && lp != 0 {
			rect := *(*screenRect)(unsafe.Pointer(lp))
			if rect.right > rect.left && rect.bottom > rect.top {
				const noZOrderOrActivate = 0x0004 | 0x0010
				setPosition.Call(h, 0, uintptr(rect.left), uintptr(rect.top), uintptr(rect.right-rect.left), uintptr(rect.bottom-rect.top), noZOrderOrActivate)
				return 0
			}
		}
		r, _, _ := nextMessage.Call(h, msg, wp, lp)
		return r
	})
	controlsDPI.NewProc("SetWindowSubclass").Call(hwnd, callback, 1, 0)
}

// Persist the normal placement (workspace coordinates), even when closed maximized.
// SetWindowPlacement lets Windows bring a window from a disconnected display back on screen.
type placement struct {
	Length, Flags, Show      uint32
	MinX, MinY, MaxX, MaxY   int32
	Left, Top, Right, Bottom int32
}

func placementFile() string {
	return filepath.Join(os.Getenv("LOCALAPPDATA"), "PrintMyProxyFoil", "window.json")
}
func restorePlacement(hwnd uintptr) {
	var p placement
	data, e := os.ReadFile(placementFile())
	if e != nil || json.Unmarshal(data, &p) != nil || !p.valid() {
		return
	}
	p.Length = uint32(unsafe.Sizeof(p))
	p.Flags = 0
	if p.Show != 3 {
		p.Show = 1
	}
	user32DPI.NewProc("SetWindowPlacement").Call(hwnd, uintptr(unsafe.Pointer(&p)))
}
func savePlacement(hwnd uintptr) {
	var p placement
	p.Length = uint32(unsafe.Sizeof(p))
	ok, _, _ := user32DPI.NewProc("GetWindowPlacement").Call(hwnd, uintptr(unsafe.Pointer(&p)))
	if ok == 0 || !p.valid() {
		return
	}
	if p.Show == 2 && p.Flags&2 != 0 {
		p.Show = 3
	}
	if data, e := json.Marshal(p); e == nil {
		_ = os.WriteFile(placementFile(), data, 0600)
	}
}
func (p placement) valid() bool {
	w, h := int64(p.Right)-int64(p.Left), int64(p.Bottom)-int64(p.Top)
	return w >= 480 && h >= 320 && w <= 32768 && h <= 32768
}
