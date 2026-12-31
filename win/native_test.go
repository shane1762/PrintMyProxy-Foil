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

func TestRecipe(t *testing.T) {
	b := make([]byte, 224)
	put := binary.LittleEndian
	put.PutUint16(b[68:], 220)
	put.PutUint16(b[70:], 4)
	put.PutUint32(b[72:], 0x2013f1f)
	copy(b[220:], "test")
	for k, paper := range map[string]string{"matte": "Letter", "index": "Letter", "blue": "A4"} {
		x := seedStock(b, k, 18, 300)
		m := modeInfo(x)
		if m["Paper"] != paper || m["Scale"] != "100%" || m["Copies"] != "1" || m["Orientation"] != "Portrait" || m["Sides"] != "Single" || m["Media ID"] != "300" || m["Tray ID"] != "18" || m["Quality"] != "High" || m["Color"] != "Color" || string(extra(x)) != "test" || word(b, 78) != 0 {
			t.Fatal(m)
		}
	}
	if seedStock(b, "invalid", 1, 1) != nil {
		t.Fatal("unknown recipe")
	}
	put.PutUint32(b[72:], 0)
	if len(modeInfo(seedStock(b, "index", 3, 9))) != 0 {
		t.Fatal("unsupported fields enabled")
	}
	if stockID([]string{"Rear Paper Feed Slot", "Rear Paper Feeder"}, []uint32{1, 7}, "Rear Paper Feeder") != 7 || stockID([]string{"Plain Paper", "Plain Paper"}, []uint32{1, 2}, "Plain Paper") != 0 {
		t.Fatal("unsafe tray or media match")
	}
}
func TestVerification(t *testing.T) {
	b := make([]byte, 220)
	binary.LittleEndian.PutUint16(b[68:], 220)
	binary.LittleEndian.PutUint32(b[72:], 0x2013f1f)
	x := seedStock(b, "blue", 6, 32)
	v := inspection{Color: "matched", Thick: "matched", Mode: x, States: map[string]string{"Borderless": "matched", "Bidirectional": "matched"}}
	if !v.verify(x, "blue", 6, 32) || v.Mode != nil {
		t.Fatal(v)
	}
	if v.verify(x, "index", 6, 32) || v.verify(x, "blue", 0, 32) {
		t.Fatal("missing or mismatched fields")
	}
	v.Thick = ""
	if v.verify(x, "blue", 6, 32) || v.Checks["Thick Paper"] != "unverified" {
		t.Fatal(v)
	}
}

func TestLearnedAndTicket(t *testing.T) {
	b := make([]byte, 224)
	binary.LittleEndian.PutUint16(b[68:], 220)
	binary.LittleEndian.PutUint16(b[70:], 4)
	binary.LittleEndian.PutUint32(b[72:], 0x2013f1f)
	x := seedStock(b, "matte", 6, 32)
	y := bytes.Clone(x)
	y[222] = 92
	if got := learnChanges(x, y); len(got) != 1 || got[0][:7] != "Private" {
		t.Fatal(got)
	}
	v := inspection{Color: "matched", Thick: "matched", States: map[string]string{"Quality": "different", "Borderless": "matched", "Bidirectional": "matched"}, Actual: map[string]string{"Quality": "Standard"}}
	if v.verify(x, "matte", 6, 32) || v.Checks["Quality"] != "different" || v.Actual["Quality"] != "Standard" {
		t.Fatal(v)
	}
	v.States["Quality"] = "matched"
	delete(v.States, "Bidirectional")
	if v.verify(x, "matte", 6, 32) || v.Checks["Bidirectional"] != "unverified" {
		t.Fatal(v)
	}
}

func TestQuickRejectsWrongStock(t *testing.T) {
	v := inspection{Checks: map[string]string{"Thick Paper": "unverified", "Quality": "different", "Paper": "matched", "Tray ID": "matched"}}
	if quickConflict(v) != "" {
		t.Fatal("Optional fields should not require calibration")
	}
	for _, k := range []string{"Paper", "Tray ID", "Media ID", "Borderless", "Scale"} {
		v.Checks[k] = "different"
		if quickConflict(v) == "" {
			t.Fatal(k)
		}
		v.Checks[k] = "matched"
	}
}
