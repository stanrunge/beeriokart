package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"
)

//go:embed templates/index.html
var indexHTML string

//go:embed static/*
var staticFiles embed.FS

var tmpl = template.Must(template.New("index").Funcs(template.FuncMap{
	"inc": func(i int) int { return i + 1 },
}).Parse(indexHTML))

// --- view model (mirrors layout.go, filled with live state) ---

type slotView struct {
	Name     string
	Place    int    // 1-based finishing place if the heat is played, else 0
	TBD      bool   // true if the feeding heat hasn't resolved this slot yet
	FromHeat string // ID of the same-bracket heat feeding this slot (connector line)
}

type heatView struct {
	ID        string
	Title     string
	State     string // "played" | "ready" | "pending"
	Slots     []slotView
	NamesJSON string // JSON array of current names, for the report modal
}

type columnView struct {
	Label string
	Heats []heatView
}

type sectionView struct {
	Label   string
	Columns []columnView
}

type pageData struct {
	Sections    []sectionView
	Players     []string // current 16-player roster, in seed order
	Started     bool     // true once any heat is played; roster is then locked
	Leaderboard []leaderRow
}

// buildHeatView resolves a single heat into its display form.
func buildHeatView(t *Tournament, ref heatRef) heatView {
	heat := t.Heats[ref.ID]
	feeders := heatFeeders[ref.ID]
	names := make([]string, len(heat.Slots))
	slots := make([]slotView, len(heat.Slots))
	ready := true

	for i, slot := range heat.Slots {
		name := slotName(t, slot)
		names[i] = name
		tbd := name == "(TBD)"
		if tbd {
			ready = false
		}
		place := 0
		if heat.Played {
			place = i + 1 // slots are stored in finishing order once played
		}
		sv := slotView{Name: name, Place: place, TBD: tbd}
		if i < len(feeders) {
			sv.FromHeat = feeders[i].FromHeat
		}
		slots[i] = sv
	}

	state := "pending"
	if heat.Played {
		state = "played"
	} else if ready {
		state = "ready"
	}

	namesJSON, _ := json.Marshal(names)
	return heatView{
		ID:        ref.ID,
		Title:     ref.Title,
		State:     state,
		Slots:     slots,
		NamesJSON: string(namesJSON),
	}
}

// buildPage walks the layout and produces the full render model.
func buildPage(t *Tournament) pageData {
	var page pageData
	for _, sec := range bracketLayout {
		sv := sectionView{Label: sec.Label}
		for _, col := range sec.Columns {
			cv := columnView{Label: col.Label}
			for _, ref := range col.Heats {
				cv.Heats = append(cv.Heats, buildHeatView(t, ref))
			}
			sv.Columns = append(sv.Columns, cv)
		}
		page.Sections = append(page.Sections, sv)
	}
	page.Players = loadPlayerNames()
	page.Started = t.started()
	page.Leaderboard = computeLeaderboard(t)
	return page
}

func runServer(t *Tournament, addr string) error {
	http.Handle("/static/", http.FileServer(http.FS(staticFiles)))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		if err := tmpl.Execute(w, buildPage(t)); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	http.HandleFunc("/record", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		r.ParseForm()
		heatName := r.FormValue("heat")
		heat, ok := t.Heats[heatName]
		if !ok {
			http.Error(w, "unknown heat", http.StatusBadRequest)
			return
		}

		// `order` carries original slot indices in finishing order. Convert to
		// the positions contract recordResults expects: positions[slot] = place.
		order := r.Form["order"]
		if len(order) != len(heat.Slots) {
			http.Error(w, "incomplete results", http.StatusBadRequest)
			return
		}
		positions := make([]int, len(order))
		for rank, idxStr := range order {
			idx, err := strconv.Atoi(idxStr)
			if err != nil || idx < 0 || idx >= len(positions) {
				http.Error(w, "bad slot index", http.StatusBadRequest)
				return
			}
			positions[idx] = rank + 1
		}

		if err := t.recordResults(heatName, positions); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := t.save(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	http.HandleFunc("/reset", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		resetState()
		// Reset clears results but keeps the configured roster.
		fresh := NewTournament(loadPlayerNames())
		t.Heats = fresh.Heats
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	http.HandleFunc("/players", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		// Names feed the recorded heats, so they can only change before play.
		if t.started() {
			http.Error(w, "can't rename players after the tournament has started", http.StatusBadRequest)
			return
		}
		r.ParseForm()
		names := r.Form["name"]
		if len(names) != numPlayers {
			http.Error(w, fmt.Sprintf("expected %d names, got %d", numPlayers, len(names)), http.StatusBadRequest)
			return
		}
		seen := make(map[string]bool, numPlayers)
		for i := range names {
			names[i] = strings.TrimSpace(names[i])
			if names[i] == "" {
				http.Error(w, "player names can't be empty", http.StatusBadRequest)
				return
			}
			if seen[names[i]] {
				http.Error(w, "player names must be unique: "+names[i], http.StatusBadRequest)
				return
			}
			seen[names[i]] = true
		}

		if err := savePlayerNames(names); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		// Rebuild the (un-played) bracket so the new seeds take effect.
		t.Heats = NewTournament(names).Heats
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	fmt.Println("listening on", addr)
	return http.ListenAndServe(addr, nil)
}
