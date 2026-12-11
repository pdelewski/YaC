package campaign

import (
	"encoding/json"
	"testing"
)

func mapCampaign(t *testing.T) *Campaign {
	t.Helper()
	c := NewCampaign(1)
	c.initProvinces(loadWorld(t))
	return c
}

// playUntil plays until the date or the end of the game.
func playUntil(t *testing.T, c *Campaign, year, month int, choices map[string]int) {
	t.Helper()
	for c.Date.Before(year, month) && !c.GameOver {
		for len(c.PendingEvents) > 0 {
			pe := c.PendingEvents[0]
			if err := c.ResolveEvent(pe.ID, choices[pe.ID]); err != nil {
				t.Fatal(err)
			}
		}
		if err := c.EndTurn(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestRegionsAndFronts(t *testing.T) {
	c := mapCampaign(t)
	if len(c.polishRegions()) != 16 {
		t.Fatalf("%d Polish regions", len(c.polishRegions()))
	}
	ours, theirs := c.frontRegions("GER")
	if len(ours) < 4 || len(theirs) < 3 {
		t.Fatalf("German front: %d ours, %d theirs", len(ours), len(theirs))
	}
	for _, r := range c.Regions {
		if r.Name == "Polesie Voivodeship" && r.Defence < 1.2 {
			t.Errorf("Polesie marshes should help the defender: %.2f", r.Defence)
		}
	}
}

func TestHistorical1939(t *testing.T) {
	c := mapCampaign(t)
	playUntil(t, c, 1940, 1, map[string]int{"danzig_demands": 1, "hitler": 2})
	if !c.GameOver {
		t.Fatalf("a passive Poland should fall in 1939; wars %d, occupied %.2f", len(c.Wars), c.occupiedShare())
	}
	if c.Date.Before(1939, 9) {
		t.Errorf("fell too early: %s", c.Date)
	}
	if err := c.EndTurn(); err != ErrGameOver {
		t.Errorf("EndTurn after defeat: %v", err)
	}
}

func TestGivingInCedesPomerania(t *testing.T) {
	c := mapCampaign(t)
	pop := c.Player().Population
	c.Tension["GER"] = 100
	c.checkUltimatums()
	if len(c.PendingEvents) != 1 {
		t.Fatalf("pending %+v", c.PendingEvents)
	}
	if err := c.ResolveEvent("ultimatum:GER", 1); err != nil {
		t.Fatal(err)
	}
	for _, p := range c.Provinces {
		if p.Name == "Pomeranian Voivodeship" && (!p.Ceded || c.regionController(p.Region) != "GER") {
			t.Fatal("Pomerania should be German")
		}
	}
	if c.Player().Population >= pop || c.AtWar("GER") {
		t.Error("expected a smaller Poland at peace")
	}
}

func TestOperationEast(t *testing.T) {
	c := mapCampaign(t)
	choices := map[string]int{"danzig_demands": 0, "hitler": 1, "peace:SOV": 1} // fight on
	for c.Date.Before(1942, 1) && !c.GameOver {
		if c.AtWar("SOV") {
			c.SetFront("SOV", "attack", 1)
		}
		playUntil(t, c, c.Date.Next().Year, c.Date.Next().Month, choices)
	}
	if c.GameOver {
		t.Fatal(c.GameOverReason)
	}
	gained := 0
	for r, o := range c.RegionControl {
		if o == PlayerNation && c.Regions[r].Owner == "SOV" {
			gained++
		}
	}
	if gained == 0 {
		t.Error("Poland and Germany together should take Soviet land")
	}
}

func TestPeaceNeedsWarScore(t *testing.T) {
	c := mapCampaign(t)
	if err := c.DeclareWar("LTU"); err != nil {
		t.Fatal(err)
	}
	res, err := c.ProposePeace("LTU", "annex")
	if err != nil || res.Accepted {
		t.Fatalf("too early for peace: %+v %v", res, err)
	}
	c.SetFront("LTU", "attack", 1)
	playUntil(t, c, 1921, 4, nil)
	if c.AtWar("LTU") {
		res, _ = c.ProposePeace("LTU", "annex")
		if !res.Accepted {
			t.Fatalf("Poland should beat Lithuania: %s (front %+v)", res.Message, c.Fronts()[0])
		}
	}
	taken := false
	for r, o := range c.RegionControl {
		if o == PlayerNation && c.Regions[r].Owner == "LTU" {
			taken = true
		}
	}
	if !taken {
		t.Error("Lithuania should be annexed")
	}
}

func TestWarSaveLoad(t *testing.T) {
	c := mapCampaign(t)
	playUntil(t, c, 1939, 9, map[string]int{"danzig_demands": 1, "hitler": 2})
	data, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var d Campaign
	if err := json.Unmarshal(data, &d); err != nil {
		t.Fatal(err)
	}
	for _, x := range []*Campaign{c, &d} {
		for len(x.PendingEvents) > 0 {
			x.ResolveEvent(x.PendingEvents[0].ID, 0)
		}
		x.EndTurn()
	}
	if len(c.RegionControl) != len(d.RegionControl) || c.Player().GDP != d.Player().GDP {
		t.Errorf("save/load diverged: %v vs %v", c.RegionControl, d.RegionControl)
	}
}

func TestAnnexOnlyBorderlands(t *testing.T) {
	c := mapCampaign(t)
	w := c.startWar("SOV", true)
	kiev, moscow := c.regionByName("Kiev"), c.regionByName("Moscow")
	c.setRegionController(kiev, PlayerNation)
	c.setRegionController(moscow, PlayerNation)
	c.makePeace(w, "annex")
	if !c.Annexed[kiev] || c.regionController(kiev) != PlayerNation {
		t.Error("Kiev borders Poland and should be annexed")
	}
	if c.Annexed[moscow] || c.regionController(moscow) != "SOV" {
		t.Error("Moscow is too far to annex and should go back")
	}
}

func TestReckoningReturnsSovietLand(t *testing.T) {
	c := mapCampaign(t)
	kiev := c.regionByName("Kiev")
	c.annexRegion(kiev)
	inf := c.Military.Units["infantry"]
	c.acceptReckoning()
	if c.regionController(kiev) != "SOV" || c.Annexed[kiev] {
		t.Error("Kiev should return to the USSR")
	}
	if c.Military.Units["infantry"] > inf*0.7 {
		t.Error("the army should be cut by a third")
	}
}

// After a peace Germany keeps it for three years: no new ultimatum, and
// Barbarossa goes around Poland instead of through it.
func TestTruceAfterPeace(t *testing.T) {
	c := mapCampaign(t)
	c.Date = Date{1941, 6}
	c.makePeace(c.startWar("GER", false), "white")
	c.changeRelations("GER", -100, -100) // as hostile as it gets
	c.barbarossa()
	if c.aiWarBetween("GER", "SOV") == nil {
		t.Fatal("bound by the peace, Germany should attack the Soviet Union around Poland")
	}
	for m := 0; m < 30; m++ {
		c.Tension["GER"] = 100
		c.checkUltimatums()
		for _, pe := range c.PendingEvents {
			if pe.ID == "ultimatum:GER" {
				t.Fatalf("an ultimatum %d months after the peace", m)
			}
		}
		c.Turn++
	}
	c.Turn = c.Truce["GER"]
	c.Tension["GER"] = 100
	c.checkUltimatums()
	found := false
	for _, pe := range c.PendingEvents {
		found = found || pe.ID == "ultimatum:GER"
	}
	if !found {
		t.Error("after the truce a hostile Germany at full readiness should send its ultimatum again")
	}
}
