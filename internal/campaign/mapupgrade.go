package campaign

import (
	"civilization/internal/worldmap"
	"sort"
)

// upgradeMap brings a save made on an older map up to the current one. The
// map only grows: older regions keep their numbers, and finer provinces
// are carved out of a parent. A new piece is held by whoever held its
// parent, and one of the player's own gets its share of the parent's
// province (people and industry by area).
func (c *Campaign) upgradeMap(m *worldmap.Map) {
	old := len(c.Regions)
	if m == nil || old == 0 || old >= len(m.Regions) {
		return
	}
	oldTiles := make([]int, old)
	for i := range oldTiles {
		oldTiles[i] = c.Regions[i].Tiles
	}
	c.initRegions(m)
	for i := old; i < len(m.Regions); i++ {
		p := m.Regions[i].Parent
		if p <= 0 || p >= old {
			continue
		}
		if o, ok := c.RegionControl[p]; ok {
			c.RegionControl[i] = o
		}
		if c.Annexed[p] {
			c.markAnnexed(i)
		}
		parent := c.Province(p)
		if parent == nil || oldTiles[p] == 0 {
			continue
		}
		share := float64(c.Regions[i].Tiles) / float64(oldTiles[p])
		reg := c.Regions[i]
		c.Provinces = append(c.Provinces, &Province{
			Region: i, Name: reg.Name, Capital: reg.Name,
			Population: parent.Population * share, Industry: parent.Industry * share,
			Minorities: parent.Minorities, Resources: regionResources[reg.Name],
			Infrastructure: parent.Infrastructure, Literacy: parent.Literacy, Coastal: len(reg.Zones) > 0,
			Loyalty: parent.Loyalty, Ceded: parent.Ceded,
		})
		parent.Population *= 1 - share
		parent.Industry *= 1 - share
	}
	sort.Slice(c.Provinces, func(i, j int) bool { return c.Provinces[i].Name < c.Provinces[j].Name })
	c.normaliseIndustry()
	c.logf("world", "The map has finer provinces now (%d new); the game goes on where it was.", len(m.Regions)-old)
}
