package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

//go:embed channel.json
var channelBytes []byte

const build = 120

type channel struct {
	Base string
	Key  []byte
}
type manifest struct {
	Build                    int
	SHA256                   string
	Signature                []byte
	Version, Upstream, Notes string
	Details                  []byte
}

func (m manifest) valid(key []byte) bool {
	return len(key) == ed25519.PublicKeySize && len(m.SHA256) == 64 && ed25519.Verify(key, []byte(fmt.Sprintf("PMP-Foil-win64/%d/%s", m.Build, m.SHA256)), m.Signature)
}
func (c channel) open(name string) (io.ReadCloser, error) {
	if filepath.IsAbs(c.Base) {
		return os.Open(filepath.Join(c.Base, name))
	}
	u, e := url.Parse(c.Base)
	if e != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
		return nil, fmt.Errorf("invalid HTTPS feed")
	}
	client := http.Client{Timeout: 5 * time.Minute, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) > 6 || r.URL.Scheme != "https" {
			return http.ErrUseLastResponse
		}
		return nil
	}}
	r, e := client.Get(strings.TrimRight(c.Base, "/") + "/" + name)
	if e != nil {
		return nil, e
	}
	if r.StatusCode != 200 {
		r.Body.Close()
		return nil, fmt.Errorf("feed: %s", r.Status)
	}
	return sized{r.Body, r.ContentLength}, nil
}

//go:embed legacy.json
var legacy []byte

//go:embed upstream.txt
var original string

//go:embed notes.txt
var notes string

const version = "6.1"
const limit = 300 << 20

type view struct {
	Phase, Message, Installed, Upstream, Latest, LatestBase, Checked, Notes, Previous string
	Build, Available                                                                  int
	Bytes, Total                                                                      int64
	Paused                                                                            bool
}
type manager struct {
	sync.Mutex
	view
	exe            string
	source         channel
	ready          manifest
	exit           func(string)
	closing        bool
	verifiedBackup int
}

var updates *manager

