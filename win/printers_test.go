package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPrinterAccess(t *testing.T) {
	a, b, c := installedPrinters, preferences, printerDefaults
	defer func() { installedPrinters, preferences, printerDefaults = a, b, c }()
	installedPrinters = func() ([]string, error) { return []string{"ET-8550"}, nil }
	opens := 0
	preferences = func(string) error { opens++; return nil }
	printerDefaults = func(string) defaults { return defaults{Scale: 95} }
	for _, test := range []struct {
		key, name string
		status    int
	}{{"", "ET-8550", 403}, {accountKey, "missing", 400}, {accountKey, "ET-8550", 200}} {
		r := httptest.NewRequest("POST", "http://"+addr+"/native/printers", strings.NewReader(`{"Open":true,"Name":"`+test.name+`"}`))
		r.Header.Set("Origin", "http://"+addr)
		r.Header.Set("X-Foil-Session", test.key)
		r.Header.Set("X-Foil-Action", "1")
		w := httptest.NewRecorder()
		printerRoute(w, r)
		if w.Code != test.status {
			t.Fatal(w.Code)
		}
	}
	if opens != 1 {
		t.Fatal(opens)
	}
}
func TestQueueStatus(t *testing.T) {
	if !healthOf(0, 0x400, 1).Blocked || !healthOf(8|0x400, 0, 2).Blocked || !healthOf(0x40000, 0, 1).Blocked {
		t.Fatal("Missed queue error")
	}
	if h := healthOf(0x20000|0x400, 0, 4); h.Blocked || h.Pending != 4 || h.Ink != "Low supply reported" {
		t.Fatal(h)
	}
}
