package main

import (
	"context"
	"net/http"
	"time"
)

var acquireScan func(context.Context) ([]byte, error)
var scannerBusy = make(chan struct{}, 1)

func scanRoute(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != "POST" || r.Header.Get("Origin") != "http://"+addr || !authorizedApp(r) || r.Header.Get("X-Foil-Action") != "1" {
		http.Error(w, "Desktop only", 403)
		return
	}
	if acquireScan == nil {
		http.Error(w, "Windows scanner unavailable. Import a PNG or JPEG.", 503)
		return
	}
	select {
	case scannerBusy <- struct{}{}:
		defer func() { <-scannerBusy }()
	default:
		http.Error(w, "Another scan is open.", 409)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Minute)
	defer cancel()
	data, err := acquireScan(ctx)
	if err != nil {
		http.Error(w, "Windows scan failed. Check the WIA driver or import a PNG or JPEG.", 502)
		return
	}
	if len(data) == 0 {
		w.WriteHeader(204)
		return
	}
	if http.DetectContentType(data) != "image/png" {
		http.Error(w, "Unexpected scan format.", 502)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Write(data)
}
