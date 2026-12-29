package main

import (
	wv "github.com/jchv/go-webview2"
	"io/fs"
	"net"
	"net/http"
	"os"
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
	ln, e := net.Listen("tcp4", addr)
	if e != nil {
		alert("Print My Proxy Foil is already open or its local port is busy.")
		return
	}
	defer ln.Close()
	status.Store("Checking for Foil Edition updates…")
	go update()
	server := &http.Server{Handler: handler(), ReadHeaderTimeout: 5 * time.Second}
	go server.Serve(ln)
	defer server.Close()
	w := wv.NewWithOptions(wv.WebViewOptions{DataPath: filepath.Join(os.Getenv("LOCALAPPDATA"), "PrintMyProxyFoil", "Profile"), AutoFocus: true, WindowOptions: wv.WindowOptions{Title: "Print My Proxy  •  Foil Edition 1.2", IconId: 1, Width: 1180, Height: 760, Center: true}})
	if w == nil {
		alert("Please install the Microsoft Edge WebView2 Evergreen runtime and reopen the app.")
		return
	}
	defer w.Destroy()
	w.Navigate("http://" + addr + "/")
	w.Run()
}
