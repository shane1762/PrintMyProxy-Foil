package main

import (
	"encoding/json"
	"errors"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"unsafe"
)

func configureLogin(parent uintptr) {
	promptLogin = func() (string, string, error) {
		var ui struct {
			Size             uint32
			Parent           uintptr
			Message, Caption *uint16
			Banner           uintptr
		}
		ui.Size = uint32(unsafe.Sizeof(ui))
		ui.Parent = parent
		ui.Caption, _ = windows.UTF16PtrFromString("Print My Proxy • Archidekt")
		ui.Message, _ = windows.UTF16PtrFromString("Enter your Archidekt username and password. Foil Edition sends these to archidekt.com for this sign-in only.")
		target, _ := windows.UTF16PtrFromString("archidekt.com")
		var user [514]uint16
		var pass [257]uint16
		defer clear(pass[:])
		var save int32
		// Generic credentials, always show UI, never persist passwords.
		code, _, _ := windows.NewLazySystemDLL("credui.dll").NewProc("CredUIPromptForCredentialsW").Call(uintptr(unsafe.Pointer(&ui)), uintptr(unsafe.Pointer(target)), 0, 0, uintptr(unsafe.Pointer(&user[0])), uintptr(len(user)), uintptr(unsafe.Pointer(&pass[0])), uintptr(len(pass)), uintptr(unsafe.Pointer(&save)), 0x40000|0x80|0x2)
		if code == 1223 {
			return "", "", errors.New("Sign-in cancelled.")
		}
		if code != 0 {
			return "", "", errors.New("Windows could not open the sign-in prompt.")
		}
		return windows.UTF16ToString(user[:]), windows.UTF16ToString(pass[:]), nil
	}
	path := filepath.Join(os.Getenv("LOCALAPPDATA"), "PrintMyProxyFoil", "archidekt.session")
	storeSession = func(s session) error {
		if s.Token == "" {
			e := os.Remove(path)
			if os.IsNotExist(e) {
				return nil
			}
			return e
		}
		raw, _ := json.Marshal(s)
		defer clear(raw)
		in := windows.DataBlob{Size: uint32(len(raw)), Data: &raw[0]}
		var out windows.DataBlob
		if e := windows.CryptProtectData(&in, nil, nil, 0, nil, 1, &out); e != nil {
			return e
		}
		defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
		return os.WriteFile(path, unsafe.Slice(out.Data, out.Size), 0600)
	}
	raw, e := os.ReadFile(path)
	if e != nil || len(raw) == 0 || len(raw) > 1<<20 {
		return
	}
	in := windows.DataBlob{Size: uint32(len(raw)), Data: &raw[0]}
	var out windows.DataBlob
	if windows.CryptUnprotectData(&in, nil, nil, 0, nil, 1, &out) != nil {
		return
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	plain := unsafe.Slice(out.Data, out.Size)
	defer clear(plain)
	var s session
	if json.Unmarshal(plain, &s) == nil && s.Username != "" && s.Token != "" {
		account.session = s
		account.remembered = true
	}
}
