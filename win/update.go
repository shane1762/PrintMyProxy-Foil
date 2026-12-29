package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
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
	Build     int
	SHA256    string
	Signature []byte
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
	return r.Body, nil
}
func (c channel) check(exe string) string {
	f, e := c.open("foil.json")
	if e != nil {
		return "Update feed unavailable. Will retry next launch."
	}
	defer f.Close()
	var m manifest
	if json.NewDecoder(io.LimitReader(f, 8192)).Decode(&m) != nil || !m.valid(c.Key) {
		return "Rejected an invalid update signature."
	}
	if m.Build <= build {
		return "Foil Edition is up to date."
	}
	status.Store("Downloading a verified Foil Edition release…")
	data, e := c.open("PrintMyProxy-Foil.exe")
	if e != nil {
		return "Update download unavailable."
	}
	defer data.Close()
	tmp, e := os.CreateTemp(filepath.Dir(exe), ".foil-*.tmp")
	if e != nil {
		return "Move the app to a writable folder for updates."
	}
	defer os.Remove(tmp.Name())
	h := sha256.New()
	n, e := io.Copy(io.MultiWriter(tmp, h), io.LimitReader(data, 300<<20))
	closed := tmp.Close()
	if closed != nil || e != nil || n >= 300<<20 || fmt.Sprintf("%x", h.Sum(nil)) != m.SHA256 {
		return "Update incomplete or invalid. Current version kept."
	}
	backup := exe + ".previous"
	if os.Rename(exe, backup) != nil {
		return "Windows blocked the update. Check folder permissions."
	}
	if os.Rename(tmp.Name(), exe) != nil {
		if os.Rename(backup, exe) != nil {
			return "Restore the .previous file before restarting."
		}
		return "Update failed. Original restored."
	}
	return "Ready to update. Save your project, close the app and open it again."
}
func update() {
	exe, e := os.Executable()
	if e != nil {
		return
	}
	raw := channelBytes
	var c channel
	if json.Unmarshal(raw, &c) != nil || len(c.Key) != 32 {
		status.Store("Invalid Foil Edition update settings.")
		return
	}
	status.Store(c.check(exe))
}
