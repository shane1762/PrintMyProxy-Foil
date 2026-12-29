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
func TestUpdates(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	dir := t.TempDir()
	exe := filepath.Join(dir, "old.exe")
	os.WriteFile(exe, []byte("original"), 0600)
	c := channel{dir, pub}
	for _, test := range []string{"downgrade", "forged", "damaged", "good"} {
		m := manifest{Build: build + 1, SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte("new")))}
		if test == "downgrade" {
			m.Build--
		}
		m.Signature = ed25519.Sign(priv, []byte(fmt.Sprintf("PMP-Foil-win64/%d/%s", m.Build, m.SHA256)))
		if test == "forged" {
			m.Signature[0] ^= 1
		}
		b, _ := json.Marshal(m)
		os.WriteFile(filepath.Join(dir, "foil.json"), b, 0600)
		file := "new"
		if test == "damaged" {
			file = "corrupt"
		}
		os.WriteFile(filepath.Join(dir, "PrintMyProxy-Foil.exe"), []byte(file), 0600)
		result := c.check(exe)
		contents, _ := os.ReadFile(exe)
		want := "original"
		if test == "good" {
			want = "new"
		}
		if string(contents) != want {
			t.Fatal(test, result)
		}
	}
}
