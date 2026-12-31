package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"golang.org/x/sys/windows"
	"image"
	"math"
	"runtime"
	"slices"
	"strings"
	"unsafe"
)

func init() { loadDriver = configureJob; startDriver = startGDI }
func protect(data []byte, seal bool) ([]byte, error) {
	if len(data) == 0 {
		return nil, errors.New("Missing driver settings.")
	}
	in := windows.DataBlob{Size: uint32(len(data)), Data: &data[0]}
	var out windows.DataBlob
	var err error
	if seal {
		err = windows.CryptProtectData(&in, nil, nil, 0, nil, 1, &out)
	} else {
		err = windows.CryptUnprotectData(&in, nil, nil, 0, nil, 1, &out)
	}
	if err != nil {
		return nil, errors.New("Capture settings again on this PC.")
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	plain := unsafe.Slice(out.Data, out.Size)
	defer clear(plain)
	return bytes.Clone(plain), nil
}
func driverID(h uintptr) (string, uint64, error) {
	// DRIVER_INFO_6W on Windows x64.
	type info6 struct {
		Version                                                                        uint32
		Name, Env, Path, Data, Config, Help, Dependencies, Monitor, Datatype, Previous *uint16
		Date                                                                           windows.Filetime
		DriverVersion                                                                  uint64
		Manufacturer, URL, Hardware, Provider                                          *uint16
	}
	proc := spool.NewProc("GetPrinterDriverW")
	var needed uint32
	proc.Call(h, 0, 6, 0, 0, uintptr(unsafe.Pointer(&needed)))
	if needed < uint32(unsafe.Sizeof(info6{})) || needed > 1<<22 {
		return "", 0, errors.New("Cannot identify the installed printer driver.")
	}
	buf := make([]byte, needed)
	ok, _, err := proc.Call(h, 0, 6, uintptr(unsafe.Pointer(&buf[0])), uintptr(needed), uintptr(unsafe.Pointer(&needed)))
	if ok == 0 {
		return "", 0, err
	}
	i := (*info6)(unsafe.Pointer(&buf[0]))
	name := windows.UTF16PtrToString(i.Name)
	version := i.DriverVersion
	runtime.KeepAlive(buf)
	return name, version, nil
}
func configureJob(q setup, prompt bool) (statusReport, binding, error) {
	var report statusReport
	var saved binding
	fail := func(s string) (statusReport, binding, error) { return report, binding{}, errors.New(s) }
	installed, e := listPrinters()
	if e != nil || !slices.Contains(installed, q.Name) {
		return fail("Saved printer unavailable. Select an installed printer.")
	}
	name, e := windows.UTF16PtrFromString(q.Name)
	if e != nil {
		return fail("Invalid printer.")
	}
	var h uintptr
	ok, _, _ := spool.NewProc("OpenPrinterW").Call(uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(&h)), 0)
	if ok == 0 {
		return fail("Cannot open the selected printer.")
	}
	defer spool.NewProc("ClosePrinter").Call(h)
	driver, ver, e := driverID(h)
	if e != nil {
		return fail("Cannot verify driver version. Use the standard print dialog.")
	}
	report.Name = q.Name
	report.Driver = fmt.Sprintf("%s %d.%d.%d.%d", driver, ver>>48, (ver>>32)&65535, (ver>>16)&65535, ver&65535)
	proc := spool.NewProc("DocumentPropertiesW")
	n, _, _ := proc.Call(0, h, uintptr(unsafe.Pointer(name)), 0, 0, 0)
	if n < 166 || n > 1<<22 {
		return fail("Unsupported driver settings size.")
	}
	current := make([]byte, n)
	code, _, _ := proc.Call(0, h, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(&current[0])), 0, 2)
	if code != 1 || !modeOK(current) {
		return fail("Unable to read Windows preferences.")
	}
	report.Current = modeInfo(current)
	if q.Action == "diagnose" {
		if paper, _ := stockSpec(q.Recipe); paper == 0 {
			return fail("Select a supported stock.")
		}
		_, target := stockSpec(q.Recipe)
		tray, id := stockIDs(h, name, current, target)
		v := probe(context.Background(), probeRequest{Name: q.Name, Recipe: q.Recipe, Mode: current})
		v.verify(current, q.Recipe, tray, id)
		report.Check = &v
		report.Saved = report.Current
		return report, saved, nil
	}
	if q.Token != "" {
		enc, e := base64.StdEncoding.DecodeString(q.Token)
		if e != nil {
			return fail("Invalid capture.")
		}
		raw, e := protect(enc, false)
		if e != nil {
			return fail(e.Error())
		}
		defer clear(raw)
		if json.Unmarshal(raw, &saved) != nil || saved.Name != q.Name || saved.Driver != driver || saved.Version != ver || len(saved.Mode) != len(current) || !modeOK(saved.Mode) || !bytes.Equal(saved.Mode[:72], current[:72]) {
			return fail("Printer or driver changed. Unlink and capture again.")
		}
	} else if prompt {
		saved = binding{Name: q.Name, Driver: driver, Version: ver, Mode: current}
	} else {
		return fail("No driver settings saved.")
	}
	out := make([]byte, n)
	flags := uintptr(10)
	owner := uintptr(0)
	if prompt {
		if q.Recipe != "" && q.Action != "learn" {
			paper, media := stockSpec(q.Recipe)
			if paper == 0 {
				return fail("Unknown paper preset.")
			}
			tray, id := stockIDs(h, name, saved.Mode, media)
			seed := seedStock(saved.Mode, q.Recipe, tray, id)
			result, _, _ := proc.Call(0, h, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(&out[0])), uintptr(unsafe.Pointer(&seed[0])), 10)
			if result != 1 || !modeOK(out) {
				return fail("Driver rejected automatic setup. Use Configure Epson driver.")
			}
			saved.Mode = out
			out = make([]byte, n)
		}
		saved.Recipe = ""
		saved.Auto = false
		saved.Quick = false
		saved.Learned = false
		saved.Changes = nil
		saved.Revision = 37
		if q.Action == "learn" {
			if paper, _ := stockSpec(q.Recipe); paper == 0 {
				return fail("Choose a supported paper.")
			}
			saved.Recipe = q.Recipe
			saved.Learned = true
		}
	}
	var hint inspection
	var tray, id uint32
	var done chan string
	var cancel context.CancelFunc
	var assisted string
	quick := prompt && q.Action == "quick"
	if prompt && (q.Action == "auto" || quick) {
		if q.Recipe == "" || !strings.Contains(strings.ToLower(driver), "epson") {
			return fail("Select an Epson printer with its Epson driver.")
		}
		_, target := stockSpec(q.Recipe)
		tray, id = stockIDs(h, name, saved.Mode, target)
		req := probeRequest{Name: q.Name, Recipe: q.Recipe, Mode: saved.Mode, Edit: true}
		hint = probe(context.Background(), req)
		if modeOK(hint.Mode) && len(hint.Mode) == len(current) && bytes.Equal(hint.Mode[:72], current[:72]) {
			candidate := make([]byte, n)
			c, _, _ := proc.Call(0, h, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(&candidate[0])), uintptr(unsafe.Pointer(&hint.Mode[0])), 10)
			if c == 1 && modeOK(candidate) && incompatible(modeInfo(candidate)) == "" {
				saved.Mode = candidate
				req.Edit = false
				req.Mode = candidate
				hint = probe(context.Background(), req)
			}
		}
		saved.Recipe = q.Recipe
		saved.Quick = quick
		saved.Auto = hint.verify(saved.Mode, q.Recipe, tray, id)
		if !saved.Auto && !quick {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			thread := windows.GetCurrentThreadId()
			var ctx context.Context
			ctx, cancel = context.WithCancel(context.Background())
			done = make(chan string, 1)
			go func() { done <- assist(ctx, thread, printOwner, q.Recipe, hint) }()
		}
	}
	if prompt && !saved.Auto && !quick {
		flags |= 4
		owner = printOwner
	}
	code, _, _ = proc.Call(owner, h, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(&out[0])), uintptr(unsafe.Pointer(&saved.Mode[0])), flags)
	if cancel != nil {
		cancel()
		assisted = <-done
	}
	if code == 2 {
		return fail("Cancelled. Previous settings kept.")
	}
	if code != 1 || !modeOK(out) {
		return fail("Driver rejected the preset. Capture again.")
	}
	if prompt {
		if saved.Learned {
			saved.Changes = learnChanges(saved.Mode, out)
		}
		saved.Mode = out
		if saved.Recipe != "" {
			validated := make([]byte, n)
			c, _, _ := proc.Call(0, h, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(&validated[0])), uintptr(unsafe.Pointer(&out[0])), 10)
			if c != 1 || !modeOK(validated) {
				return fail("Epson rejected this capture on readback. Previous preset kept.")
			}
			out = validated
		}
		raw, _ := json.Marshal(saved)
		defer clear(raw)
		enc, e := protect(raw, true)
		if e != nil {
			return fail(e.Error())
		}
		report.Token = base64.StdEncoding.EncodeToString(enc)
	}
	report.Saved = modeInfo(saved.Mode)
	report.Warning = incompatible(report.Saved)
	report.PrivateDifferent = !bytes.Equal(extra(current), extra(saved.Mode))
	report.Normalized = !bytes.Equal(extra(out), extra(saved.Mode))
	if !prompt || saved.Recipe != "" {
		validated := modeInfo(out)
		for k, v := range report.Saved {
			if validated[k] != v {
				report.Warning = "Driver changed " + k + ". Reconfigure this preset."
				break
			}
		}
		if msg := incompatible(validated); msg != "" {
			report.Warning = msg
		}
	}
	if saved.Recipe != "" {
		_, target := stockSpec(saved.Recipe)
		tray, id = stockIDs(h, name, out, target)
		v := probe(context.Background(), probeRequest{Name: q.Name, Recipe: saved.Recipe, Mode: out})
		verified := v.verify(out, saved.Recipe, tray, id)
		if assisted != "" {
			v.Note = assisted + ". " + v.Note
		}
		v.Changes = saved.Changes
		v.Learned = saved.Learned
		if saved.Auto && saved.Revision < 36 {
			verified = true
			for k, state := range v.Checks {
				if k != "Bidirectional" && k != "Borderless" && state != "matched" {
					verified = false
				}
			}
		}
		if saved.Quick {
			if msg := quickConflict(v); msg != "" {
				report.Warning = msg
			}
		}
		if saved.Auto && (!verified || report.Normalized) {
			report.Warning = "The automatic preset could not be verified. Reconfigure or use the manual driver dialog."
		}
		if !saved.Quick && !saved.Auto && !saved.Learned && (v.Color == "different" || v.Thick == "different") {
			report.Warning = "Epson reports a different color or thick paper setting. Review in Configure Epson driver."
		}
		if v.Checks["Borderless"] == "different" {
			report.Warning = "Disable borderless expansion and capture again."
		}
		if saved.Learned && report.Normalized {
			report.Warning = "Windows changed private settings on readback. Review the capture before using it."
		}
		report.Check = &v
	}
	// Send the exact driver-produced capture, including its opaque vendor bytes.
	return report, saved, nil
}

