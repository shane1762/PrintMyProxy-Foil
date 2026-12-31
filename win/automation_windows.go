package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"golang.org/x/sys/windows"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

//go:embed ticket.ps1
var ticketScript string

//go:embed assistant.ps1
var assistScript string

type probeRequest struct {
	Name, Recipe               string
	Mode                       []byte
	Edit, SkipColor, SkipThick bool
	Handle                     uintptr
	Process                    int
}

func probe(ctx context.Context, r probeRequest) inspection {
	var out inspection
	dir, e := windows.GetSystemDirectory()
	if e != nil {
		return out
	}
	script, call := ticketScript, "Run-Ticket"
	if r.Handle != 0 {
		script, call = assistScript, "Run-Dialog"
	}
	// Static script only. No printer names, tickets or other user data in the command.
	script += "\n[Console]::InputEncoding=[Text.Encoding]::UTF8; $req=[Console]::In.ReadToEnd() | ConvertFrom-Json; " + call + " $req | ConvertTo-Json -Compress -Depth 4"
	ctx, cancel := context.WithTimeout(ctx, 16*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(dir, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoLogo", "-NoProfile", "-NonInteractive", "-STA", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	raw, _ := json.Marshal(r)
	cmd.Stdin = bytes.NewReader(raw)
	b, e := cmd.Output()
	if e != nil || json.Unmarshal(b, &out) != nil {
		return inspection{Note: "Driver interface unavailable"}
	}
	return out
}

var ui = windows.NewLazySystemDLL("user32.dll")
var dialogCallback = syscall.NewCallback(func(hwnd, owner uintptr) uintptr {
	parent, _, _ := ui.NewProc("GetWindow").Call(hwnd, 4)
	if parent != owner {
		return 1
	}
	var buf [64]uint16
	ui.NewProc("GetClassNameW").Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), 64)
	visible, _, _ := ui.NewProc("IsWindowVisible").Call(hwnd)
	if visible != 0 && windows.UTF16ToString(buf[:]) == "#32770" {
		jobWindow.Store(hwnd)
		return 0
	}
	return 1
})
var jobWindow atomic.Uintptr

func assist(ctx context.Context, thread uint32, owner uintptr, recipe string, v inspection) string {
	if owner == 0 {
		return ""
	}
	for i := 0; i < 80; i++ {
		select {
		case <-ctx.Done():
			return ""
		case <-time.After(120 * time.Millisecond):
		}
		jobWindow.Store(0)
		ui.NewProc("EnumThreadWindows").Call(uintptr(thread), dialogCallback, owner)
		if hwnd := jobWindow.Load(); hwnd != 0 {
			return probe(ctx, probeRequest{Process: os.Getpid(), Handle: hwnd, Recipe: recipe, SkipColor: v.Color == "matched", SkipThick: v.Thick == "matched"}).Note
		}
	}
	return ""
}
