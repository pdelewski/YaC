package campaign

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWalkthroughRecordAndLoad(t *testing.T) {
	dir := t.TempDir()
	if err := RecordWalkthrough(loadWorld(t), dir, io.Discard); err != nil {
		t.Fatal(err)
	}
	h := &Handler{walkPath: dir}
	steps, err := h.walkSteps()
	if err != nil {
		t.Fatal(err)
	}
	if len(steps) < 30 {
		t.Fatalf("only %d steps", len(steps))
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
