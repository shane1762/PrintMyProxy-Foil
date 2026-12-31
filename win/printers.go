package main

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
)

type defaults struct {
	Scale  int16
	Form   string
	Duplex int16
}

var installedPrinters func() ([]string, error)
var printerDefaults func(string) defaults
var preferences func(string) error

func printerRoute(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != "POST" || r.Header.Get("Origin") != "http://"+addr || !authorizedApp(r) || r.Header.Get("X-Foil-Action") != "1" {
		http.Error(w, "Desktop only", 403)
		return
	}
	var q struct {
		Name string
		Open bool
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&q) != nil {
		http.Error(w, "Invalid selection", 400)
		return
	}
	if installedPrinters == nil {
		http.Error(w, "Windows printer access unavailable", 503)
		return
	}
	names, err := installedPrinters()
	if err != nil {
		http.Error(w, "Cannot read Windows printers", 503)
		return
	}
	var d defaults
	if q.Name != "" || q.Open {
		if q.Name == "" || !slices.Contains(names, q.Name) || strings.ContainsAny(q.Name, "\x00\r\n\"") {
			http.Error(w, "Choose an installed printer", 400)
			return
		}
		if q.Open {
			if preferences(q.Name) != nil {
				http.Error(w, "Open Printing preferences from Windows Settings", 503)
				return
			}
		}
		d = printerDefaults(q.Name)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(struct {
		Names    []string
		Defaults defaults
	}{names, d})
}
