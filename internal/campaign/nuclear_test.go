package campaign

import "testing"

func TestNuclearStrikeForcesSurrender(t *testing.T) {
	c := mapCampaign(t)
	w := c.startWar("GER", false)
	if err := c.NuclearStrike("GER", 1); err == nil {
		t.Fatal("no bomb yet: the strike should be refused")
	}
	c.Tech.Researched["nuclear_weapon"] = true
	c.Military.Nukes = 2
	c.Military.Units["bomber"] = 1
	targets := c.nukeTargets(w)
	army, capital := -1, -1
	for _, tg := range targets {
		if tg.Kind == "army" && army < 0 {
			army = tg.Region
		}
		if tg.Kind == "capital" {
			capital = tg.Region
		}
	}
	if army < 0 || capital < 0 {
		t.Fatalf("targets %+v", targets)
	}
	stock, rel := c.Nations["GER"].MilitaryStock, c.Nations["GBR"].Relations
	if err := c.NuclearStrike("GER", army); err != nil {
		t.Fatal(err)
	}
	if c.Nations["GER"].MilitaryStock >= stock || c.Nations["GBR"].Relations >= rel || !c.AtWar("GER") {
		t.Errorf("after one bomb: stock %.0f→%.0f, Britain %.0f→%.0f, at war %v", stock, c.Nations["GER"].MilitaryStock,
			rel, c.Nations["GBR"].Relations, c.AtWar("GER"))
	}
	if err := c.NuclearStrike("GER", capital); err != nil {
		t.Fatal(err)
	}
	if c.AtWar("GER") || c.Military.Nukes != 0 || c.Nuked[capital] == "" {
		t.Fatalf("Germany should surrender after the capital is hit; at war %v, bombs %d", c.AtWar("GER"), c.Military.Nukes)
	}
	gained := 0
	for r, o := range c.RegionControl {
		if o == PlayerNation && c.Regions[r].Owner == "GER" {
			gained++
		}
	}
	if gained == 0 {
		t.Error("the surrender should give Poland the German borderlands")
	}
}

func TestBuildNuke(t *testing.T) {
	c := mapCampaign(t)
	if c.BuildNuke() == nil {
		t.Fatal("no technology: building should be refused")
	}
	c.Tech.Researched["nuclear_weapon"] = true
	c.Player().Treasury = 1000
	if err := c.BuildNuke(); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < nukeMonths; i++ {
		c.nuclearTick()
	}
	if c.Military.Nukes != 1 || c.Player().Treasury != 1000-nukeCost {
		t.Errorf("bombs %d, treasury %.0f", c.Military.Nukes, c.Player().Treasury)
	}
}
