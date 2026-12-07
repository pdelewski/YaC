package campaign

import "testing"

func TestFreeHistoryWarOverseas(t *testing.T) {
	c := mapCampaign(t)
	if err := c.DeclareWar("USA"); err == nil {
		t.Fatal("historical rules: war with the USA should need a border")
	}
	c.Free = true
	if err := c.DeclareWar("USA"); err != nil {
		t.Fatal(err)
	}
	w := c.war("USA")
	if !w.Distant {
		t.Fatal("a war with the USA has no land front")
	}
	if c.enemyCommitment(w) != 0 {
		t.Fatal("a distant enemy commits nothing against the Polish front")
	}
	for i := 0; i < 24 && !c.hasPendingPeace("USA") && !c.GameOver; i++ {
		for len(c.PendingEvents) > 0 {
			if err := c.ResolveEvent(c.PendingEvents[0].ID, 0); err != nil {
				t.Fatal(err)
			}
		}
		if c.hasPendingPeace("USA") {
			break
		}
		if err := c.EndTurn(); err != nil {
			t.Fatal(err)
		}
	}
	if c.AtWar("USA") && !c.hasPendingPeace("USA") {
		t.Fatalf("two years of a war neither side can win should bring a peace offer (pressure %.1f, %s)", w.Pressure, w.Report)
	}
	if c.GameOver {
		t.Fatal("a distant war cannot conquer Poland")
	}
	var offer PendingEvent
	for _, pe := range c.PendingEvents {
		if pe.ID == "peace:USA" {
			offer = pe
		}
	}
	if offer.Choices[0].Effect != "indemnity" {
		t.Fatalf("the USA wins at sea and should dictate an indemnity: %+v", offer)
	}
	before := c.Player().Treasury
	if err := c.ResolveEvent("peace:USA", 0); err != nil {
		t.Fatal(err)
	}
	if c.AtWar("USA") || c.Player().Treasury >= before {
		t.Fatal("peace with an indemnity should end the war and cost the treasury")
	}
}

func TestFreeHistoryJoinAIWarAndConquest(t *testing.T) {
	c := mapCampaign(t)
	aw := c.startAIWar("Test War", []string{"GER"}, []string{"FRA"})
	if err := c.JoinAIWar(aw.ID, false); err == nil {
		t.Fatal("historical rules: joining should be refused")
	}
	c.Free = true
	if err := c.JoinAIWar(aw.ID, false); err != nil {
		t.Fatal(err)
	}
	w := c.war("GER")
	if w == nil || !contains(w.Allies, "FRA") {
		t.Fatalf("Poland should fight Germany with France at its side: %+v", w)
	}
	// Take every German region and make peace: Germany is gone.
	for r, reg := range c.Regions {
		if reg.Owner == "GER" {
			c.setRegionController(r, PlayerNation)
		}
	}
	c.makePeace(w, "annex")
	if c.controller("GER") != PlayerNation {
		t.Fatalf("Germany should be Polish, controller %q", c.controller("GER"))
	}
	if !c.Annexed[c.regionByName("Brandenburg & Berlin")] {
		t.Fatal("Berlin should be annexed, not only the borderlands")
	}
}

func TestFreeHistoryResearchDates(t *testing.T) {
	c := NewCampaign(1)
	t1 := techByID["fission"]
	for _, p := range t1.Prereqs {
		c.Tech.Researched[p] = true
	}
	c.Tech.Researched["modern_physics"] = true
	if ok, _ := c.TechStatus(t1); ok {
		t.Fatal("historical rules: no fission in 1921")
	}
	c.Free = true
	if ok, why := c.TechStatus(t1); !ok {
		t.Fatal("free history: fission when the prerequisites are done:", why)
	}
}