func (m manifest) authentic(k []byte) bool {
	if !m.valid(k) {
		return false
	}
	if m.Build == 52612609872 && m.Version == "" {
		return true
	}
	return ed25519.Verify(k, []byte(fmt.Sprintf("%d\n%s\n%s\n%s\n%s", m.Build, m.SHA256, m.Version, m.Upstream, m.Notes)), m.Details)
}
func readManifest(path string) manifest {
	var m manifest
	if f, e := os.Open(path); e == nil {
		defer f.Close()
		json.NewDecoder(io.LimitReader(f, 65536)).Decode(&m)
	}
	return m
}
func digest(path string) string {
	f, e := os.Open(path)
	if e != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	if n, e := io.Copy(h, io.LimitReader(f, limit)); e != nil || n >= limit {
		return ""
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}
func (a *manager) prior() manifest {
	sum := digest(a.exe + ".previous")
	if sum == "" {
		return manifest{}
	}
	var old manifest
	json.Unmarshal(legacy, &old)
	for _, m := range []manifest{old, readManifest(a.exe + ".previous.json")} {
		if m.Build < build && m.SHA256 == sum && m.authentic(a.source.Key) {
			if m.Version == "" {
				m.Version = "1.2"
			}
			return m
		}
	}
	return manifest{}
}
func save(path string, b []byte) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".foil-state-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	closed := f.Close()
	if e != nil {
		return e
	}
	if closed != nil {
		return closed
	}
	return os.Rename(f.Name(), path)
}
func newManager(exe string, paused bool) *manager {
	a := &manager{exe: exe, view: view{Phase: "idle", Installed: version, Build: build, Upstream: "v" + strings.TrimSpace(original), Notes: strings.TrimSpace(notes), Paused: paused}}
	json.Unmarshal(channelBytes, &a.source)
	if data, e := os.ReadFile(exe + ".checked"); e == nil {
		if _, e = time.Parse(time.RFC3339, string(data)); e == nil {
			a.Checked = string(data)
		}
	}
	if paused {
		a.Message = "Using the previous version. Updates are paused."
	}
	return a
}
func (a *manager) snapshot() view { a.Lock(); defer a.Unlock(); return a.view }
func (a *manager) begin() bool {
	a.Lock()
	defer a.Unlock()
	if a.Paused || a.closing || a.Phase == "checking" || a.Phase == "downloading" || a.Phase == "ready" {
		return false
	}
	a.Phase = "checking"
	a.Message = "Checking GitHub…"
	a.Bytes = 0
	a.Total = 0
	return true
}
func (a *manager) start() {
	if a.begin() {
		go a.check()
	}
}
func (a *manager) schedule() {
	if a.Paused {
		return
	}
	go func() {
		if m := a.prior(); m.Build > 0 {
			a.Lock()
			a.Previous = fmt.Sprintf("%s · build %d", m.Version, m.Build)
			a.Unlock()
		}
	}()
	a.start()
	tick := time.NewTicker(time.Hour)
	defer tick.Stop()
	for range tick.C {
		a.start()
	}
}
func (a *manager) fail(s string) { a.Lock(); defer a.Unlock(); a.Phase = "error"; a.Message = s }
func (a *manager) check() {
	f, e := a.source.open("foil.json")
	if e != nil {
		a.fail("Could not reach the update feed. Check your connection and try again.")
		return
	}
	var m manifest
	e = json.NewDecoder(io.LimitReader(f, 65536)).Decode(&m)
	f.Close()
	if e != nil || !m.authentic(a.source.Key) {
		a.fail("Update signature rejected. Your current version is unchanged.")
		return
	}
	if m.Build == build && m.SHA256 == digest(a.exe) {
		b, _ := json.Marshal(m)
		save(a.exe+".current", b)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	save(a.exe+".checked", []byte(now))
	a.Lock()
	a.Checked = now
	a.Available = m.Build
	a.Latest = m.Version
	a.LatestBase = m.Upstream
	if m.Version == "" {
		a.Latest = "1.2"
		a.LatestBase = "v2.4.8"
	}
	if m.Build >= build && m.Notes != "" {
		a.Notes = m.Notes
	}
	if m.Build <= build {
		a.Phase = "current"
		a.Message = "You’re up to date."
		if m.Build < build {
			a.Message = "Installed build is newer than the feed."
		}
		a.Unlock()
		return
	}
	a.Phase = "downloading"
	a.Message = "Downloading update…"
	a.Unlock()
	if digest(a.exe+".pending") != m.SHA256 {
		if e := a.download(m); e != nil {
			a.fail(e.Error())
			return
		}
	}
	a.Lock()
	defer a.Unlock()
	a.ready = m
	a.Phase = "ready"
	a.Message = "Verified and ready. Restart now or close and reopen later."
}
func (a *manager) download(m manifest) error {
	f, e := a.source.open("PrintMyProxy-Foil.exe")
	if e != nil {
		return errors.New("Download unavailable. Try again later.")
	}
	defer f.Close()
	if info, ok := f.(interface{ Size() int64 }); ok {
		a.Lock()
		a.Total = info.Size()
		a.Unlock()
	}
	tmp, e := os.CreateTemp(filepath.Dir(a.exe), ".foil-*.tmp")
	if e != nil {
		return errors.New("Place the app in a writable folder to install updates.")
	}
	defer os.Remove(tmp.Name())
	h := sha256.New()
	n, e := io.Copy(io.MultiWriter(tmp, h, a), io.LimitReader(f, limit))
	closed := tmp.Close()
	if closed != nil || e != nil || n >= limit || fmt.Sprintf("%x", h.Sum(nil)) != m.SHA256 {
		return errors.New("Download incomplete or damaged. Your current version is unchanged.")
	}
	if os.Rename(tmp.Name(), a.exe+".pending") != nil {
		return errors.New("Could not stage the download. Check folder permissions.")
	}
	return nil
}
func (a *manager) Write(b []byte) (int, error) {
	a.Lock()
	a.Bytes += int64(len(b))
	a.Unlock()
	return len(b), nil
}

type sized struct {
	io.ReadCloser
	length int64
}

func (s sized) Size() int64 { return s.length }

// Apply only after the window closes. Preserve both the executable and its signed receipt.
func (a *manager) apply() error {
	a.Lock()
	defer a.Unlock()
	m := a.ready
	exe := a.exe
	if a.Phase != "ready" {
		return nil
	}
	if !m.authentic(a.source.Key) || m.Build <= build || digest(exe+".pending") != m.SHA256 {
		return errors.New("Update verification failed. Original retained.")
	}
	receipt := readManifest(exe + ".receipt")
	if receipt.Build != build || !receipt.authentic(a.source.Key) || receipt.SHA256 != digest(exe) {
		// A direct download has no receipt. The running build is recorded on a successful check.
		receipt = readManifest(exe + ".current")
	}
	b, _ := json.Marshal(receipt)
	if save(exe+".previous.json", b) != nil {
		return errors.New("Cannot write rollback information. Update deferred.")
	}
	if os.Rename(exe, exe+".previous") != nil {
		return errors.New("Cannot move the running app. Update deferred.")
	}
	if os.Rename(exe+".pending", exe) != nil {
		if os.Rename(exe+".previous", exe) != nil {
			return errors.New("Restore the .previous backup before reopening.")
		}
		return errors.New("Could not install the update. Original restored.")
	}
	b, _ = json.Marshal(m)
	save(exe+".receipt", b)
	return nil
}
