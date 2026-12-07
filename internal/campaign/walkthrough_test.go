package campaign

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWalkthroughRecordAndLoad(t *testing.T) {
	h := &Handler{world: loadWorld(t)}
	w, err := h.walkRecording("careful")
	if err != nil {
		t.Fatal(err)
	}
	steps := w.Steps
	turns, clicks := 0, 0
	for _, s := range steps {
		switch s.Kind {
		case "turn":
			turns++
		case "click":
			clicks++
		}
	}
	highlights := len(steps) - turns - clicks
	if turns != w.Turns || turns < 200 || clicks < turns || highlights < 30 {
		t.Fatalf("%d steps: %d turns (%d recorded), %d clicks, %d highlights", len(steps), turns, w.Turns, clicks, highlights)
	}
	seen := map[string]bool{}
	for _, s := range steps {
		empty := s.Text == ""
		if s.Kind == "click" {
			empty = s.Click == nil || s.Click.Target == "" || s.Click.Action == "" || s.Click.Why == "" || s.Click.Index < 1
		}
		if empty || s.Title == "" || seen[s.ID] {
			t.Errorf("step %d %q: empty or duplicate", s.N, s.ID)
		}
		seen[s.ID] = true
	}
	for _, id := range []string{"start", "reform", "danzig_demands", "war", "end"} {
		if !seen[id] {
			t.Errorf("missing step %s", id)
		}
	}
	// Loading a step through the API replaces the game.
	mux := http.NewServeMux()
	h.Register(mux)
	body, _ := json.Marshal(map[string]interface{}{"plan": "careful", "step": 5})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/campaign/walkthrough/load", bytes.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("load: %d %s", rec.Code, rec.Body.String())
	}
	if h.c == nil || h.c.Date.String() != steps[4].Date {
		t.Errorf("loaded %v, want %s", h.c.Date, steps[4].Date)
	}
	if !strings.Contains(rec.Body.String(), `"nations"`) {
		t.Error("the answer should be the game view")
	}
}

func TestNuclearWalkthrough(t *testing.T) {
	h := &Handler{world: loadWorld(t)}
	w, err := h.walkRecording("nuclear")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, s := range w.Steps {
		seen[s.ID] = true
	}
	for _, id := range []string{"start", "bank", "uranium", "fission-done", "bomb", "strike-GER", "surrender-GER", "aftermath", "end"} {
		if !seen[id] {
			t.Errorf("missing step %s", id)
		}
	}
}
