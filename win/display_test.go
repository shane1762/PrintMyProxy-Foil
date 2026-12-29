package main

import (
	"encoding/xml"
	"os"
	"testing"
)

func TestInitialSize(t *testing.T) {
	for _, test := range [][5]uint{
		{96, 1920, 1040, 1180, 760}, {120, 1920, 1040, 1475, 950},
		{144, 2560, 1380, 1770, 1140}, {192, 3840, 2070, 2360, 1520},
		{144, 1920, 1020, 1770, 1020}, {120, 1366, 720, 1366, 720}, {0, 0, 0, 1180, 760},
	} {
		w, h := initialSize(test[0], test[1], test[2])
		if w != test[3] || h != test[4] {
			t.Errorf("%v returned %d x %d", test, w, h)
		}
	}
}
func TestDPIManifest(t *testing.T) {
	raw, e := os.ReadFile("app.manifest")
	if e != nil {
		t.Fatal(e)
	}
	var doc struct {
		Application struct {
			Settings struct {
				Modern string `xml:"http://schemas.microsoft.com/SMI/2016/WindowsSettings dpiAwareness"`
				Legacy string `xml:"http://schemas.microsoft.com/SMI/2005/WindowsSettings dpiAware"`
			} `xml:"urn:schemas-microsoft-com:asm.v3 windowsSettings"`
		} `xml:"urn:schemas-microsoft-com:asm.v3 application"`
	}
	if e := xml.Unmarshal(raw, &doc); e != nil {
		t.Fatal(e)
	}
	if doc.Application.Settings.Modern != "PerMonitorV2, PerMonitor" || doc.Application.Settings.Legacy != "true/pm" {
		t.Fatal("DPI declaration missing")
	}
}
