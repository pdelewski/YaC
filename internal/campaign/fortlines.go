package campaign

import "fmt"

// Fortifications: the lines the powers built between the wars, and the
// bunkers a player builds province by province (the "fort" project).

// fortStep: what one level of fortification adds to a defence (level 5,
// a Maginot Line, doubles it).
const fortStep = 0.2

// fortLine: a historical line of fortifications, in service from a date,
// for its builder only — captured forts face the wrong way.
type fortLine struct {
	Name    string
	Owner   string
	Regions map[string]int
	From    Date
	Flag    string // built only if this flag is set (when the builder is played)
	// Stripped: the line is abandoned (its guns moved to a new border).
	Stripped func(c *Campaign) bool
}

var fortLines = []fortLine{
	{Name: "the Maginot Line", Owner: "FRA", Regions: map[string]int{"Alsace-Lorraine": 5}, From: Date{1936, 1}},
	{Name: "the Czechoslovak border fortifications", Owner: "CZE", Regions: map[string]int{"Bohemia": 3, "Moravia & Silesia": 3}, From: Date{1937, 6}},
	{Name: "the Belgian forts of Liège and Eben-Emael", Owner: "BEL", Regions: map[string]int{"Belgium": 2}, From: Date{1935, 1}},
	{Name: "the Stalin Line", Owner: "SOV", Regions: map[string]int{"Minsk": 2, "Kiev": 2}, From: Date{1938, 1},
		// With the border moved west into Poland (1939), its guns went to
		// the unfinished Molotov Line.
		Stripped: func(c *Campaign) bool { return c.holdsLandOf("SOV", "POL") }},
	{Name: "the Mannerheim Line", Owner: "FIN", Regions: map[string]int{"Karelia": 3}, From: Date{1939, 1}},
	{Name: "the West Wall", Owner: "GER", Regions: map[string]int{"Rhineland": 3, "Württemberg & Baden": 2}, From: Date{1939, 6}, Flag: FlagGerRhineland},
}

// lineLevel: the historical fortification of a region, if its builder
// holds it and the line is finished.
func (c *Campaign) lineLevel(r int) int {
	if r <= 0 || r >= len(c.Regions) {
		return 0
	}
	name := c.Regions[r].Name
	for _, l := range fortLines {
		lv := l.Regions[name]
		if lv == 0 || c.Date.Before(l.From.Year, l.From.Month) || c.regionController(r) != l.Owner {
			continue
		}
		if l.Stripped != nil && l.Stripped(c) {
			continue
		}
		// A played builder decides for itself (Germany's West Wall needs the
		// Rhineland remilitarised); the computer's powers build as history did.
		if l.Flag != "" && c.me() == l.Owner && !c.Flags[l.Flag] {
			continue
		}
		return lv
	}
	return 0
}

// fortLevel: the fortification of a region — the player's own bunkers or a
// historical line, whichever is stronger.
func (c *Campaign) fortLevel(r int) int {
	lv := c.lineLevel(r)
	if p := c.Province(r); p != nil && c.regionController(r) == c.me() && p.Fortification > lv {
		lv = p.Fortification
	}
	return lv
}

// fortFactor multiplies a defence by the region's fortifications.
func (c *Campaign) fortFactor(r int) float64 {
	return 1 + fortStep*float64(c.fortLevel(r))
}

// heldDefence: terrain and fortifications of a region the enemy holds.
func (c *Campaign) heldDefence(r int) float64 {
	return c.Regions[r].Defence * c.fortFactor(r)
}

// refreshFortLines lists the historical lines standing this month.
func (c *Campaign) refreshFortLines() {
	c.FortLines = nil
	for r := range c.Regions {
		lv := c.lineLevel(r)
		if lv == 0 {
			continue
		}
		for _, l := range fortLines {
			if l.Regions[c.Regions[r].Name] > 0 && c.regionController(r) == l.Owner {
				if c.FortLines == nil {
					c.FortLines = map[int]string{}
				}
				c.FortLines[r] = fmt.Sprintf("%s (level %d)", l.Name, lv)
				break
			}
		}
	}
}

// frontFort: the mean fortification factor of the provinces we hold on the
// front with an enemy (1 when unfortified).
func (c *Campaign) frontFort(enemy string) float64 {
	ours, _ := c.frontRegions(enemy)
	if len(ours) == 0 {
		return 1
	}
	f := 0.0
	for _, r := range ours {
		f += c.fortFactor(r)
	}
	return f / float64(len(ours))
}

// holdsLandOf: whether who holds any province that was victim's in 1921.
func (c *Campaign) holdsLandOf(who, victim string) bool {
	for r, o := range c.RegionControl {
		if o == who && r > 0 && r < len(c.Regions) && c.Regions[r].Owner == victim {
			return true
		}
	}
	return false
}
