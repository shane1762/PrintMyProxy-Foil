package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"strings"

	"time"
)

//go:embed all:site
var assets embed.FS

const addr = "127.0.0.1:48739"

var upstream = &http.Client{Timeout: 35 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
var routes = map[string]string{"sources": "/2/sources/", "searchEngineHealth": "/2/searchEngineHealth/", "editorSearchV3": "/3/editorSearch/", "editorSearchV2": "/2/editorSearch/", "cards": "/2/cards/"}

func bridge(w http.ResponseWriter, r *http.Request) {
	path := routes[strings.TrimPrefix(r.URL.Path, "/native/mpcfill/")]
	if path == "" || r.Method != "POST" || r.Header.Get("Origin") != "http://"+addr || r.Header.Get("Content-Type") != "application/json" {
		http.Error(w, "Blocked request", 403)
		return
	}
	var q struct {
		BaseURL string
		Body    json.RawMessage
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&q) != nil || q.BaseURL != "https://mpcfill.com" {
		http.Error(w, "Use https://mpcfill.com in Foil Edition.", 400)
		return
	}
	method := "POST"
	if path == routes["sources"] || path == routes["searchEngineHealth"] {
		method = "GET"
		q.Body = nil
	}
	req, _ := http.NewRequestWithContext(r.Context(), method, "https://mpcfill.com"+path, bytes.NewReader(q.Body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "PrintMyProxy-Foil/1.3")
	res, err := upstream.Do(req)
	if err != nil {
		http.Error(w, "Could not reach MPCFill", 502)
		return
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		http.Error(w, "MPCFill: "+res.Status, res.StatusCode)
		return
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 32<<20))
	if err != nil || !json.Valid(data) {
		http.Error(w, "Invalid MPCFill response", 502)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}
func handler() http.Handler {
	mime.AddExtensionType(".js", "text/javascript")
	mime.AddExtensionType(".wasm", "application/wasm")
	mime.AddExtensionType(".css", "text/css")
	root, _ := fs.Sub(assets, "site")
	files := http.FileServerFS(root)
	index, _ := fs.ReadFile(root, "index.html")
	index = bytes.Replace(index, []byte("<head>"), []byte("<head><script>window.__FOIL_DESKTOP__=true</script><script defer src=\"/native/panel.js\"></script>"), 1)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != addr {
			http.Error(w, "Forbidden", 403)
			return
		}
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		switch {
		case strings.HasPrefix(r.URL.Path, "/native/job/"):
			jobRoute(w, r)
		case r.URL.Path == "/native/scan":
			scanRoute(w, r)
		case r.URL.Path == "/native/printers":
			printerRoute(w, r)
		case strings.HasPrefix(r.URL.Path, "/native/account/"):
			accountRoute(w, r)
		case strings.HasPrefix(r.URL.Path, "/native/archidekt/"):
			archidekt(w, r)
		case strings.HasPrefix(r.URL.Path, "/native/mpcfill/"):
			bridge(w, r)
		case r.URL.Path == "/native/backup-verified":
			if r.Method != "POST" || r.Header.Get("Origin") != "http://"+addr || r.Header.Get("X-Foil-Action") != "1" {
				http.Error(w, "Forbidden", 403)
				return
			}
			updates.Lock()
			if updates.Phase == "ready" {
				updates.verifiedBackup = updates.ready.Build
			}
			updates.Unlock()
			w.WriteHeader(204)
		case r.URL.Path == "/native/status":
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(updates.snapshot())
		case r.URL.Path == "/native/panel.js":
			w.Header().Set("Content-Type", "text/javascript")
			w.Header().Set("Cache-Control", "no-store")
			w.Write(panel)
		case strings.HasPrefix(r.URL.Path, "/native/update/"):
			updates.action(w, r)
		case r.URL.Path == "/":
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(index)
		default:
			files.ServeHTTP(w, r)
		}
	})
}

//go:embed panel.js
var panel []byte

func (a *manager) action(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" || r.Header.Get("Origin") != "http://"+addr || r.Header.Get("X-Foil-Action") != "1" {
		http.Error(w, "Forbidden", 403)
		return
	}
	action := strings.TrimPrefix(r.URL.Path, "/native/update/")
	if action == "check" {
		a.start()
		w.WriteHeader(202)
		return
	}
	a.Lock()
	defer a.Unlock()
	valid := action == "restart" && a.Phase == "ready" || action == "rollback" && a.Previous != "" && (a.Phase == "current" || a.Phase == "error")
	if !valid || a.exit == nil || a.closing || a.Paused {
		http.Error(w, "Action unavailable", 409)
		return
	}
	a.closing = true
	w.WriteHeader(202)
	go a.exit(action)
}
