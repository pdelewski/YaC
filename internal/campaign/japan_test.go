package campaign

import "testing"

// Japan played as history went: Manchukuo, a war in China that cannot be
// finished, the embargo, Pearl Harbor and the surrender of 1945.
func TestJapanPlayedHistory(t *testing.T) {
	c := autopilotWorld(t, "JPN", 1938, 1, nil)
	if !c.controlsRegion("Manchuria") {
		t.Error("Manchuria should be Japan's after the Mukden incident")
	}
	if !c.AtWar("CHN") {
		t.Error("Japan should be at war with China after the Marco Polo Bridge")
	}
	c = autopilotWorld(t, "JPN", 1942, 3, nil)
	if !c.Flags[FlagEmbargo] || !c.Flags[FlagPearlHarbor] {
		t.Errorf("the embargo and Pearl Harbor should have come: embargo %v, Pearl Harbor %v", c.Flags[FlagEmbargo], c.Flags[FlagPearlHarbor])
	}
	if !c.AtWar("USA") || !c.AtWar("CHN") {
		t.Error("Japan should fight America and China in 1942")
	}
	if !c.controlsRegion("Dutch East Indies") {
		t.Error("the Indies should fall in the first months of the Pacific War")
	}
	if c.embargoed() {
		t.Error("with the Indies held, the embargo should no longer starve Japan of oil")
	}
	c = autopilotWorld(t, "JPN", 1946, 2, nil)
	if !c.Flags[FlagJapanDefeated] || c.GameOver {
		t.Errorf("Japan should have surrendered and gone on: defeated %v, game over %v", c.Flags[FlagJapanDefeated], c.GameOver)
	}
	if len(c.Wars) > 0 || c.controlsRegion("Korea") || c.controlsRegion("Manchuria") {
		t.Error("the surrender should end every war and the empire")
	}
	if p := c.Player(); p.GDP <= 0 || p.GDP != p.GDP {
		t.Errorf("Japan's economy should survive the war, GDP %v", p.GDP)
	}
}

// Accepting the Hull note keeps the peace with America.
func TestJapanAcceptsHullNote(t *testing.T) {
	c := autopilotWorld(t, "JPN", 1942, 6, map[string]int{"jpn_hull_note": 1})
	if c.GameOver || c.Date.Before(1942, 6) {
		t.Fatalf("the game should run to mid-1942, ended %s: %s", c.Date, c.GameOverReason)
	}
	if c.AtWar("USA") || c.AtWar("CHN") || c.Flags[FlagPearlHarbor] {
		t.Errorf("accepting the note should mean peace: USA %v CHN %v", c.AtWar("USA"), c.AtWar("CHN"))
	}
	if c.embargoed() {
		t.Error("the embargo should be lifted")
	}
}

// Without the China war or Indochina there is no embargo.
func TestJapanPeacefulNoEmbargo(t *testing.T) {
	c := autopilotWorld(t, "JPN", 1942, 1, map[string]int{"jpn_mukden": 1, "jpn_marco_polo": 1, "jpn_indochina": 1})
	if c.GameOver || c.Date.Before(1942, 1) {
		t.Fatalf("the game should run to 1942, ended %s: %s", c.Date, c.GameOverReason)
	}
	if c.Flags[FlagEmbargo] || c.AtWar("USA") || c.AtWar("CHN") {
		t.Errorf("a peaceful Japan should face no embargo and no war: embargo %v", c.Flags[FlagEmbargo])
	}
}
