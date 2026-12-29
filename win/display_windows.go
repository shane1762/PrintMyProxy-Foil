package main

import (
	"golang.org/x/sys/windows"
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
func watchDisplay(hwnd uintptr) {
	callback := windows.NewCallback(func(h, msg, wp, lp, id, ref uintptr) uintptr {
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
