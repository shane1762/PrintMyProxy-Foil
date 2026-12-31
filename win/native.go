package main

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io"
	"math"
	"net/http"
	"runtime"
	"strings"
	"sync"
	"time"
	"unicode/utf16"
)

type binding struct {
	Quick        bool
	Name, Driver string
	Version      uint64
	Mode         []byte
	Recipe       string
	Auto         bool
	Learned      bool
	Changes      []string
	Revision     int
}
type setup struct {
	Name, Token   string
	Recipe        string
	Action        string
	Width, Height float64
	Pages         int
}
type statusReport struct {
	Token, Name, Driver          string
	Saved, Current               map[string]string
	PrivateDifferent, Normalized bool
	Warning                      string
	Check                        *inspection
}
type printerJob interface {
	Page(*image.RGBA) error
	Finish() error
	Abort()
}

var printOwner uintptr
var loadDriver func(setup, bool) (statusReport, binding, error)
var startDriver func(binding, setup) (printerJob, error)
var driverBusy sync.Mutex

func word(b []byte, i int) int { return int(int16(binary.LittleEndian.Uint16(b[i:]))) }
func size(b []byte) int        { return int(binary.LittleEndian.Uint16(b[68:])) }
func modeOK(b []byte) bool {
	return len(b) >= 166 && size(b) >= 166 && size(b)+int(binary.LittleEndian.Uint16(b[70:])) <= len(b)
}
func extra(b []byte) []byte { return b[size(b) : size(b)+int(binary.LittleEndian.Uint16(b[70:]))] }
func modeInfo(b []byte) map[string]string {
	flags := binary.LittleEndian.Uint32(b[72:])
	out := map[string]string{}
	for _, field := range []struct {
		k      string
		mask   uint32
		off    int
		values map[int]string
	}{
		{"Orientation", 1, 76, map[int]string{1: "Portrait", 2: "Landscape"}},
		{"Paper", 2, 78, map[int]string{1: "Letter", 9: "A4", 5: "Legal", 8: "A3"}},
		{"Scale", 16, 84, nil}, {"Copies", 256, 86, nil}, {"Tray ID", 512, 88, nil},
		{"Quality", 1024, 90, map[int]string{-1: "Draft", -2: "Low", -3: "Medium", -4: "High"}},
		{"Color", 2048, 92, map[int]string{1: "Monochrome", 2: "Color"}},
		{"Sides", 4096, 94, map[int]string{1: "Single", 2: "Long edge", 3: "Short edge"}},
	} {
		if flags&field.mask == 0 {
			continue
		}
		v := word(b, field.off)
		label := field.values[v]
		if label == "" {
			label = fmt.Sprint(v)
		}
		if field.off == 84 {
			label += "%"
		}
		out[field.k] = label
	}
	if flags&65536 != 0 {
		var name []uint16
		for i := 102; i < 166; i += 2 {
			v := uint16(word(b, i))
			if v == 0 {
				break
			}
			name = append(name, v)
		}
		out["Form"] = string(utf16.Decode(name))
	}
	if size(b) >= 200 && flags&0x2000000 != 0 {
		out["Media ID"] = fmt.Sprint(binary.LittleEndian.Uint32(b[196:]))
	}
	return out
}
func incompatible(m map[string]string) string {
	for k, v := range map[string]string{"Scale": "100%", "Copies": "1", "Sides": "Single"} {
		if got := m[k]; got != "" && got != v {
			return "Set " + k + " to " + v + " and capture again."
		}
	}
	form := strings.ToLower(m["Form"])
	if strings.Contains(form, "borderless") || strings.Contains(form, "no margins") {
		return "Disable borderless and capture again."
	}
	return ""
}
func validJob(q setup) bool {
	return q.Pages >= 1 && q.Pages <= 1000 && q.Width >= 36 && q.Height >= 36 && q.Width <= 14400 && q.Height <= 14400
}
func matches(q setup, w, h float64) bool { return math.Abs(q.Width-w) < 3 && math.Abs(q.Height-h) < 3 }
func decodePage(src []byte, q setup) (*image.RGBA, error) {
	cfg, e := png.DecodeConfig(bytes.NewReader(src))
	if e != nil || cfg.Width < 1 || cfg.Height < 1 || int64(cfg.Width)*int64(cfg.Height) > 36000000 || math.Abs(float64(cfg.Width)*q.Height/q.Width-float64(cfg.Height)) > 3 {
		return nil, errors.New("Invalid print raster or page proportions.")
	}
	im, e := png.Decode(bytes.NewReader(src))
	if e != nil {
		return nil, e
	}
	if pix, ok := im.(*image.RGBA); ok {
		return pix, nil
	}
	pix := image.NewRGBA(im.Bounds())
	draw.Draw(pix, pix.Bounds(), im, image.Point{}, draw.Src)
	return pix, nil
}

