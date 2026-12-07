package campaign

import "testing"

func TestWorldCycleExtends(t *testing.T) {
	for _, d := range []Date{{1944, 1}, {1960, 1}, {2009, 6}, {2050, 1}} {
		v := worldCycle(d)
		if v < 0.8 || v > 1.1 {
			t.Errorf("world cycle %s = %.2f", d, v)
		}
	}
	if worldCycle(Date{1960, 1}) <= worldCycle(Date{1944, 1}) {
		t.Error("post-war boom should beat wartime")
	}
}

func TestGermanAllianceWorldWar(t *testing.T) {
	c := mapCampaign(t)
	playUntil(t, c, 1941, 7, map[string]int{"danzig_demands": 0, "hitler": 1})
	if c.GameOver {
		t.Fatal(c.GameOverReason)
	}
	if c.Control["FRA"] != "GER" && c.aiWarBetween("GER", "FRA") == nil {
		t.Error("Germany should have turned west in 1940")
	}
	if c.aiWarBetween("GER", "SOV") == nil && !c.Flags[FlagSovietDefeated] {
		t.Error("Barbarossa should have started in June 1941")
	}
}

func TestSovietAlliancePostwar(t *testing.T) {
	c := mapCampaign(t)
	// Fight on: a separate peace with Germany would end the alliances.
	choices := map[string]int{"danzig_demands": 1, "hitler": 2, "peace:GER": 1}
	playUntil(t, c, 1938, 11, choices)
	c.Nations["SOV"].Relations = 90
	c.Flags[FlagSovietInfluence] = true
	if res, err := c.ProposeTreaty("SOV", TreatyAlliance); err != nil || !res.Accepted {
		t.Fatalf("Soviet alliance: %+v %v", res, err)
	}
	playUntil(t, c, 1950, 1, choices)
	if c.GameOver {
		t.Fatal(c.GameOverReason)
	}
	if !c.Flags[FlagGermanyDefeated] || !c.Flags[FlagUSBomb] {
		t.Errorf("flags: %v", c.Flags)
	}
	silesia := false
	for i, r := range c.Regions {
		if r.Name == "Silesia" && c.regionController(i) == PlayerNation {
			silesia = true
		}
	}
	if !silesia {
		t.Error("Poland should get Silesia at the peace conference")
	}
	if len(c.AIWars) != 0 {
		t.Errorf("wars still running in 1950: %+v", c.AIWars[0])
	}
}

func TestPostwarTechGates(t *testing.T) {
	c := NewCampaign(1)
	c.Tech.Researched["electronics"] = true
	c.Tech.Researched["cryptology"] = true
	if ok, _ := c.TechStatus(techByID["computers"]); ok {
		t.Error("computers before 1946")
	}
	c.Date = Date{1946, 1}
	if ok, why := c.TechStatus(techByID["computers"]); !ok {
		t.Errorf("computers in 1946: %s", why)
	}
}
