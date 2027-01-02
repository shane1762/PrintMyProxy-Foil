package main

import (
	wv "github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

func init() { runtime.LockOSThread() }
func alert(s string) {
	m, _ := syscall.UTF16PtrFromString(s)
	t, _ := syscall.UTF16PtrFromString("Print My Proxy • Foil")
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), 16)
}
func main() {
	if len(os.Args) == 2 && os.Args[1] == "--extract-models" {
		models, _ := fs.Sub(assets, "site/models")
		if err := os.CopyFS("public/models", models); err != nil {
			alert(err.Error())
			os.Exit(1)
		}
		return
	}
	exe, err := os.Executable()
	if err != nil {
		alert(err.Error())
		return
	}
	paused := len(os.Args) > 1 && os.Args[1] == "--previous-session"
	updates = newManager(exe, paused)
	if !paused && resumePrevious(exe) {
		return
	}
	ln, e := net.Listen("tcp4", addr)
	if e != nil {
		alert("Print My Proxy Foil is already open or its local port is busy.")
		return
	}
	defer ln.Close()
	server := &http.Server{Handler: handler(), ReadHeaderTimeout: 5 * time.Second}
	defer server.Close()
	width, height := desktopSize()
	// rsrc reserves resource 1 for the DPI manifest and 2 for the icon group.
	w := wv.NewWithOptions(wv.WebViewOptions{DataPath: filepath.Join(os.Getenv("LOCALAPPDATA"), "PrintMyProxyFoil", "Profile"), AutoFocus: true, WindowOptions: wv.WindowOptions{Title: "Print My Proxy  •  Foil Edition 6.1", IconId: 2, Width: width, Height: height, Center: true}})
	if w == nil {
		alert("Please install the Microsoft Edge WebView2 Evergreen runtime and reopen the app.")
		return
	}
	watchDisplay(uintptr(w.Window()), func() {
		w.Dispatch(func() { w.Navigate("http://" + addr + "/?recover=" + time.Now().Format("150405.000000000")) })
	})
	restorePlacement(uintptr(w.Window()))
	configureLogin(uintptr(w.Window()))
	printOwner = uintptr(w.Window())
	w.Init(`if (location.origin === "http://` + addr + `" && window === top) window.__FOIL_SESSION__="` + accountKey + `";`)
	w.Init(`if(location.origin==="http://` + addr + `" && window===top && new URLSearchParams(location.search).has("recover")){localStorage.setItem("foil.ws.page",JSON.stringify("home"));history.replaceState(null,"","/")}`)
	var action string
	updates.exit = func(s string) { w.Dispatch(func() { action = s; w.Destroy() }) }
	go server.Serve(ln)
	go updates.schedule()
	w.Navigate("http://" + addr + "/")
	w.Run()
	server.Close()
	ln.Close()
	if action == "rollback" {
		runPrevious(exe)
		return
	}
	updates.Lock()
	pendingWithoutBackup := updates.Phase == "ready" && updates.verifiedBackup != updates.ready.Build
	updates.Unlock()
	if pendingWithoutBackup {
		alert("Update deferred. Reopen the app and allow its verified backup to finish before restarting.")
		return
	}
	if err := updates.apply(); err != nil {
		alert(err.Error())
		return
	}
	if action == "restart" {
		if err := exec.Command(exe).Start(); err != nil {
			alert("Update installed. Open the app again to continue.")
		}
	}
}
func resumePrevious(exe string) bool {
	if _, e := os.Stat(exe + ".rolledback"); e != nil {
		return false
	}
	question, _ := syscall.UTF16PtrFromString("Keep using the previous version? Choose No to return to Foil Edition " + version + " and resume updates.")
	title, _ := syscall.UTF16PtrFromString("Foil Edition • Rollback active")
	result, _, _ := syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(question)), uintptr(unsafe.Pointer(title)), 0x24)
	if result == 6 {
		return runPrevious(exe)
	}
	os.Remove(exe + ".rolledback")
	return false
}
func runPrevious(exe string) bool {
	m := updates.prior()
	if m.Build == 0 {
		alert("The previous copy could not be verified.")
		return false
	}
	src, e := os.Open(exe + ".previous")
	if e != nil {
		alert(e.Error())
		return false
	}
	defer src.Close()
	temp, e := os.CreateTemp(filepath.Dir(exe), ".foil-previous-*.exe")
	if e != nil {
		alert(e.Error())
		return false
	}
	path := temp.Name()
	defer os.Remove(path)
	_, e = io.Copy(temp, io.LimitReader(src, limit))
	closed := temp.Close()
	if closed != nil || e != nil {
		alert("Could not prepare the previous version.")
		return false
	}
	// Deny replacement while legacy 1.2 attempts its automatic startup update.
	name, _ := windows.UTF16PtrFromString(path)
	lock, e := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if e != nil {
		alert(e.Error())
		return false
	}
	defer windows.CloseHandle(lock)
	if digest(path) != m.SHA256 {
		alert("Previous copy failed verification.")
		return false
	}
	cmd := exec.Command(path, "--previous-session")
	if e = cmd.Start(); e != nil {
		alert(e.Error())
		return false
	}
	save(exe+".rolledback", []byte("paused"))
	cmd.Wait()
	return true
}
