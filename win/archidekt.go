package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
)

var deckID = regexp.MustCompile(`^[1-9][0-9]{0,15}$`)
var printID = regexp.MustCompile(`(?i)^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$`)

type archCategory struct {
	Name           string
	IncludedInDeck *bool
}
type archEntry struct {
	ID         int64
	Quantity   int
	Categories []string
	Modifier   string
	DeletedAt  *string
	Card       struct {
		UID        string
		OracleCard struct {
			Name          string
			ColorIdentity []string
		}
	}
}
type archDeck struct {
	Name                         string
	Cards                        []archEntry
	Categories                   []archCategory
	CustomCards                  []json.RawMessage
	IntentionallySkippedCardData bool
}
type printing struct {
	Entry    int64
	ID, Name string
	Quantity int
	Foil     bool
}
type commander struct {
	ID, Name string
	Colors   []string
}
type deckResult struct {
	Sideboard, Maybeboard []printing  `json:",omitempty"`
	Commanders            []commander `json:",omitempty"`
	Title                 string
	Cards                 []printing
	Excluded, Unsupported int
}

func (d archDeck) importable() (deckResult, error) {
	var out deckResult
	out.Title = d.Name
	if d.IntentionallySkippedCardData {
		return out, errors.New("Archidekt did not return all card data. Try a text export instead.")
	}
	excluded := map[string]bool{"maybeboard": true, "sideboard": true, "considering": true}
	for _, c := range d.Categories {
		if c.IncludedInDeck != nil && !*c.IncludedInDeck {
			excluded[strings.ToLower(strings.TrimSpace(c.Name))] = true
		}
	}
	out.Unsupported = len(d.CustomCards)
	total := 0
entries:
	for _, c := range d.Cards {
		if c.DeletedAt != nil || c.Quantity <= 0 {
			continue
		}
		if c.Quantity > 5000 || total > 5000-c.Quantity {
			return out, errors.New("This deck is too large. Import at most 5,000 cards at a time.")
		}
		for _, category := range c.Categories {
			if excluded[strings.ToLower(strings.TrimSpace(category))] {
				out.Excluded += c.Quantity
				if out.Excluded > 5000 {
					return out, errors.New("Too many optional cards")
				}
				if printID.MatchString(c.Card.UID) {
					mode := strings.ToLower(strings.TrimSpace(c.Modifier))
					item := printing{c.ID, strings.ToLower(c.Card.UID), c.Card.OracleCard.Name, c.Quantity, mode != "nonfoil" && mode != "non-foil" && (strings.Contains(mode, "foil") || mode == "etched")}
					switch strings.ToLower(strings.TrimSpace(category)) {
					case "sideboard":
						out.Sideboard = append(out.Sideboard, item)
					case "maybeboard", "considering":
						out.Maybeboard = append(out.Maybeboard, item)
					}
				}
				continue entries
			}
		}
		total += c.Quantity
		foil := false
		switch strings.ToLower(strings.TrimSpace(c.Modifier)) {
		case "normal", "nonfoil", "non-foil", "regular":
		case "foil", "etched", "etched foil", "foil etched", "foil-etched", "foil_etched", "etchedfoil", "foiletched":
			foil = true
		default:
			return out, fmt.Errorf("Unrecognized finish on %s. Check it in Archidekt or use a marked text export.", c.Card.OracleCard.Name)
		}
		if !printID.MatchString(c.Card.UID) {
			out.Unsupported += c.Quantity
			continue
		}
		for _, category := range c.Categories {
			if strings.EqualFold(strings.TrimSpace(category), "commander") {
				out.Commanders = append(out.Commanders, commander{strings.ToLower(c.Card.UID), c.Card.OracleCard.Name, c.Card.OracleCard.ColorIdentity})
				break
			}
		}
		out.Cards = append(out.Cards, printing{c.ID, strings.ToLower(c.Card.UID), c.Card.OracleCard.Name, c.Quantity, foil})
	}
	if len(out.Cards) == 0 {
		return out, errors.New("No printable main-deck cards found. Check deck visibility, categories and printings.")
	}
	return out, nil
}
func archidekt(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	id := strings.TrimPrefix(r.URL.Path, "/native/archidekt/")
	if r.Method != "POST" || r.Header.Get("Origin") != "http://"+addr || r.Header.Get("X-Foil-Action") != "1" || !deckID.MatchString(id) {
		http.Error(w, "Invalid Archidekt deck link.", 400)
		return
	}
	req, _ := http.NewRequestWithContext(r.Context(), "GET", "https://archidekt.com/api/decks/"+id+"/", nil)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "PrintMyProxy-Foil/5.5 (+https://github.com/shane1762/PrintMyProxy-Foil)")
	var s session
	if authorizedApp(r) {
		s = currentSession()
		if s.Token != "" {
			req.Header.Set("Authorization", "JWT "+s.Token)
		}
	}
	res, e := upstream.Do(req)
	if e != nil {
		http.Error(w, "Could not reach Archidekt. Check your connection or paste a text export.", 502)
		return
	}
	if s.Token != "" && res.StatusCode == 401 {
		res.Body.Close()
		expire(s)
		req.Header.Del("Authorization")
		res, e = upstream.Do(req)
		if e != nil {
			http.Error(w, "Cannot reach Archidekt.", 502)
			return
		}
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case 200:
	case 401, 403, 404:
		http.Error(w, "Deck unavailable. Check the URL or sign in through Decks for private access.", 404)
		return
	case 429:
		http.Error(w, "Archidekt is limiting requests. Wait a moment and try again.", 429)
		return
	default:
		http.Error(w, "Archidekt is unavailable. Try again later or paste a text export.", 502)
		return
	}
	var d archDeck
	if json.NewDecoder(http.MaxBytesReader(w, res.Body, 32<<20)).Decode(&d) != nil {
		http.Error(w, "Could not read this Archidekt deck. Try a text export.", 502)
		return
	}
	out, e := d.importable()
	if e != nil {
		http.Error(w, e.Error(), 422)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}
