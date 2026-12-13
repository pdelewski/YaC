package campaign

import (
	"encoding/json"
	"testing"
)

// A save from the older map (245 regions) is brought up to the finer one:
// numbers kept, new provinces held by whoever held their parent, and the
// player's own province split by area.
func TestUpgradeMap(t *testing.T) {
	m := loadWorld(t)
	const oldN = 246
	if len(m.Regions) <= oldN {
		t.Skip("the map has no finer provinces")
	}
	c := autopilotWorld(t, "USA", 1938, 1, nil)
	c.initProvinces(m)
	// Make it look like an old save: drop the new regions, fold their
	// area and their provinces back into the parents.
	for i := oldN; i < len(c.Regions); i++ {
		p := m.Regions[i].Parent
		c.Regions[p].Tiles += c.Regions[i].Tiles
		if pr, ch := c.Province(p), c.Province(i); pr != nil && ch != nil {
			pr.Population += ch.Population
			pr.Industry += ch.Industry
		}
		delete(c.RegionControl, i)
	}
	var keep []*Province
	for _, p := range c.Provinces {
		if p.Region < oldN {
			keep = append(keep, p)
		}
	}
	c.Provinces = keep
	c.Regions = c.Regions[:oldN]
	yangtze := c.regionByName("Yangtze")
	c.RegionControl[yangtze] = "JPN"
	pop := c.totalPopulation()

	data, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	c = &Campaign{}
	if err := json.Unmarshal(data, c); err != nil {
		t.Fatal(err)
	}
	c.upgradeMap(m)
	if len(c.Regions) != len(m.Regions) {
		t.Fatalf("regions %d, map %d", len(c.Regions), len(m.Regions))
	}
	if r := c.regionByName("Lower Yangtze"); c.regionController(r) != "JPN" {
		t.Errorf("Lower Yangtze should stay with the occupier of the Yangtze, held by %q", c.regionController(r))
	}
	hawaii := c.regionByName("Hawaii")
	if p := c.Province(hawaii); p == nil || p.Population <= 0 {
		t.Fatal("Hawaii should become an American province with people")
	}
	if d := c.totalPopulation() - pop; d > 0.01 || d < -0.01 {
		t.Errorf("splitting provinces should not change the population: %.3f", d)
	}
	for i := 0; i < 3; i++ {
		c.EndTurn()
	}
}
