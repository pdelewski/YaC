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
	Tab     string `json:"tab"`             // tab to show
	MapMode string `json:"map_mode"`        // map mode to show, if any
	Focus   string `json:"focus"`           // CSS selector to highlight
	Region  string `json:"region"`          // province to open on the map
	View    string `json:"view"`            // map view: home or europe
	Sea     string `json:"sea,omitempty"`   // sea zone to fly the map to
	Fleet   string `json:"fleet,omitempty"` // fleet to select on the map
	Text    string `json:"text"`            // commentary (simple HTML)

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

// walkRecording plays a walkthrough the first time it is asked for.
func (h *Handler) walkRecording(plan string) (*WalkRecording, error) {
	if plan == "" {
		plan = walkPlans[0].ID
	}
	if w := h.walks[plan]; w != nil {
		return w, nil
	}
	if h.world == nil {
		return nil, &ActionError{"The walkthrough needs the world map."}
	}
	w, err := RecordWalkthrough(h.world, plan, io.Discard)
	if err != nil {
		return nil, err
	}
	if h.walks == nil {
		h.walks = map[string]*WalkRecording{}
	}
	h.walks[plan] = w
	return w, nil
}

// walkthrough lists the walkthroughs, and the steps of the one asked for
// (?plan=id).
func (h *Handler) walkthrough(r *http.Request) (interface{}, error) {
	out := map[string]interface{}{"plans": walkPlans, "starts": walkStarts, "dates": StartDates}
	plan := r.URL.Query().Get("plan")
	if plan == "" {
		return out, nil
	}
	w, err := h.walkRecording(plan)
	if err != nil {
		return nil, err
	}
	out["plan"], out["steps"], out["turns"] = plan, w.Steps, w.Turns
	return out, nil
}

// WalkStart is a turning point of a recorded campaign to play on from:
// the game as the recorded player left it at the step with this title.
type WalkStart struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Nation  string `json:"nation"`
	Summary string `json:"summary"`
	plan    string
	date    string
	step    string // the title of the step
}

var walkStarts = []WalkStart{
	{ID: "barbarossa", Title: "Germany, June 1941: Barbarossa", Nation: "GER",
		Summary: "Poland partitioned, France beaten, Britain at peace. The decision to attack the Soviet Union is yours — and then the army groups, the weeks and the battles.",
		plan:    "barbarossa", date: "Jun 1941", step: "Operation Barbarossa"},
}

// startStep: the step of a turning point.
func (w *WalkRecording) startStep(s WalkStart) int {
	for _, st := range w.Steps {
		if st.Date == s.date && st.Title == s.step {
			return st.N
		}
	}
	return 0
}

// walkthroughLoad replaces the game with the snapshot of a step, or of a
// turning point (start).
func (h *Handler) walkthroughLoad(r *http.Request) (interface{}, error) {
	var req struct {
		Plan  string `json:"plan"`
		Step  int    `json:"step"`
		Start string `json:"start"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if req.Start != "" {
		found := false
		for _, s := range walkStarts {
			if s.ID == req.Start {
				req.Plan, found = s.plan, true
				w, err := h.walkRecording(s.plan)
				if err != nil {
					return nil, err
				}
				if req.Step = w.startStep(s); req.Step == 0 {
					return nil, &ActionError{"The turning point was not reached in the recording."}
				}
			}
		}
		if !found {
			return nil, &ActionError{"No such starting point: " + req.Start}
		}
	}
	w, err := h.walkRecording(req.Plan)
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
