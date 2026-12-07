package campaign

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// WalkStep is one step of the recorded walkthrough.
type WalkStep struct {
	N       int    `json:"n"`
	ID      string `json:"id"`
	Title   string `json:"title"`
	Date    string `json:"date"`
	Tab     string `json:"tab"`      // tab to show
	MapMode string `json:"map_mode"` // map mode to show, if any
	Focus   string `json:"focus"`    // CSS selector to highlight
	Region  string `json:"region"`   // province to open on the map
	View    string `json:"view"`     // map view: home or europe
	Text    string `json:"text"`     // commentary (simple HTML)
	File    string `json:"file"`     // snapshot
}

func (h *Handler) walkSteps() ([]WalkStep, error) {
	data, err := os.ReadFile(filepath.Join(h.walkPath, "steps.json"))
	if err != nil {
		return nil, &ActionError{"The walkthrough has not been recorded (go run ./cmd/walkthrough)."}
	}
	var steps []WalkStep
	if err := json.Unmarshal(data, &steps); err != nil {
		return nil, err
	}
	return steps, nil
}

// walkthrough lists the steps.
func (h *Handler) walkthrough(r *http.Request) (interface{}, error) {
	steps, err := h.walkSteps()
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"steps": steps}, nil
}

// walkthroughLoad replaces the game with the snapshot of a step.
func (h *Handler) walkthroughLoad(r *http.Request) (interface{}, error) {
	var req struct {
		Step int `json:"step"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	steps, err := h.walkSteps()
	if err != nil {
		return nil, err
	}
	if req.Step < 1 || req.Step > len(steps) {
		return nil, &ActionError{"No such step."}
	}
	f, err := os.Open(filepath.Join(h.walkPath, filepath.Base(steps[req.Step-1].File)))
	if err != nil {
		return nil, &ActionError{"cannot read step: " + err.Error()}
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, z); err != nil {
		return nil, err
	}
	c := &Campaign{}
	if err := json.Unmarshal(buf.Bytes(), c); err != nil {
		return nil, &ActionError{"corrupt step: " + err.Error()}
	}
	h.c = c
	return h.view(), nil
}