type pageRequest struct {
	index int
	body  []byte
	reply chan error
}
type batch struct {
	id   string
	in   chan pageRequest
	done chan struct{}
}

var jobs struct {
	sync.Mutex
	active *batch
}

func runBatch(b *batch, q setup, started chan error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer func() { jobs.Lock(); jobs.active = nil; close(b.done); jobs.Unlock() }()
	report, config, err := loadDriver(q, false)
	if err == nil && report.Warning != "" {
		err = errors.New(report.Warning)
	}
	if err != nil {
		started <- err
		return
	}
	job, err := startDriver(config, q)
	started <- err
	if err != nil {
		return
	}
	finished := false
	defer func() {
		if !finished {
			job.Abort()
		}
	}()
	for i := 1; i <= q.Pages; i++ {
		select {
		case <-time.After(3 * time.Minute):
			return
		case req := <-b.in:
			if req.index == 0 {
				req.reply <- nil
				return
			}
			if req.index != i {
				req.reply <- errors.New("Unexpected page order. Job stopped.")
				return
			}
			pix, e := decodePage(req.body, q)
			if e == nil {
				e = job.Page(pix)
			}
			if e == nil && i == q.Pages {
				e = job.Finish()
				finished = e == nil
			}
			req.reply <- e
			if e != nil {
				return
			}
		}
	}
}
func jobRoute(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	fail := func(s string) { http.Error(w, s, 400) }
	if r.Method != "POST" || r.Header.Get("Origin") != "http://"+addr || !authorizedApp(r) || r.Header.Get("X-Foil-Action") != "1" {
		http.Error(w, "Desktop only", 403)
		return
	}
	if loadDriver == nil {
		fail("Windows driver unavailable.")
		return
	}
	op := strings.TrimPrefix(r.URL.Path, "/native/job/")
	if op == "page" || op == "cancel" {
		jobs.Lock()
		b := jobs.active
		jobs.Unlock()
		if b == nil || b.id != r.Header.Get("X-Job") {
			fail("Job expired. Check the Windows queue.")
			return
		}
		req := pageRequest{reply: make(chan error, 1)}
		if op == "page" {
			if _, e := fmt.Sscanf(r.Header.Get("X-Page"), "%d", &req.index); e != nil || req.index < 1 {
				fail("Invalid page.")
				return
			}
			body, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 150<<20))
			if e != nil {
				fail("Page too large.")
				return
			}
			req.body = body
		}
		select {
		case b.in <- req:
		case <-b.done:
			fail("Job ended.")
			return
		case <-r.Context().Done():
			return
		}
		if e := <-req.reply; e != nil {
			fail(e.Error())
			return
		}
		w.WriteHeader(204)
		return
	}
	var q setup
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 12<<20)).Decode(&q) != nil || q.Name == "" || strings.ContainsRune(q.Name, 0) {
		fail("Choose a printer.")
		return
	}
	if op == "diagnose" {
		q.Action = "diagnose"
		q.Token = ""
	} else if op != "capture" {
		q.Action = ""
	} else if q.Action != "" && q.Action != "auto" && q.Action != "quick" && q.Action != "learn" {
		fail("Invalid setup action.")
		return
	}
	if op != "diagnose" && op != "capture" && q.Token == "" {
		fail("Capture the driver settings first.")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	switch op {
	case "diagnose", "capture", "compare":
		if !driverBusy.TryLock() {
			fail("Finish the current settings dialog first.")
			return
		}
		defer driverBusy.Unlock()
		report, _, e := loadDriver(q, op == "capture")
		if e != nil {
			fail(e.Error())
			return
		}
		json.NewEncoder(w).Encode(report)
	case "start":
		if !validJob(q) {
			fail("Invalid paper size or page count.")
			return
		}
		jobs.Lock()
		if jobs.active != nil {
			jobs.Unlock()
			fail("Another print is in progress.")
			return
		}
		b := &batch{rand.Text(), make(chan pageRequest), make(chan struct{})}
		jobs.active = b
		jobs.Unlock()
		ready := make(chan error, 1)
		go runBatch(b, q, ready)
		if e := <-ready; e != nil {
			fail(e.Error())
			return
		}
		json.NewEncoder(w).Encode(b.id)
	default:
		fail("Unknown request.")
	}
}