var gdi = windows.NewLazySystemDLL("gdi32.dll")

type gdiJob struct {
	dc         uintptr
	w, h, x, y int
}

func startGDI(b binding, q setup) (printerJob, error) {
	driver, _ := windows.UTF16PtrFromString("WINSPOOL")
	name, _ := windows.UTF16PtrFromString(b.Name)
	dc, _, _ := gdi.NewProc("CreateDCW").Call(uintptr(unsafe.Pointer(driver)), uintptr(unsafe.Pointer(name)), 0, uintptr(unsafe.Pointer(&b.Mode[0])))
	if dc == 0 {
		return nil, errors.New("Windows rejected the saved printer settings.")
	}
	success := false
	defer func() {
		if !success {
			gdi.NewProc("DeleteDC").Call(dc)
		}
	}()
	caps := func(id uintptr) int { v, _, _ := gdi.NewProc("GetDeviceCaps").Call(dc, id); return int(int32(v)) }
	dx, dy := caps(88), caps(90)
	if dx <= 0 || dy <= 0 || !matches(q, float64(caps(110))*72/float64(dx), float64(caps(111))*72/float64(dy)) {
		return nil, errors.New("Paper size or orientation mismatch. Match the preset to the PDF before printing.")
	}
	job := &gdiJob{dc, int(math.Round(q.Width * float64(dx) / 72)), int(math.Round(q.Height * float64(dy) / 72)), caps(112), caps(113)}
	type docInfo struct {
		Size               int32
		Name, Output, Type *uint16
		Flags              uint32
	}
	var doc docInfo
	doc.Size = int32(unsafe.Sizeof(doc))
	doc.Name, _ = windows.UTF16PtrFromString("Print My Proxy - " + fmt.Sprint(q.Pages) + " page(s)")
	v, _, _ := gdi.NewProc("StartDocW").Call(dc, uintptr(unsafe.Pointer(&doc)))
	if int32(v) <= 0 {
		return nil, errors.New("Windows could not start this job.")
	}
	success = true
	return job, nil
}
func (j *gdiJob) Page(p *image.RGBA) error {
	w, h := p.Bounds().Dx(), p.Bounds().Dy()
	for i := 0; i < len(p.Pix); i += 4 {
		p.Pix[i], p.Pix[i+2] = p.Pix[i+2], p.Pix[i]
	}
	header := [10]uint32{40, uint32(w), uint32(-h), 32<<16 | 1, 0, uint32(len(p.Pix))}
	v, _, _ := gdi.NewProc("StartPage").Call(j.dc)
	if int32(v) <= 0 {
		return errors.New("Could not start page.")
	}
	gdi.NewProc("SetStretchBltMode").Call(j.dc, 4)
	gdi.NewProc("SetBrushOrgEx").Call(j.dc, 0, 0, 0)
	v, _, _ = gdi.NewProc("StretchDIBits").Call(j.dc, uintptr(-j.x), uintptr(-j.y), uintptr(j.w), uintptr(j.h), 0, 0, uintptr(w), uintptr(h), uintptr(unsafe.Pointer(&p.Pix[0])), uintptr(unsafe.Pointer(&header[0])), 0, 0x00CC0020)
	if int32(v) <= 0 {
		return errors.New("Printer failed to render the page.")
	}
	v, _, _ = gdi.NewProc("EndPage").Call(j.dc)
	if int32(v) <= 0 {
		return errors.New("Windows could not spool the page.")
	}
	return nil
}
func (j *gdiJob) Finish() error {
	v, _, _ := gdi.NewProc("EndDoc").Call(j.dc)
	if int32(v) <= 0 {
		return errors.New("Check the printer queue before retrying.")
	}
	gdi.NewProc("DeleteDC").Call(j.dc)
	return nil
}
func (j *gdiJob) Abort() { gdi.NewProc("AbortDoc").Call(j.dc); gdi.NewProc("DeleteDC").Call(j.dc) }

