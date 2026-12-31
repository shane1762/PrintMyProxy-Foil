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