// Only offer reviewed stock combinations. Driver IDs are resolved locally.
func stockSpec(recipe string) (int, string) {
	switch recipe {
	case "matte":
		return 1, "Premium Presentation Paper Matte"
	case "index":
		return 1, "Plain Paper"
	case "blue":
		return 9, "Premium Photo Paper Semi-Gloss"
	}
	return 0, ""
}
func stockID(labels []string, ids []uint32, target string) uint32 {
	if len(labels) != len(ids) {
		return 0
	}
	clean := func(s string) string {
		return strings.NewReplacer(" ", "", "-", "", "/", "").Replace(strings.ToLower(strings.TrimSpace(s)))
	}
	var match uint32
	for i, s := range labels {
		if clean(s) == clean(target) || (target == "Plain Paper" && clean(s) == "plainpaperbrightwhitepaper") {
			if match != 0 {
				return 0
			}
			match = ids[i]
		}
	}
	return match
}
func seedStock(src []byte, recipe string, tray, media uint32) []byte {
	paper, _ := stockSpec(recipe)
	if paper == 0 || !modeOK(src) {
		return nil
	}
	b := bytes.Clone(src)
	flags := binary.LittleEndian.Uint32(b[72:])
	put := func(mask uint32, off int, v int) {
		if flags&mask != 0 {
			binary.LittleEndian.PutUint16(b[off:], uint16(v))
		}
	}
	put(1, 76, 1)
	if flags&2 != 0 {
		put(2, 78, paper)
		// Discard conflicting custom dimensions and the old form name.
		flags &^= 4 | 8 | 65536
		clear(b[80:84])
		clear(b[102:166])
	}
	put(16, 84, 100)
	put(256, 86, 1)
	if tray > 0 && tray <= 65535 {
		put(512, 88, int(tray))
	}
	if flags&1024 != 0 {
		put(1024, 90, -4)
		flags &^= 8192
	}
	put(2048, 92, 2)
	put(4096, 94, 1)
	if media > 0 && size(b) >= 200 && flags&0x2000000 != 0 {
		binary.LittleEndian.PutUint32(b[196:], media)
	}
	binary.LittleEndian.PutUint32(b[72:], flags)
	return b
}

type inspection struct {
	Color, Thick, Note      string
	States, Actual, Targets map[string]string
	Changes                 []string
	Learned                 bool
	Features                []string
	Mode                    []byte `json:",omitempty"`
	Checks                  map[string]string
	Recipe                  string
}

