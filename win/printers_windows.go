package main

import (
	"golang.org/x/sys/windows"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

var spool = windows.NewLazySystemDLL("winspool.drv")

func init() {
	installedPrinters = listPrinters
	printerDefaults = readDefaults
	preferences = func(name string) error {
		dir, err := windows.GetSystemDirectory()
		if err != nil {
			return err
		}
		cmd := exec.Command(filepath.Join(dir, "rundll32.exe"), "printui.dll,PrintUIEntry", "/e", "/n", name)
		cmd.Dir = dir
		cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
		return cmd.Run()
	}
}
func listPrinters() ([]string, error) {
	type info4 struct {
		Name, Server *uint16
		Attributes   uint32
	}
	proc := spool.NewProc("EnumPrintersW")
	var needed, n uint32
	query := func(ptr uintptr, size uint32) (uintptr, error) {
		ok, _, err := proc.Call(6, 0, 4, ptr, uintptr(size), uintptr(unsafe.Pointer(&needed)), uintptr(unsafe.Pointer(&n)))
		return ok, err
	}
	names := []string{}
	ok, err := query(0, 0)
	if needed == 0 {
		if ok == 0 {
			return nil, err
		}
		return names, nil
	}
	buf := make([]byte, needed)
	ok, err = query(uintptr(unsafe.Pointer(&buf[0])), needed)
	if ok == 0 {
		return nil, err
	}
	for _, v := range unsafe.Slice((*info4)(unsafe.Pointer(&buf[0])), n) {
		if v.Name != nil {
			names = append(names, windows.UTF16PtrToString(v.Name))
		}
	}
	runtime.KeepAlive(buf)
	return names, nil
}

// Read the public DEVMODEW fields only. Private driver bytes stay in Windows.
func readDefaults(name string) defaults {
	var d defaults
	ptr, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return d
	}
	var handle uintptr
	ok, _, _ := spool.NewProc("OpenPrinterW").Call(uintptr(unsafe.Pointer(ptr)), uintptr(unsafe.Pointer(&handle)), 0)
	if ok == 0 {
		return d
	}
	defer spool.NewProc("ClosePrinter").Call(handle)
	proc := spool.NewProc("DocumentPropertiesW")
	size, _, _ := proc.Call(0, handle, uintptr(unsafe.Pointer(ptr)), 0, 0, 0)
	if size < 166 || size > 1<<22 {
		return d
	}
	buf := make([]byte, size)
	result, _, _ := proc.Call(0, handle, uintptr(unsafe.Pointer(ptr)), uintptr(unsafe.Pointer(&buf[0])), 0, 2)
	if result != 1 {
		return d
	}
	type mode struct {
		Device                                                                                         [32]uint16
		Spec, Driver, Size, Extra                                                                      uint16
		Fields                                                                                         uint32
		Orientation, Paper, Length, Width, Scale, Copies, Feed, Quality, Color, Duplex, Y, TT, Collate int16
		Form                                                                                           [32]uint16
	}
	m := (*mode)(unsafe.Pointer(&buf[0]))
	if m.Size < 166 {
		return d
	}
	if m.Fields&16 != 0 {
		d.Scale = m.Scale
	}
	if m.Fields&0x1000 != 0 {
		d.Duplex = m.Duplex
	}
	if m.Fields&0x10000 != 0 {
		d.Form = windows.UTF16ToString(m.Form[:])
	}
	return d
}
