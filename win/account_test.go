package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAccountIntegration(t *testing.T) {
	orig := upstream.Transport
	defer func() { upstream.Transport = orig; promptLogin = nil; storeSession = nil; expire(currentSession()) }()
	var stored session
	promptLogin = func() (string, string, error) { return "Tester", "example-only", nil }
	storeSession = func(s session) error { stored = s; return nil }
	expired := false
	upstream.Transport = mock(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "archidekt.com" || r.URL.Scheme != "https" {
			t.Fatal(r.URL)
		}
		status := 200
		body := ""
		if r.URL.Path == "/api/rest-auth/login/" {
			b, _ := io.ReadAll(r.Body)
			if r.Method != "POST" || !strings.Contains(string(b), "example-only") || r.Header.Get("Authorization") != "" {
				t.Fatal("bad login")
			}
			body = `{"token":"test-session","user":{"username":"Tester"}}`
		} else {
			if r.Header.Get("Authorization") != "JWT test-session" || r.Method != "GET" {
				t.Fatal("bad auth")
			}
			switch r.URL.Path {
			case "/api/decks/v3/":
				if r.URL.Query().Get("ownerUsername") != "Tester" || r.URL.Query().Get("page") != "2" || r.URL.Query().Get("showAll") != "true" {
					t.Fatal(r.URL)
				}
				body = `{"next":"https://other.invalid","results":[{"id":1,"private":true,"name":"Test deck","owner":{"username":"Tester"}},{"id":2,"name":"Different owner","owner":{"username":"Other"}}]}`
				if expired {
					status = 401
				}
			case "/api/decks/1/":
				body = `{"name":"Test deck","cards":[{"quantity":1,"modifier":"Foil","card":{"uid":"9002443d-a296-4f68-8a94-991165e6ea38"}}]}`
			default:
				t.Fatal(r.URL)
			}
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	call := func(path, key string, want int) string {
		r := httptest.NewRequest("POST", "http://"+addr+"/native/"+path, nil)
		r.Header.Set("Origin", "http://"+addr)
		r.Header.Set("X-Foil-Action", "1")
		r.Header.Set("X-Foil-Session", key)
		w := httptest.NewRecorder()
		handler().ServeHTTP(w, r)
		s := w.Body.String()
		if w.Code != want || strings.Contains(s, "test-session") || strings.Contains(s, "example-only") {
			t.Fatal(path, w.Code)
		}
		return s
	}
	call("account/login", "", 403)
	call("account/decks?page=2", accountKey, 401)
	call("account/login?remember=1", accountKey, 200)
	if stored.Token == "" {
		t.Fatal("missing remembered session")
	}
	s := call("account/decks?page=2", accountKey, 200)
	if !strings.Contains(s, `"private":true`) || strings.Contains(s, "Different owner") || strings.Contains(s, "other.invalid") {
		t.Fatal(s)
	}
	if !strings.Contains(call("archidekt/1", accountKey, 200), `"Foil":true`) {
		t.Fatal("private deck")
	}
	call("account/logout", accountKey, 200)
	if stored.Token != "" || currentSession().Token != "" {
		t.Fatal("session retained")
	}
	call("account/login", accountKey, 200)
	if stored.Token != "" {
		t.Fatal("unexpected persistence")
	}
	expired = true
	call("account/decks?page=2", accountKey, 401)
	if currentSession().Token != "" {
		t.Fatal("expired session retained")
	}
}