func (v *inspection) verify(b []byte, recipe string, tray, id uint32) bool {
	v.Mode = nil
	v.Recipe = recipe
	m := modeInfo(b)
	expected := map[string]string{"Color": "Color", "Orientation": "Portrait", "Paper": "Letter", "Sides": "Single", "Scale": "100%", "Copies": "1", "Quality": "High", "Tray ID": fmt.Sprint(tray), "Media ID": fmt.Sprint(id)}
	if recipe == "blue" {
		expected["Paper"] = "A4"
	}
	v.Checks = map[string]string{}
	v.Targets = expected
	if v.Actual == nil {
		v.Actual = map[string]string{}
	}
	for k, val := range m {
		if v.Actual[k] == "" {
			v.Actual[k] = val
		}
	}
	for k, want := range expected {
		state := "matched"
		if want == "0" || m[k] == "" || (k == "Quality" && m[k] != "High" && m[k] != "Low" && m[k] != "Draft" && m[k] != "Medium") {
			state = "unverified"
		} else if m[k] != want {
			state = "different"
		}
		v.Checks[k] = state

	}
	for k, state := range map[string]string{"Epson color mode": v.Color, "Thick Paper": v.Thick} {
		if state == "" {
			state = "unverified"
		}
		v.Checks[k] = state

	}
	v.Targets["Epson color mode"] = "EPSON Vivid"
	v.Targets["Thick Paper"] = "Off"
	if recipe == "blue" {
		v.Targets["Epson color mode"] = "EPSON Standard"
		v.Targets["Thick Paper"] = "On"
	}
	v.Targets["Bidirectional"] = "Off"
	v.Targets["Borderless"] = "Off"
	v.Targets["Tray ID"] = "Rear Paper Feeder"
	_, v.Targets["Media ID"] = stockSpec(recipe)
	v.Checks["Bidirectional"] = "unverified"
	v.Checks["Borderless"] = "unverified"
	if val := v.Actual["Color"]; v.States["Color"] != "" {
		v.Actual["Epson color mode"] = val
	}
	for k, state := range v.States {
		label := k
		if k == "Color" {
			label = "Epson color mode"
			v.Actual["Color"] = m["Color"]
		}
		if k == "Thick" {
			label = "Thick Paper"
		}
		if _, exists := v.Checks[label]; !exists {
			continue
		}
		if state == "different" || v.Checks[label] == "unverified" {
			v.Checks[label] = state
		}
	}
	for k, label := range map[string]string{"Epson color mode": "Color", "Thick Paper": "Thick"} {
		if v.Checks[k] == "matched" {
			v.Actual[k] = v.Targets[k]
		} else if label == "Thick" {
			v.Actual[k] = v.Actual[label]
		}
	}
	ok := true
	for _, state := range v.Checks {
		if state != "matched" {
			ok = false
		}
	}
	return ok && incompatible(m) == ""
}

func learnChanges(before, after []byte) []string {
	old, next := modeInfo(before), modeInfo(after)
	list := []string{}
	for _, k := range []string{"Orientation", "Paper", "Scale", "Copies", "Tray ID", "Quality", "Color", "Sides", "Media ID", "Form"} {
		if old[k] != next[k] {
			list = append(list, k+" "+old[k]+" → "+next[k])
		}
	}
	if !bytes.Equal(extra(before), extra(after)) {
		list = append(list, "Private Epson settings changed (individual options may be hidden)")
	}
	if len(list) == 0 {
		list = append(list, "No changes detected in the job settings")
	}
	return list
}

// Quick Print never opens preferences. Abort known feed or geometry conflicts.
func quickConflict(v inspection) string {
	for _, k := range []string{"Tray ID", "Media ID", "Orientation", "Scale", "Paper", "Color", "Sides", "Copies", "Borderless"} {
		if v.Checks[k] == "different" {
			return "Epson did not accept " + k + " (" + v.Targets[k] + "). Check the rear feeder or use Advanced printing."
		}
	}
	return ""
}
