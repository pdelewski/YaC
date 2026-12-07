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
	w, err := h.walkRecording()
	if err != nil {
		t.Fatal(err)
	}
	steps := w.Steps
	turns := 0
	for _, s := range steps {
		if s.Kind == "turn" {
			turns++
		}
	}
	if turns != w.Turns || turns < 200 || len(steps)-turns < 30 {
		t.Fatalf("%d steps, %d turns (%d recorded), %d highlights", len(steps), turns, w.Turns, len(steps)-turns)
	}
	seen := map[string]bool{}
	for _, s := range steps {
		if s.Text == "" || s.Title == "" || seen[s.ID] {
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
	body, _ := json.Marshal(map[string]int{"step": 5})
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
