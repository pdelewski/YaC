package campaign

import "testing"

func provinceNamed(c *Campaign, name string) *Province {
	for _, p := range c.Provinces {
		if p.Name == name {
			return p
		}
	}
	return nil
}

func TestIndustry1921(t *testing.T) {
	c := mapCampaign(t)
	ind := c.Industry
	if !ind.Initialised || ind.Goods[GoodCoal].Exports <= 0 || ind.Goods[GoodOre].Imports <= 0 {
		t.Fatalf("1921: Poland exports coal and imports ore: %+v %+v", ind.Goods[GoodCoal], ind.Goods[GoodOre])
	}
	if c.rawTradeBalance() != 0 {
		t.Error("the 1921 trade is the baseline")
	}
	if ind.Capacity["army"] <= 0 || ind.Capacity["navy"] != 0 {
		t.Errorf("capacity %v", ind.Capacity)
	}
}

func TestPlantRequirements(t *testing.T) {
	c := mapCampaign(t)
	warsaw := provinceNamed(c, "Warsaw Voivodeship")
	if err := c.StartProject(warsaw.Region, "coal_mine"); err == nil {
		t.Error("no coal under Warsaw")
	}
	if err := c.StartProject(warsaw.Region, "synthetic_fuel"); err == nil {
		t.Error("synthetic fuel needs the technology")
	}
	silesia := provinceNamed(c, "Silesian Voivodeship")
	if err := c.StartProject(silesia.Region, "coal_mine"); err != nil {
		t.Fatal(err)
	}
	c.Projects[0].Progress = c.Projects[0].Months - 1
	before := silesia.Plants["coal_mine"]
	c.advanceProjects()
	if silesia.Plants["coal_mine"] != before+1 {
		t.Error("the mine should be finished")
	}
}

func TestOccupationAndBlockade(t *testing.T) {
	c := mapCampaign(t)
	c.Military.Units["armour"] = 20
	c.startWar("GER", false)
	for _, name := range []string{"Silesian Voivodeship", "Lwów Voivodeship", "Stanisławów Voivodeship"} {
		c.setRegionController(provinceNamed(c, name).Region, "GER")
	}
	c.industryTick()
	ind := c.Industry
	if ind.Goods[GoodOil].Production != 0 || ind.FuelFactor >= 1 {
		t.Errorf("without the oil fields the tanks run dry: oil %.1f fuel %.2f", ind.Goods[GoodOil].Production, ind.FuelFactor)
	}
	if ind.ImportAccess >= 1 {
		t.Error("the sea is closed in wartime")
	}
	q := c.unitQuality(unitTypeByID["armour"])
	if q >= 1+c.techModifiers().Military {
		t.Errorf("armour quality %.2f should suffer from the fuel shortage", q)
	}
}

func TestProductionCapacity(t *testing.T) {
	c := mapCampaign(t)
	c.startWar("GER", false)
	c.industryTick()
	c.Industry.ImportAccess = 0 // full blockade
	c.Military.Queue = nil
	if err := c.QueueUnit("armour", 1); err != nil {
		t.Fatal(err)
	}
	c.militaryTick(c.militaryUpkeep()+1000, 0)
	o := c.Military.Queue[0]
	if o.Progress > c.Industry.Capacity["armour"]+1e-6 {
		t.Errorf("progress %.1f beyond the works' capacity %.1f", o.Progress, c.Industry.Capacity["armour"])
	}
}

func TestRelocation(t *testing.T) {
	c := mapCampaign(t)
	from, to := provinceNamed(c, "Silesian Voivodeship"), provinceNamed(c, "Lublin Voivodeship")
	if err := c.RelocatePlant(from.Region, "coal_mine", to.Region); err == nil {
		t.Error("mines cannot move")
	}
	n := from.Plants["steelworks"]
	if err := c.RelocatePlant(from.Region, "steelworks", to.Region); err != nil {
		t.Fatal(err)
	}
	if from.Plants["steelworks"] != n-1 {
		t.Fatal("the plant leaves at once")
	}
	for i := 0; i < 3; i++ {
		c.relocationsTick()
	}
	if to.Plants["steelworks"] != 1 || len(c.Industry.Relocations) != 0 {
		t.Errorf("arrived: %v, in transit %d", to.Plants, len(c.Industry.Relocations))
	}
}
