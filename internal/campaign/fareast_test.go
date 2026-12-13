package campaign

import (
	"io"
	"testing"
)

// autopilotWorld plays nation as history went until the date.
func autopilotWorld(t *testing.T, nation string, year, month int, choices map[string]int) *Campaign {
	t.Helper()
	c := NewCampaignAs(1, nation)
	c.initProvinces(loadWorld(t))
	plan := autopilotPlan(nation)
	for k, v := range choices {
		plan.choices[k] = v
	}
	r := &recorder{c: c, s: plan, rec: &WalkRecording{}, story: io.Discard, done: map[string]bool{}, quick: true}
	for !c.GameOver && c.Date.Before(year, month) {
		historyDirector(c)
		if err := r.month(); err != nil {
			t.Fatal(err)
		}
	}
	return c
}

// The Far East as history went, seen from Rome: Manchuria, the war with
// China that Japan cannot finish, Pearl Harbor, the perimeter of 1942 and
// the surrender of 1945.
func TestFarEastHistory(t *testing.T) {
	c := autopilotWorld(t, "ITA", 1932, 1, nil)
	if r := c.regionByName("Manchuria"); c.regionController(r) != "JPN" {
		t.Errorf("Manchuria should be Japanese after 1931, held by %q", c.regionController(r))
	}
	if s := c.farEastShare("SOV"); s < 0.1 {
		t.Errorf("the Soviet Far Eastern army should tie down a tenth of the Red Army, got %.2f", s)
	}
	c = autopilotWorld(t, "ITA", 1941, 11, nil)
	if c.aiWarBetween("JPN", "CHN") == nil || c.controller("CHN") != "CHN" {
		t.Fatal("in 1941 Japan should be fighting a China it cannot finish")
	}
	if !c.allied("GER", "JPN") {
		t.Error("Japan should have joined the Axis")
	}
	c2 := autopilotWorld(t, "ITA", 1942, 8, nil)
	pw := c2.pacificWar()
	if pw == nil {
		t.Fatal("no Pacific war in 1942")
	}
	if pw.Progress < 20 {
		t.Errorf("Japan should be winning in mid-1942, progress %.0f", pw.Progress)
	}
	if c2.farEastShare("USA") == 0 {
		t.Error("America should be fighting in two oceans")
	}
	c3 := autopilotWorld(t, "ITA", 1946, 1, nil)
	if !c3.Flags[FlagJapanDefeated] || c3.controller("JPN") != "USA" {
		t.Errorf("Japan should be defeated and occupied by America in 1945 (control %q)", c3.controller("JPN"))
	}
	if r := c3.regionByName("Manchuria"); c3.regionController(r) != "CHN" {
		t.Errorf("Manchuria should be Chinese again, held by %q", c3.regionController(r))
	}
}

// The American player decides about the oil; without the embargo there is
// no Pearl Harbor.
func TestNoEmbargoNoPearlHarbor(t *testing.T) {
	c := autopilotWorld(t, "USA", 1942, 6, map[string]int{"fareast:embargo": 1})
	if !c.Flags["fe_embargo_asked"] {
		t.Fatal("the embargo question should come in 1941")
	}
	if c.Flags[FlagPearlHarbor] || c.AtWar("JPN") {
		t.Error("no embargo, yet Japan attacked")
	}
	c2 := autopilotWorld(t, "USA", 1942, 1, nil)
	if !c2.AtWar("JPN") {
		t.Error("with the embargo Japan should attack in December 1941")
	}
}

// A Japan that threatens Siberia weakens the Red Army facing Poland.
func TestFarEastWeakensSovietThreat(t *testing.T) {
	c := mapCampaign(t)
	playUntil(t, c, 1933, 1, nil)
	full := c.Nations["SOV"].MilitaryStock
	if f := c.attackForce("SOV"); f >= full {
		t.Errorf("Soviet attack force %.0f should be less than its whole army %.0f", f, full)
	}
}

// Saves from before the Far East have no Japan or China: the world goes on.
func TestFarEastOldSave(t *testing.T) {
	c := mapCampaign(t)
	delete(c.Nations, "JPN")
	delete(c.Nations, "CHN")
	c.NationOrder = without(without(c.NationOrder, "JPN"), "CHN")
	playUntil(t, c, 1938, 1, nil)
	if c.farEastShare("SOV") != 0 || c.Flags[FlagJapanMilitarist] {
		t.Error("no Far East without Japan")
	}
}
