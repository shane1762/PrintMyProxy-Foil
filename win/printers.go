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

var printerHealth func(string) health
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
		Name   string
		Open   bool
		Status bool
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
		if q.Status {
			state := health{Message: "Status unavailable"}
			if printerHealth != nil {
				state = printerHealth(q.Name)
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(state)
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

type health struct {
	Message string
	Blocked bool
	Ink     string
	Pending uint32
}

func healthOf(flags, attributes, jobs uint32) health {
	h := health{Pending: jobs, Ink: "Level unavailable"}
	if attributes&0x400 != 0 {
		flags |= 0x80
	}
	var labels []string
	for _, v := range []struct {
		mask  uint32
		label string
		block bool
	}{
		{0x80, "Offline", true}, {1, "Paused", true}, {2, "Printer error", true}, {8, "Paper jam", true}, {16, "Out of paper", true}, {32, "Manual feed", false}, {64, "Paper problem", true}, {0x1000, "Unavailable", true}, {0x100000, "Needs attention", true}, {0x400000, "Cover open", true}, {0x80000, "Page rejected", true}, {0x400, "Printing", false}, {0x200, "Busy", false}, {0x8000, "Warming up", false}, {0x800000, "Connecting", false}, {0x1000000, "Power save", false},
	} {
		if flags&v.mask != 0 {
			labels = append(labels, v.label)
			h.Blocked = h.Blocked || v.block
		}
	}
	if flags&0x20000 != 0 {
		h.Ink = "Low supply reported"
	}
	if flags&0x40000 != 0 {
		h.Ink = "Empty supply reported"
		h.Blocked = true
	}
	h.Message = strings.Join(labels, " · ")
	if h.Message == "" {
		h.Message = "No queue errors reported"
	}
	return h
}
