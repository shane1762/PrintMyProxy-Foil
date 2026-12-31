package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/png"
	"net/http/httptest"
	"testing"
)

func TestNativeSizes(t *testing.T) {
	q := setup{Pages: 2, Width: 612, Height: 792}
	if !validJob(q) || !matches(q, 612, 792) || matches(q, 595, 842) || matches(q, 792, 612) {
		t.Fatal("paper check")
	}
	for _, n := range []int{-1, 0, 1001} {
		q.Pages = n
		if validJob(q) {
			t.Fatal(n)
		}
	}
}
func TestNativeMode(t *testing.T) {
	b := make([]byte, 224)
	binary.LittleEndian.PutUint16(b[68:], 220)
	b[70] = 4
	b[220] = 17
	binary.LittleEndian.PutUint32(b[72:], 0x1110)
	b[84] = 100
	b[86] = 1
	b[94] = 1
	if !modeOK(b) || extra(b)[0] != 17 || modeOK(b[:223]) || incompatible(modeInfo(b)) != "" {
		t.Fatal(modeInfo(b))
	}
	for _, i := range []int{84, 86, 94} {
		saved := b[i]
		b[i] = 2
		if incompatible(modeInfo(b)) == "" {
			t.Fatal(i)
		}
		b[i] = saved
	}
	if incompatible(map[string]string{"Form": "Letter borderless"}) == "" {
		t.Fatal("borderless")
	}
}

type fakeJob struct{ pages, done, aborted int }

func (f *fakeJob) Page(*image.RGBA) error { f.pages++; return nil }
func (f *fakeJob) Finish() error          { f.done++; return nil }
func (f *fakeJob) Abort()                 { f.aborted++ }
func TestNativeBatches(t *testing.T) {
	load, start := loadDriver, startDriver
	defer func() { loadDriver, startDriver = load, start }()
	loadDriver = func(q setup, edit bool) (statusReport, binding, error) {
		v := statusReport{}
		if q.Token == "bad" {
			v.Warning = "Mismatch"
		}
		return v, binding{}, nil
	}
	var data bytes.Buffer
	png.Encode(&data, image.NewRGBA(image.Rect(0, 0, 68, 88)))
	for _, test := range []struct {
		token                string
		order                []int
		pages, done, aborted int
	}{
		{"good", []int{1, 2}, 2, 1, 0}, {"good", []int{1, 0}, 1, 0, 1}, {"good", []int{2}, 0, 0, 1}, {"bad", nil, 0, 0, 0},
	} {
		j := new(fakeJob)
		startDriver = func(binding, setup) (printerJob, error) { return j, nil }
		b := &batch{"test", make(chan pageRequest), make(chan struct{})}
		ready := make(chan error, 1)
		go runBatch(b, setup{Token: test.token, Width: 612, Height: 792, Pages: 2}, ready)
		if e := <-ready; (e != nil) != (test.token == "bad") {
			t.Fatal(e)
		}
		for _, i := range test.order {
			reply := make(chan error, 1)
			b.in <- pageRequest{i, data.Bytes(), reply}
			<-reply
		}
		<-b.done
		if *j != (fakeJob{test.pages, test.done, test.aborted}) {
			t.Fatal(j)
		}
	}
}
func TestNativeDenied(t *testing.T) {
	r := httptest.NewRequest("POST", "http://"+addr+"/native/job/start", nil)
	w := httptest.NewRecorder()
	jobRoute(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
}
