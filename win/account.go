package main

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
)

type session struct{ Username, Token string }

var account struct {
	sync.Mutex
	session
	remembered bool
}
var accountKey = rand.Text()
var promptLogin func() (string, string, error)
var storeSession func(session) error
var loginLock sync.Mutex

func currentSession() session {
	account.Lock()
	defer account.Unlock()
	return account.session
}
func authorizedApp(r *http.Request) bool { return r.Header.Get("X-Foil-Session") == accountKey }
func expire(s session) {
	account.Lock()
	defer account.Unlock()
	if s.Token != "" && account.session == s {
		account.session = session{}
		if account.remembered && storeSession != nil {
			storeSession(session{})
		}
		account.remembered = false
	}
}
func accountRoute(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != "POST" || r.Header.Get("Origin") != "http://"+addr || !authorizedApp(r) || r.Header.Get("X-Foil-Action") != "1" {
		http.Error(w, "Open Foil Edition to sign in.", 403)
		return
	}
	switch strings.TrimPrefix(r.URL.Path, "/native/account/") {
	case "login", "logout":
		if !loginLock.TryLock() {
			http.Error(w, "Sign-in already in progress.", 409)
			return
		}
		defer loginLock.Unlock()
		if r.URL.Path == "/native/account/logout" {
			account.Lock()
			account.session = session{}
			account.remembered = false
			account.Unlock()
			if storeSession != nil && storeSession(session{}) != nil {
				http.Error(w, "Session closed, but Windows could not remove the saved session. Retry signing out.", 500)
				return
			}
		} else {
			if promptLogin == nil {
				http.Error(w, "Sign-in requires the Windows desktop app.", 501)
				return
			}
			username, password, err := promptLogin()
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			username = strings.TrimSpace(username)
			if username == "" || password == "" {
				http.Error(w, "Enter your Archidekt username and password.", 400)
				return
			}
			payload, _ := json.Marshal(map[string]string{"username": username, "password": password})
			defer clear(payload)
			req, _ := http.NewRequestWithContext(r.Context(), "POST", "https://archidekt.com/api/rest-auth/login/", bytes.NewReader(payload))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Accept", "application/json")
			res, err := upstream.Do(req)
			if err != nil {
				http.Error(w, "Cannot reach Archidekt.", 502)
				return
			}
			defer res.Body.Close()
			if res.StatusCode == 429 {
				http.Error(w, "Archidekt rate limit. Try later.", 429)
				return
			}
			var data struct {
				Token string
				User  struct{ Username string }
			}
			if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&data) != nil || data.Token == "" {
				http.Error(w, "Archidekt sign-in failed. Use your Archidekt username and password. Social sign-in is not supported.", 400)
				return
			}
			if data.User.Username != "" {
				username = data.User.Username
			}
			s := session{username, data.Token}
			remember := r.URL.Query().Get("remember") == "1"
			saved := session{}
			if remember {
				saved = s
			}
			if storeSession != nil && storeSession(saved) != nil {
				http.Error(w, "Could not update the Windows session. Check local storage or retry without remembering.", 500)
				return
			}
			account.Lock()
			account.session = s
			account.remembered = remember
			account.Unlock()
		}
	case "status":
	case "decks":
		listDecks(w, r)
		return
	default:
		http.NotFound(w, r)
		return
	}
	account.Lock()
	defer account.Unlock()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"username": account.Username, "remembered": account.remembered})
}

type deckSummary struct {
	UpdatedAt string `json:"updatedAt"`
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Private   bool   `json:"private"`
	Unlisted  bool   `json:"unlisted"`
	Size      int    `json:"size"`
	Folder    string `json:"parentFolderName"`
	Owner     struct {
		Username string `json:"username"`
	} `json:"owner"`
}

func listDecks(w http.ResponseWriter, r *http.Request) {
	s := currentSession()
	if s.Token == "" {
		http.Error(w, "Sign in to browse your decks.", 401)
		return
	}
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 1 || page > 10000 {
		http.Error(w, "Invalid page.", 400)
		return
	}
	params := url.Values{"ownerUsername": {s.Username}, "page": {strconv.Itoa(page)}, "pageSize": {"50"}, "showAll": {"true"}}
	req, _ := http.NewRequestWithContext(r.Context(), "GET", "https://archidekt.com/api/decks/v3/?"+params.Encode(), nil)
	req.Header.Set("Authorization", "JWT "+s.Token)
	req.Header.Set("Accept", "application/json")
	res, err := upstream.Do(req)
	if err != nil {
		http.Error(w, "Cannot reach Archidekt.", 502)
		return
	}
	defer res.Body.Close()
	if res.StatusCode == 401 || res.StatusCode == 403 {
		expire(s)
		http.Error(w, "Session expired. Sign in again.", 401)
		return
	}
	if res.StatusCode == 429 {
		http.Error(w, "Archidekt rate limit. Try later.", 429)
		return
	}
	var data struct {
		Next    string
		Results []deckSummary
	}
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 16<<20)).Decode(&data) != nil || data.Results == nil {
		http.Error(w, "Could not read the deck list. Try again later.", 502)
		return
	}
	if currentSession() != s {
		http.Error(w, "Session changed. Reload decks.", 409)
		return
	}
	out := []deckSummary{}
	for _, d := range data.Results {
		if d.ID > 0 && (d.Owner.Username == "" || strings.EqualFold(d.Owner.Username, s.Username)) {
			out = append(out, d)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"decks": out, "more": data.Next != ""})
}
