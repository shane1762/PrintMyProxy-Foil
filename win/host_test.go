package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type mock func(*http.Request) (*http.Response, error)

func (m mock) RoundTrip(r *http.Request) (*http.Response, error) { return m(r) }
func TestBridge(t *testing.T) {
	for name, path := range routes {
		upstream.Transport = mock(func(r *http.Request) (*http.Response, error) {
			if r.URL.String() != "https://mpcfill.com"+path {
				t.Fatal(r.URL)
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("{}"))}, nil
		})
		for _, ok := range []bool{true, false} {
			r := httptest.NewRequest("POST", "http://"+addr+"/native/mpcfill/"+name, strings.NewReader(`{"baseUrl":"https://mpcfill.com","body":{}}`))
			r.Header.Set("Content-Type", "application/json")
			if ok {
				r.Header.Set("Origin", "http://"+addr)
			}
			w := httptest.NewRecorder()
			handler().ServeHTTP(w, r)
			if (w.Code == 200) != ok {
				t.Fatal(w.Code)
			}
		}
	}
	upstream.Transport = nil
}
func TestCycle(t *testing.T) {
	pub, key, _ := ed25519.GenerateKey(rand.Reader)
	dir := t.TempDir()
	exe := filepath.Join(dir, "old.exe")
	write := func(p, s string) {
		t.Helper()
		if err := os.WriteFile(p, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(exe, "old")
	a := newManager(exe, false)
	a.source = channel{dir, pub}
	sign := func(n int, body string) manifest {
		m := manifest{Build: n, SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(body))), Version: "1.3", Upstream: "v2.4.8", Notes: "Notes"}
		m.Signature = ed25519.Sign(key, []byte(fmt.Sprintf("PMP-Foil-win64/%d/%s", n, m.SHA256)))
		m.Details = ed25519.Sign(key, []byte(fmt.Sprintf("%d\n%s\n%s\n%s\n%s", n, m.SHA256, m.Version, m.Upstream, m.Notes)))
		return m
	}
	run := func(m manifest, phase string) {
		b, _ := json.Marshal(m)
		write(filepath.Join(dir, "foil.json"), string(b))
		if !a.begin() || a.begin() {
			t.Fatal("parallel check allowed")
		}
		a.check()
		if a.Phase != phase {
			t.Fatalf("%+v", a.snapshot())
		}
	}
	run(sign(build-1, "old"), "current")
	run(sign(build, "old"), "current")
	if a.Checked == "" || newManager(exe, false).Checked != a.Checked {
		t.Fatal("did not persist time")
	}
	m := sign(build+1, "new")
	m.Notes = "forged"
	run(m, "error")
	m = sign(build+1, "new")
	m.Signature[0] ^= 1
	run(m, "error")
	m = sign(build+1, "new")
	write(filepath.Join(dir, "PrintMyProxy-Foil.exe"), "bad")
	run(m, "error")
	write(filepath.Join(dir, "PrintMyProxy-Foil.exe"), "new")
	run(m, "ready")
	if a.Bytes != 3 || a.begin() || digest(exe) == m.SHA256 {
		t.Fatal("stage")
	}
	write(exe+".pending", "bad")
	if a.apply() == nil {
		t.Fatal("tampered after staging")
	}
	write(exe+".pending", "new")
	if a.apply() != nil || digest(exe) != m.SHA256 || digest(exe+".previous") != sign(build, "old").SHA256 {
		t.Fatal("install")
	}
	prior := sign(build-1, "old")
	b, _ := json.Marshal(prior)
	write(exe+".previous.json", string(b))
	if a.prior().Build != build-1 {
		t.Fatal("rollback")
	}
	write(exe+".previous", "fake")
	if a.prior().Build != 0 {
		t.Fatal("unsafe rollback")
	}
	if newManager(exe, true).begin() {
		t.Fatal("paused")
	}
}
func TestRejectMissingReleaseDetails(t *testing.T) {
	a := newManager("sample", false)
	var m manifest
	legacy, err := os.ReadFile("legacy.json")
	if err != nil || json.Unmarshal(legacy, &m) != nil || !m.valid(a.source.Key) {
		t.Fatal("expected a genuine signed legacy executable hash")
	}
	if m.authentic(a.source.Key) {
		t.Fatal("accepted a release without signed details")
	}
	m.Version = "6.2"
	if m.authentic(a.source.Key) {
		t.Fatal("accepted unverified release details")
	}
}
func TestActions(t *testing.T) {
	a := newManager("sample", false)
	called := make(chan string, 1)
	a.exit = func(s string) { called <- s }
	request := func(action, origin string) int {
		r := httptest.NewRequest("POST", "http://"+addr+"/native/update/"+action, nil)
		r.Header.Set("Origin", origin)
		r.Header.Set("X-Foil-Action", "1")
		w := httptest.NewRecorder()
		a.action(w, r)
		return w.Code
	}
	if request("check", "https://example.org") != 403 || request("restart", "http://"+addr) != 409 || request("rollback", "http://"+addr) != 409 {
		t.Fatal("guard")
	}
	a.Phase = "ready"
	if request("restart", "http://"+addr) != 202 || <-called != "restart" || request("restart", "http://"+addr) != 409 {
		t.Fatal("restart")
	}
}

func TestBackupReceipt(t *testing.T) {
	old := updates
	defer func() { updates = old }()
	updates = &manager{ready: manifest{Build: 42}}
	updates.Phase = "ready"
	for _, origin := range []string{"", "http://" + addr} {
		r := httptest.NewRequest("POST", "http://"+addr+"/native/backup-verified", nil)
		r.Header.Set("Origin", origin)
		r.Header.Set("X-Foil-Action", "1")
		w := httptest.NewRecorder()
		handler().ServeHTTP(w, r)
		if origin == "" && (w.Code != 403 || updates.verifiedBackup != 0) {
			t.Fatal("Unexpected acknowledgment")
		}
		if origin != "" && (w.Code != 204 || updates.verifiedBackup != 42) {
			t.Fatal("Missing receipt")
		}
	}
}