// Winspool's DC_BINNAMES and DC_MEDIATYPENAMES use fixed-size UTF-16 slots.
func stockIDs(h uintptr, name *uint16, mode []byte, media string) (uint32, uint32) {
	type info5 struct {
		Name, Port           *uint16
		Attr, Timeout, Retry uint32
	}
	var needed uint32
	get := spool.NewProc("GetPrinterW")
	get.Call(h, 5, 0, 0, uintptr(unsafe.Pointer(&needed)))
	if needed < uint32(unsafe.Sizeof(info5{})) || needed > 1<<20 {
		return 0, 0
	}
	buf := make([]byte, needed)
	defer runtime.KeepAlive(buf)
	ok, _, _ := get.Call(h, 5, uintptr(unsafe.Pointer(&buf[0])), uintptr(needed), uintptr(unsafe.Pointer(&needed)))
	port := (*info5)(unsafe.Pointer(&buf[0])).Port
	if ok == 0 || port == nil {
		return 0, 0
	}
	proc := spool.NewProc("DeviceCapabilitiesW")
	query := func(cap uintptr, dest unsafe.Pointer) int {
		n, _, _ := proc.Call(uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(port)), cap, uintptr(dest), uintptr(unsafe.Pointer(&mode[0])))
		return int(int32(n))
	}
	find := func(target string, names, ids uintptr, width int) uint32 {
		n := query(names, nil)
		if n <= 0 || n > 1024 || query(ids, nil) != n {
			return 0
		}
		labels := make([]uint16, 1024*width)
		values := make([]uint32, 1024)
		if query(names, unsafe.Pointer(&labels[0])) != n || query(ids, unsafe.Pointer(&values[0])) != n {
			return 0
		}
		list := make([]string, n)
		out := make([]uint32, n)
		for i := range list {
			list[i] = windows.UTF16ToString(labels[i*width : (i+1)*width])
			out[i] = values[i]
			if ids == 6 {
				out[i] = uint32(unsafe.Slice((*uint16)(unsafe.Pointer(&values[0])), 2*len(values))[i])
			}
		}
		return stockID(list, out, target)
	}
	return find("Rear Paper Feeder", 12, 6, 24), find(media, 34, 35, 64)
}
