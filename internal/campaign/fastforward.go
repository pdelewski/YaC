package campaign

import (
	"io"

	"civilization/internal/worldmap"
)

// Starting later than 1921: the game is played from 1921 to the chosen
// month by an autopilot that follows history as far as the game allows —
// the recorded German player for Germany, a historical Poland for Poland,
// and for the other powers a player who keeps the books, builds the army
// and answers events as their governments did. Everything that happened
// on the way is in the log; from the chosen month the game is the player's.

// StartDates are the suggested starting points.
var StartDates = []StartDate{
	{Date{1921, 1}, "January 1921", "The beginning: the map of Versailles and Riga."},
	{Date{1933, 1}, "January 1933", "Hitler comes to power; the Depression at its worst."},
	{Date{1938, 9}, "September 1938", "Munich: Czechoslovakia is carved up."},
	{Date{1939, 9}, "September 1939", "The Second World War begins."},
	{Date{1940, 5}, "May 1940", "The German attack in the West."},
	{Date{1941, 6}, "June 1941", "Barbarossa: Germany attacks the Soviet Union."},
	{Date{1941, 12}, "December 1941", "Pearl Harbor; the Red Army before Moscow."},
	{Date{1944, 6}, "June 1944", "D-Day and Operation Bagration."},
}

// StartDate is a suggested starting point.
type StartDate struct {
	Date  Date   `json:"date"`
	Label string `json:"label"`
	Note  string `json:"note"`
}

// autopilotPlan: the plan that plays a nation up to a later start.
func autopilotPlan(nation string) *walkPlan {
	switch nation {
	case "GER":
		return walkPlanByID("barbarossa")
	case PlayerNation, "":
		return &walkPlan{ID: "history", choices: historyChoices, research: walkResearch, science: 0.05, history: true}
	case "JPN":
		return &walkPlan{ID: "autopilot", choices: map[string]int{}, research: japaneseResearch, science: 0.05, history: true}
	}
	return &walkPlan{ID: "autopilot", choices: map[string]int{}, research: walkResearch, science: 0.05, history: true}
}

// historyChoices: what Poland's governments did.
var historyChoices = map[string]int{
	"riga":           0,
	"gdynia":         0,
	"locarno":        0,
	"crash":          0,
	"hitler":         2, // no preventive war
	"munich":         0, // Zaolzie
	"danzig_demands": 1, // "We know no peace at any price"
}

// NewCampaignAt starts a campaign for nation at the given month, played
// there by the autopilot.
func NewCampaignAt(m *worldmap.Map, seed int64, nation string, free bool, at Date) *Campaign {
	c := NewCampaignAs(seed, nation)
	c.Free = free
	c.initProvinces(m)
	if !c.Date.Before(at.Year, at.Month) {
		return c
	}
	r := &recorder{c: c, s: autopilotPlan(nation), rec: &WalkRecording{}, story: io.Discard, done: map[string]bool{}, quick: true}
	for !c.GameOver && c.Date.Before(at.Year, at.Month) {
		historyDirector(c)
		if err := r.month(); err != nil {
			break
		}
	}
	historyDirector(c)
	c.logf("event", "The game is yours from %s: until now an autopilot played %s as history went, as far as the game allows.", c.Date, c.Player().Name)
	return c
}

// historyDirector keeps the turning points of history that the game would
// not otherwise reach on its own with this nation played: in the Polish
// game a Poland with its alliances deters Germany for longer than the real
// one did, so in September 1939 Germany presents its ultimatum regardless.
func historyDirector(c *Campaign) {
	if c.polish() && !c.Date.Before(1939, 9) && c.Flags[FlagNazi] && c.controller("GER") == "GER" &&
		!c.AtWar("GER") && !c.allied("GER", c.me()) && !c.Flags["history_1939"] {
		c.Flags["history_1939"] = true
		c.Tension["GER"] = 100
		c.checkUltimatums()
	}
}
