package campaign

import (
	"io"
	"net/http"
)

// WalkStep is one step of the recorded walkthrough: a turn (every month,
// with the player's decisions) or a highlight with a commentary.
type WalkStep struct {
	N       int    `json:"n"`
	Kind    string `json:"kind"` // turn (the month's overview), click or highlight
	Turn    int    `json:"turn"`
	ID      string `json:"id"`
	Title   string `json:"title"`
	Date    string `json:"date"`
	Tab     string `json:"tab"`      // tab to show
	MapMode string `json:"map_mode"` // map mode to show, if any
	Focus   string `json:"focus"`    // CSS selector to highlight
	Region  string `json:"region"`   // province to open on the map
	View    string `json:"view"`     // map view: home or europe
	Text    string `json:"text"`     // commentary (simple HTML)

	Click *WalkClick `json:"click,omitempty"` // a click step: what to click and why
}

// WalkClick is one click of the recorded player.
type WalkClick struct {
	Target string            `json:"target"`           // CSS selector of the element to click
	Action string            `json:"action"`           // what to do (simple HTML)
	Why    string            `json:"why"`              // the reason (simple HTML)
	Fill   map[string]string `json:"fill,omitempty"`   // form fields to show filled in: selector → value
	Budget *Budget           `json:"budget,omitempty"` // the budget draft with the sliders moved so far
	Index  int               `json:"index"`            // click k of n this month
	Count  int               `json:"count"`
}

// walkRecording plays the walkthrough the first time it is asked for.
func (h *Handler) walkRecording() (*WalkRecording, error) {
	if h.walk != nil {
		return h.walk, nil
	}
	if h.world == nil {
		return nil, &ActionError{"The walkthrough needs the world map."}
	}
	w, err := RecordWalkthrough(h.world, io.Discard)
	if err != nil {
		return nil, err
	}
	h.walk = w
	return w, nil
}

// walkthrough lists the steps.
func (h *Handler) walkthrough(r *http.Request) (interface{}, error) {
	w, err := h.walkRecording()
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"steps": w.Steps, "turns": w.Turns}, nil
}

// walkthroughLoad replaces the game with the snapshot of a step.
func (h *Handler) walkthroughLoad(r *http.Request) (interface{}, error) {
	var req struct {
		Step int `json:"step"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	w, err := h.walkRecording()
	if err != nil {
		return nil, err
	}
	c, err := w.load(req.Step)
	if err != nil {
		return nil, err
	}
	h.c = c
	return h.view(), nil
}
