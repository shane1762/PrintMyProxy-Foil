package main

import (
	"context"
	"net/http/httptest"
	"testing"
)

func TestScannerRoute(t *testing.T) {
	old := acquireScan
	defer func() { acquireScan = old }()
	n := 0
	acquireScan = func(ctx context.Context) ([]byte, error) {
		n++
		if n == 1 {
			return nil, nil
		}
		return []byte("\x89PNG\r\n\x1a\n"), nil
	}
	for i, want := range []int{403, 204, 200} {
		req := httptest.NewRequest("POST", "http://"+addr+"/native/scan", nil)
		req.Header.Set("Origin", "http://"+addr)
		req.Header.Set("X-Foil-Action", "1")
		if i > 0 {
			req.Header.Set("X-Foil-Session", accountKey)
		}
		w := httptest.NewRecorder()
		handler().ServeHTTP(w, req)
		if w.Code != want || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(w.Code)
		}
	}
}
