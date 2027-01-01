package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDeckEntries(t *testing.T) {
	const uid = "9002443d-a296-4f68-8a94-991165e6ea38"
	var d archDeck
	if err := json.Unmarshal([]byte(`{"categories":[{"name":"Extra","includedInDeck":false}],"cards":[
 {"quantity":2,"categories":["Commander","Draw"],"modifier":"Foil","card":{"uid":"`+uid+`"}},
 {"quantity":1,"modifier":"Normal","card":{"uid":"`+uid+`"}},
 {"quantity":2,"modifier":"Etched","card":{"uid":"`+uid+`"}},
 {"quantity":3,"categories":["Draw","Extra"]},
 {"quantity":1,"categories":["Sideboard"]},
 {"quantity":1,"categories":["Maybeboard","Draw"]}]}`), &d); err != nil {
		t.Fatal(err)
	}
	out, e := d.importable()
	if e != nil || len(out.Commanders) != 1 || out.Commanders[0].ID != uid || len(out.Cards) != 3 || out.Excluded != 5 || !out.Cards[0].Foil || out.Cards[1].Foil || !out.Cards[2].Foil || out.Cards[0].Quantity != 2 {
		t.Fatal(out, e)
	}
	d.Cards[0].Modifier = "Other"
	if _, e = d.importable(); e == nil {
		t.Fatal("unknown finish must not default")
	}
}
func TestDeckRoute(t *testing.T) {
	originalTransport := upstream.Transport
	defer func() { upstream.Transport = originalTransport }()
	upstream.Transport = mock(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != "https://archidekt.com/api/decks/123/" {
			t.Fatal(r.URL)
		}
		return &http.Response{StatusCode: 403, Body: io.NopCloser(strings.NewReader(""))}, nil
	})
	for _, id := range []string{"123", "abc", "0", "https://example.org", "12/34"} {
		r := httptest.NewRequest("POST", "http://"+addr+"/native/archidekt/"+id, nil)
		r.Header.Set("Origin", "http://"+addr)
		r.Header.Set("X-Foil-Action", "1")
		w := httptest.NewRecorder()
		handler().ServeHTTP(w, r)
		if (id == "123" && w.Code != 404) || (id != "123" && w.Code != 400) {
			t.Fatal(id, w.Code)
		}
	}
}
func TestOptionalBoards52(t *testing.T) {
	var d archDeck
	for i, board := range []string{"Commander", "Sideboard", "Maybeboard", "Draw"} {
		item := archEntry{Categories: []string{board}, Quantity: i + 1, Modifier: "Normal"}
		item.Card.UID = "9002443d-a296-4f68-8a94-991165e6ea38"
		d.Cards = append(d.Cards, item)
	}
	out, e := d.importable()
	if e != nil || len(out.Cards) != 2 || len(out.Commanders) != 1 || len(out.Sideboard) != 1 || len(out.Maybeboard) != 1 || out.Excluded != 5 || out.Sideboard[0].Quantity != 2 {
		t.Fatal(out, e)
	}
}
