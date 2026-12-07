package campaign

import (
	"math"
	"os"
	"strings"
	"testing"
)

func nationCampaign(t *testing.T, id string) *Campaign {
	t.Helper()
	c := NewCampaignAs(1, id)
	c.initProvinces(loadWorld(t))
	return c
}

func TestPlayAsSovietSketch(t *testing.T) {
	if os.Getenv("SKETCH") == "" {
		t.Skip()
	}
	c := nationCampaign(t, os.Getenv("SKETCH"))
	p := c.Player()
	t.Logf("start: %s gdp %.0f pop %.1f mil %.0f provinces %d armies %d plants %v", p.Name, p.GDP, p.Population, p.MilitaryStock, len(c.Provinces), len(c.Armies), c.activePlants())
	for _, a := range c.Armies {
		t.Logf("  %s at %s: %v", a.Name, c.Regions[a.Location].Name, a.Units)
	}
	playUntil(t, c, 1946, 1, map[string]int{})
	for _, l := range c.Log {
		if l.Category == "world" || l.Category == "war" || l.Category == "event" || l.Category == "diplomacy" || l.Category == "warning" {
			if strings.Contains(l.Text, "week") {
				continue
			}
			t.Logf("%s %s: %s", l.Date, l.Category, l.Text)
		}
	}
	p = c.Player()
	t.Logf("end %s: gdp %.0f mil %.0f over=%v %s", c.Date, p.GDP, p.MilitaryStock, c.GameOver, c.GameOverReason)
}

// Every playable nation starts with provinces, armies on its own land,
// industry, its government and a world that runs for years without errors.
func TestEveryNationStarts(t *testing.T) {
	for _, id := range PlayableNations {
		c := nationCampaign(t, id)
		p := c.Player()
		if p == nil || p.ID != id || !p.IsPlayer {
			t.Fatalf("%s: player nation not set up", id)
		}
		if len(c.Provinces) == 0 || len(c.Armies) == 0 {
			t.Fatalf("%s: %d provinces, %d armies", id, len(c.Provinces), len(c.Armies))
		}
		for _, a := range c.Armies {
			if c.regionController(a.Location) != id {
				t.Errorf("%s: %s starts outside the country (%s)", id, a.Name, c.Regions[a.Location].Name)
			}
		}
		if len(c.activePlants()) == 0 {
			t.Errorf("%s: no industry", id)
		}
		if mil := rowFor(id).mil; id != PlayerNation && math.Abs(p.MilitaryStock-mil)/mil > 0.25 {
			t.Errorf("%s: military %.0f, expected about %.0f", id, p.MilitaryStock, mil)
		}
		if id != PlayerNation && c.Nations[PlayerNation].IsPlayer {
			t.Errorf("%s: Poland should be an AI power", id)
		}
		playUntil(t, c, 1925, 1, map[string]int{})
		if c.Player().GDP <= 0 {
			t.Errorf("%s: economy broke down", id)
		}
	}
}

// Played as the USSR: the pact with Hitler, the invasion of Poland, and
// Barbarossa as the player's own war.
func TestSovietPathToBarbarossa(t *testing.T) {
	c := nationCampaign(t, "SOV")
	playUntil(t, c, 1941, 8, map[string]int{})
	if !c.Flags[FlagPartitionPact] || !c.Flags[FlagPolandInvaded] {
		t.Fatalf("pact %v, Poland invaded %v", c.Flags[FlagPartitionPact], c.Flags[FlagPolandInvaded])
	}
	if !c.Flags["barbarossa"] || c.WarHistory["GER"] == 0 {
		t.Fatalf("Germany should have attacked the Soviet player by August 1941")
	}
	for _, l := range c.Log {
		if strings.Contains(l.Text, "Poland gains") || strings.Contains(l.Text, "invades Soviet Russia. The Second") {
			t.Errorf("log written for Poland: %q", l.Text)
		}
	}
}

// Played as the United States: Pearl Harbor asks whether to enter the war.
func TestAmericanEntryIsOffered(t *testing.T) {
	c := nationCampaign(t, "USA")
	for c.Date.Before(1942, 3) && !c.GameOver {
		for _, pe := range c.PendingEvents {
			if strings.HasPrefix(pe.ID, "join:") {
				if err := c.ResolveEvent(pe.ID, 0); err != nil {
					t.Fatal(err)
				}
				if !c.AtWar("GER") {
					t.Fatal("entering the war should mean war with Germany")
				}
				return
			}
		}
		for len(c.PendingEvents) > 0 {
			if err := c.ResolveEvent(c.PendingEvents[0].ID, 0); err != nil {
				t.Fatal(err)
			}
		}
		if err := c.EndTurn(); err != nil {
			t.Fatal(err)
		}
	}
	t.Fatal("no offer to join the war by 1942")
}

func TestLocalise(t *testing.T) {
	c := NewCampaignAs(1, "GER")
	if got := c.localise("Poland declares war; Polish troops march from Warsaw."); got != "Germany declares war; German troops march from Berlin." {
		t.Errorf("localise: %q", got)
	}
	if got := NewCampaign(1).localise("Poland"); got != "Poland" {
		t.Errorf("Poland's own text changed: %q", got)
	}
}
