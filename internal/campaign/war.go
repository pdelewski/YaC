package campaign

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"

	"civilization/internal/worldmap"
)

// ErrGameOver is returned when Poland has capitulated.
var ErrGameOver = errors.New("the campaign is over")

// RegionInfo is a map region as the war system sees it.
type RegionInfo struct {
	ID         int      `json:"id"`
	Name       string   `json:"name"`
	Owner      string   `json:"owner"` // owner in 1921
	X          float64  `json:"x"`
	Y          float64  `json:"y"`
	Value      float64  `json:"value"`   // economic weight within its nation, 0..1
	Defence    float64  `json:"defence"` // terrain multiplier for the defender
	Neighbours []int    `json:"neighbours"`
	Tiles      int      `json:"tiles"`           // land area in map tiles
	Zones      []string `json:"zones,omitempty"` // sea zones on its coast
}

// War is a war between Poland (with allies) and one enemy power.
type War struct {
	ID         string   `json:"id"`
	Enemy      string   `json:"enemy"`
	Name       string   `json:"name"`
	Start      string   `json:"start"`
	Weeks      int      `json:"weeks"`
	Aggressor  bool     `json:"aggressor"`          // Poland declared it
	Surprise   bool     `json:"surprise,omitempty"` // the enemy struck without warning (Barbarossa)
	Posture    string   `json:"posture"`            // defend | attack | delay
	Allocation float64  `json:"allocation"`
	Allies     []string `json:"allies"` // nations fighting the enemy on Poland's side
	EnemyStart float64  `json:"enemy_start"`
	PolStart   float64  `json:"pol_start"`
	EnemyLoss  float64  `json:"enemy_loss"`
	PolLoss    float64  `json:"pol_loss"`
	// Last week's front report.
	PolFront   float64 `json:"pol_front"`
	EnemyFront float64 `json:"enemy_front"`
	Report     string  `json:"report"`
	// Regions that changed hands this month.
	MonthLost  []string `json:"month_lost"`
	MonthTaken []string `json:"month_taken"`
	MonthFreed []string `json:"month_freed"`
	// The map war: the enemy's main thrusts this month and last week's attacks.
	PeaceOffered int   `json:"peace_offered,omitempty"` // week of the last enemy peace offer
	Nuked        int   `json:"nuked,omitempty"`         // atomic bombs dropped on the enemy
	CapitalHit   bool  `json:"capital_hit,omitempty"`
	Thrusts      []int `json:"thrusts,omitempty"`
	// Invasion: the sea where the enemy gathers its fleet to land on our coast.
	Invasion string          `json:"invasion,omitempty"`
	Attacks  [][2]int        `json:"attacks,omitempty"`
	forces   map[int]float64 // enemy forces by region this week
	// A war without a land front (free history): fought at sea, in the air
	// and with money; Pressure > 0 when Poland is winning it.
	Distant bool `json:"distant,omitempty"`
	// The air war this month: −1 (the enemy rules the sky) .. +1 (Poland
	// does), the Polish bombers' support (0..1) and a summary.
	Sky        float64 `json:"sky,omitempty"`
	AirSupport float64 `json:"air_support,omitempty"`
	AirReport  string  `json:"air_report,omitempty"`
	Pressure   float64 `json:"pressure,omitempty"`
	Months     int     `json:"months,omitempty"`
}

// warPower is the army in the field once reservists are mobilised.
func (c *Campaign) warPower() float64 {
	m := &c.Military
	reserves := m.Reserves * 2500
	if m.Doctrine == "mass" {
		reserves *= 1.5
	}
	return c.militaryPower() - m.Reserves*900*map[bool]float64{true: 1.5, false: 1}[m.Doctrine == "mass"] + reserves
}

// Postures for a front.
var Postures = map[string]string{
	"defend": "Hold the line: armies dig in; counter-attacks only to win back Polish land.",
	"attack": "Offensive: armies next to a weak enemy province attack it together.",
	"delay":  "Fighting retreat: trade land for time, preserve the army.",
}

// initRegions builds region adjacency and weights from the world map.
func (c *Campaign) initRegions(m *worldmap.Map) {
	n := len(m.Regions)
	regions := make([]RegionInfo, n)
	tiles := make([]float64, n)
	terr := make([][12]float64, n)
	adj := make([]map[int]bool, n)
	for i, r := range m.Regions {
		regions[i] = RegionInfo{ID: i, Name: r.Name, Owner: r.Owner, X: r.X, Y: r.Y, Tiles: r.Tiles}
		adj[i] = map[int]bool{}
	}
	for y := 0; y < m.Height; y++ {
		for x := 0; x < m.Width; x++ {
			k := y*m.Width + x
			r := int(m.Region[k])
			if r == 0 {
				continue
			}
			tiles[r]++
			if t := m.Terrain[k]; int(t) < 12 {
				terr[r][t]++
			}
			for _, d := range [][2]int{{1, 0}, {0, 1}} {
				nx, ny := x+d[0], y+d[1]
				if nx >= m.Width || ny >= m.Height {
					continue
				}
				o := int(m.Region[ny*m.Width+nx])
				if o != 0 && o != r {
					adj[r][o] = true
					adj[o][r] = true
				}
			}
		}
	}
	// Economic weight: populated latitudes in Europe count fully.
	totals := map[string]float64{}
	for i := 1; i < n; i++ {
		lat := m.Lat0 - regions[i].Y*m.DLat
		lon := m.Lon0 + regions[i].X*m.DLon
		w := tiles[i]
		if lat > 58 || lat < 38 || lon > 55 {
			w *= 0.04 // tundra, desert and Siberia: vast but empty
		}
		regions[i].Value = w
		totals[regions[i].Owner] += w
		t := tiles[i]
		if t > 0 {
			regions[i].Defence = 1 + 0.8*terr[i][worldmap.Marsh]/t + 0.7*terr[i][worldmap.Mountains]/t +
				0.25*terr[i][worldmap.Forest]/t + 0.25*terr[i][worldmap.Hills]/t
		} else {
			regions[i].Defence = 1
		}
		for o := range adj[i] {
			regions[i].Neighbours = append(regions[i].Neighbours, o)
		}
		sort.Ints(regions[i].Neighbours)
	}
	for i := 1; i < n; i++ {
		if t := totals[regions[i].Owner]; t > 0 {
			regions[i].Value /= t
		}
	}
	defer c.assignZones(m)
	c.Regions = regions
	if c.japanPlayed() {
		c.linkNarrowSeas()
	}
}

// Controller of a region now.
func (c *Campaign) regionController(r int) string {
	if o, ok := c.RegionControl[r]; ok {
		return o
	}
	if r <= 0 || r >= len(c.Regions) {
		return ""
	}
	return c.controller(c.Regions[r].Owner)
}

// AtWar reports whether Poland is at war with id.
func (c *Campaign) AtWar(id string) bool { return c.war(id) != nil }

func (c *Campaign) war(id string) *War {
	for _, w := range c.Wars {
		if w.Enemy == id {
			return w
		}
	}
	return nil
}

// enemyOf reports whether nation x fights on the enemy side in some war.
func (c *Campaign) enemyNations() map[string]bool {
	m := map[string]bool{}
	for _, w := range c.Wars {
		m[w.Enemy] = true
	}
	return m
}

// occupiedShare is the share of Poland's economy held by enemies.
func (c *Campaign) occupiedShare() float64 {
	if len(c.Wars) == 0 && len(c.RegionControl) == 0 {
		return 0
	}
	enemies := c.enemyNations()
	lost, total := 0.0, 0.0
	for _, p := range c.Provinces {
		w := p.Population/30 + p.Industry
		total += w
		if enemies[c.regionController(p.Region)] {
			lost += w
		}
	}
	if total == 0 {
		return 0
	}
	return lost / total
}

// polishRegions lists regions controlled by Poland.
func (c *Campaign) polishRegions() []int {
	var out []int
	for i := 1; i < len(c.Regions); i++ {
		if c.regionController(i) == c.me() {
			out = append(out, i)
		}
	}
	return out
}

// frontRegions returns (Polish-held, enemy-held) regions along the front with id.
func (c *Campaign) frontRegions(id string) (ours, theirs []int) {
	seenO, seenT := map[int]bool{}, map[int]bool{}
	for _, r := range append(c.polishRegions(), c.stagingRegions()...) {
		for _, nb := range c.Regions[r].Neighbours {
			if c.regionController(nb) == id && (c.frontInTheatre(id, r, nb) || c.regionController(r) != c.me()) {
				if !seenO[r] {
					seenO[r] = true
					ours = append(ours, r)
				}
				if !seenT[nb] {
					seenT[nb] = true
					theirs = append(theirs, nb)
				}
			}
		}
	}
	return ours, theirs
}

// frontInTheatre: can a land front with id run between our region r and
// its region nb? In Europe, North Africa and the Middle East anywhere; in
// Asia when Japan is in the war; elsewhere only where our own land borders
// the enemy's own — a defeated France's African colonies do not carry a
// German army to Nigeria, nor lost colonies lead it on to India.
func (c *Campaign) frontInTheatre(id string, r, nb int) bool {
	theatre := func(x int) bool {
		lon := -180 + c.Regions[x].X*0.4
		lat := 75 - c.Regions[x].Y*0.25
		if lon > -30 && lon < 60 && lat > 25 {
			return true
		}
		return (id == "JPN" || c.me() == "JPN") && (lon > 88 || lon < -130)
	}
	if theatre(r) && theatre(nb) {
		return true
	}
	return c.Regions[nb].Owner == id && (c.Regions[r].Owner == c.me() || theatre(r))
}

// enemyCommitment is the share of the enemy's army facing Poland.
func (c *Campaign) enemyCommitment(w *War) float64 {
	if w.Distant {
		return 0 // no land front: its armies do not face Poland's
	}
	e := c.Nations[w.Enemy]
	other := 0.0
	for _, a := range w.Allies {
		an := c.Nations[a]
		if an == nil || c.profile(a).Neighbour && a != "GER" && a != "SOV" {
			continue // small neighbours fight on the Polish front
		}
		weight := c.reliability(a) * math.Min(1.5, an.MilitaryStock/math.Max(e.MilitaryStock, 1))
		if aw := c.aiWarBetween(w.Enemy, a); aw != nil {
			// Actually fighting on its own front: the enemy must man it in
			// earnest, whatever the ally's size — if it is a land front.
			weight = 0.25 + math.Min(1.5, an.MilitaryStock/math.Max(e.MilitaryStock, 1))
			if aw.Theatre != TheatreAsia && (!c.landContact(aw) || !c.landNeighbours(a, w.Enemy)) {
				weight *= 0.3
			}
			if phoneyWar(aw) {
				weight *= 0.5
			}
		}
		other += weight
	}
	// Any other great power at war with the enemy on its own front ties down
	// its divisions too, ally of ours or not: a France that would not fight
	// for Poland but fights for itself still holds the Rhine.
	seen := map[string]bool{c.me(): true}
	for _, a := range w.Allies {
		seen[a] = true
	}
	for _, aw := range c.AIWars {
		var foes []string
		switch {
		case contains(aw.SideA, w.Enemy):
			foes = aw.SideB
		case contains(aw.SideB, w.Enemy):
			foes = aw.SideA
		default:
			continue
		}
		if c.theatreShare(w.Enemy, aw) < 0.5 {
			continue // a war on the far side of the world
		}
		for _, a := range foes {
			an := c.Nations[a]
			if seen[a] || an == nil || !c.profile(a).Great || c.controller(a) != a {
				continue
			}
			seen[a] = true
			weight := 0.25 + math.Min(1.5, an.MilitaryStock/math.Max(e.MilitaryStock, 1))
			if aw.Theatre != TheatreAsia && (!c.landContact(aw) || !c.landNeighbours(a, w.Enemy)) {
				// A war at sea and in the air (Britain before 1944) ties down
				// coastal and air defences, not the army.
				weight *= 0.3
			}
			if phoneyWar(aw) {
				weight *= 0.5
			}
			other += weight
		}
	}
	return clamp(0.9-0.8*other, 0.35, 0.9) * (1 - c.farEastShare(w.Enemy)) * c.frontReach(w.Enemy)
}

// landNeighbours: whether a and b hold provinces next to each other.
func (c *Campaign) landNeighbours(a, b string) bool {
	for r, reg := range c.Regions {
		if r == 0 || c.regionController(r) != a {
			continue
		}
		for _, nb := range reg.Neighbours {
			if c.regionController(nb) == b {
				return true
			}
		}
	}
	return false
}

// phoneyWar: a West that sits behind its forts in the first months ties
// down only a screen (Germany kept a quarter of its army in the West in
// September 1939).
func phoneyWar(aw *AIWar) bool {
	return aw.Months < 8 && math.Abs(aw.Progress) < 10
}

// frontReach: how much of its army a great power can keep supplied on our
// front — all of it within some 12° of its capital, less and less beyond
// (Germany could keep a few divisions in Libya, not the Wehrmacht).
func (c *Campaign) frontReach(id string) float64 {
	pk := nationPacks[id]
	if pk == nil || len(c.Regions) == 0 {
		return 1
	}
	home := c.regionByName(pk.Capital)
	if home <= 0 || c.regionController(home) != id {
		return 1
	}
	_, theirs := c.frontRegions(id)
	if len(theirs) == 0 {
		return 1
	}
	h := c.Regions[home]
	d := math.Inf(1)
	for _, r := range theirs {
		for _, z := range c.Regions[r].Zones {
			if c.SeaControl[z] == id {
				return 1 // supplied across a sea it holds: a beachhead, not the end of a long road
			}
		}
	}
	for _, r := range theirs {
		g := c.Regions[r]
		lat := 75 - (g.Y+h.Y)/2*0.25
		dx := (g.X - h.X) * 0.4 * math.Cos(lat*math.Pi/180)
		dy := (g.Y - h.Y) * 0.25
		d = math.Min(d, math.Hypot(dx, dy))
	}
	return clamp(1-(d-12)/25, 0.25, 1)
}

// alliedFrontSupport is what allies add directly to the Polish front.
func (c *Campaign) alliedFrontSupport(w *War) float64 {
	s := 0.0
	for _, a := range w.Allies {
		if c.Nations[a] == nil {
			continue // a state the world does not model (the Netherlands)
		}
		prof := c.profile(a)
		switch {
		case a == "GER" || a == "SOV":
			// Mostly on their own front (see enemyCommitment); some corps
			// fight alongside the Polish army.
			s += c.Nations[a].MilitaryStock * c.reliability(a) * 0.15
		case prof.Neighbour:
			s += c.Nations[a].MilitaryStock * c.reliability(a) * 0.4
		}
	}
	return s
}

// totalAllocation of Polish forces over all fronts.
func (c *Campaign) normaliseAllocations() {
	sum := 0.0
	for _, w := range c.Wars {
		sum += w.Allocation
	}
	if sum <= 0 {
		for _, w := range c.Wars {
			w.Allocation = 1 / float64(len(c.Wars))
		}
		return
	}
	for _, w := range c.Wars {
		w.Allocation /= sum
	}
}

// landAllocation: the share of the army on this front, counting only the
// wars with a land front — a war fought at sea and in the air needs no
// divisions.
func (c *Campaign) landAllocation(w *War) float64 {
	sum := 0.0
	for _, o := range c.Wars {
		if !o.Distant {
			sum += o.Allocation
		}
	}
	if sum <= 0 {
		return w.Allocation
	}
	return w.Allocation / sum
}

// startWar begins a war between Poland and id.
func (c *Campaign) startWar(id string, aggressor bool) *War {
	if w := c.war(id); w != nil {
		return w
	}
	e := c.Nations[id]
	if id == "SOV" && !c.polish() && !c.Flags[FlagSovietDefeated] && !c.Flags["red_army_mobilised"] {
		// The reservists of the military districts: Russia's depth in men.
		c.Flags["red_army_mobilised"] = true
		e.MilitaryStock *= 1.25
		c.logf("war", "The Soviet Union calls up its reserves: millions of men report to the military districts, and the factories of the west are loaded onto trains for the Urals.")
	}
	w := &War{ID: c.newID("w"), Enemy: id, Start: c.Date.String(), Aggressor: aggressor, Posture: "defend",
		Name: fmt.Sprintf("%s-%s War", c.playerAdj(), adjective(id)), EnemyStart: e.MilitaryStock, PolStart: c.militaryPower()}
	if aggressor {
		w.Posture = "attack"
	}
	if len(c.Wars) == 0 {
		// General mobilisation.
		c.Player().Stability = math.Min(100, c.Player().Stability+10)
		c.logf("war", "General mobilisation: reservists report to their regiments.")
	}
	w.Allocation = 1
	if len(c.Wars) > 0 {
		w.Allocation = 0.5 // split the army; the player can rebalance
		for _, o := range c.Wars {
			o.Allocation *= 1 - w.Allocation
		}
	}
	if len(c.Regions) > 0 {
		ours, theirs := c.frontRegions(id)
		w.Distant = len(ours) == 0 && len(theirs) == 0
	}
	c.Wars = append(c.Wars, w)
	c.normaliseAllocations()
	if c.WarHistory == nil {
		c.WarHistory = map[string]int{}
	}
	c.WarHistory[id]++
	for _, t := range c.Treaties {
		if t.Has(id) && t.Has(c.me()) {
			c.removeTreaty(t)
			break
		}
	}
	c.changeRelations(id, -60, -40)
	c.Tension[id] = 0

	// Allies decide whether to honour their word.
	rng := c.rng()
	for _, t := range c.Treaties {
		if !t.Has(c.me()) {
			continue
		}
		ally := t.Other(c.me())
		if ally == id || c.controller(ally) != ally || c.allied(ally, id) {
			continue
		}
		if t.Against != "" && t.Against != id {
			continue
		}
		if ally == "JPN" && id == "SOV" && (c.Flags[FlagJapanBeaten] || c.Flags[FlagJapanSovietPact]) {
			// Beaten at Khalkhin Gol, or bound by the neutrality pact:
			// Tokyo looks south (April 1941).
			c.logf("warning", "Japan keeps out of the war with the Soviet Union: the north is closed to it.")
			continue
		}
		if t.Type != TreatyAlliance && !(t.Type == TreatyGuarantee && t.B == c.me()) {
			continue
		}
		if aggressor && t.Type == TreatyGuarantee {
			continue // a guarantee does not cover a war Poland started
		}
		chance := 0.5 + 0.5*c.reliability(ally) + c.Nations[ally].Relations/200
		if rng.Float64() < chance {
			w.Allies = append(w.Allies, ally)
			c.logf("war", "%s declares war on %s.", c.Nations[ally].Name, e.Name)
		} else {
			c.changeRelations(ally, -10, -10)
			c.logf("warning", "%s finds reasons not to fight.", c.Nations[ally].Name)
		}
	}
	verb := "invades " + c.playerName()
	if aggressor {
		verb = "is invaded by " + c.playerName()
	}
	c.logf("war", "WAR: %s %s.", e.Name, verb)
	return w
}

// DeclareWar starts a war chosen by the player.
func (c *Campaign) DeclareWar(id string) error {
	e := c.Nations[id]
	if e == nil || e.IsPlayer || c.controller(id) != id {
		return ErrUnknownNation
	}
	if c.AtWar(id) {
		return &ActionError{"Already at war."}
	}
	if c.allied(c.me(), id) {
		return &ActionError{"Denounce the alliance first."}
	}
	front, _ := c.frontRegions(id)
	if len(front) == 0 && !c.borders(id) && !c.Free && c.polish() {
		return &ActionError{"Poland has no border with " + e.Name + "."}
	}
	c.goToWar(id)
	return nil
}

// goToWar: Poland starts a war with id, breaking any pact with it.
func (c *Campaign) goToWar(id string) {
	if t := c.treaty(c.me(), id, TreatyNAP); t != nil {
		c.removeTreaty(t)
		for _, o := range c.NationOrder {
			if o != c.me() && o != id {
				c.changeRelations(o, -10, -5)
			}
		}
		c.logf("diplomacy", "%s breaks the %s.", c.playerName(), t.Name)
	}
	c.Player().Stability -= 5
	c.changeRelations("GBR", -10, -5)
	c.changeRelations("USA", -5, -3)
	c.startWar(id, true)
	c.victimAlliesJoin(id)
}

// borders reports a land border with id (works without map data, too).
func (c *Campaign) borders(id string) bool {
	if len(c.Regions) == 0 {
		return c.profile(id).Neighbour
	}
	_, theirs := c.frontRegions(id)
	return len(theirs) > 0
}

// SetFront changes the posture and force allocation of a front.
func (c *Campaign) SetFront(enemy, posture string, allocation float64) error {
	w := c.war(enemy)
	if w == nil {
		return &ActionError{"Not at war with that nation."}
	}
	if _, ok := Postures[posture]; !ok {
		return &ActionError{"Unknown posture."}
	}
	w.Posture = posture
	if allocation > 0 {
		w.Allocation = clamp(allocation, 0.05, 1)
		// Scale the other fronts to fill the rest.
		rest := 0.0
		for _, o := range c.Wars {
			if o != w {
				rest += o.Allocation
			}
		}
		for _, o := range c.Wars {
			if o != w {
				if rest > 0 {
					o.Allocation = o.Allocation / rest * (1 - w.Allocation)
				} else {
					o.Allocation = (1 - w.Allocation) / float64(len(c.Wars)-1)
				}
			}
		}
		if len(c.Wars) == 1 {
			w.Allocation = 1
		}
	}
	return nil
}

// applyLosses destroys a share of the Polish army.
func (c *Campaign) applyLosses(frac float64) {
	frac = clamp(frac, 0, 0.9)
	m := &c.Military
	for id := range m.Units {
		m.Units[id] *= 1 - frac*landLossWeight(id)
	}
	m.Reserves *= 1 - frac*0.8
	m.Stockpile *= 1 - frac
}

// warTick resolves the month as four weekly combat rounds.
func (c *Campaign) warTick() {
	if len(c.Wars) == 0 {
		return
	}
	rng := c.rng()
	c.warBegin()
	for week := 0; week < 4 && len(c.Wars) > 0 && !c.GameOver; week++ {
		c.warWeek(rng, week)
	}
	c.warEnd(rng)
}

// warBegin opens a month of war.
func (c *Campaign) warBegin() {
	c.fixArmyLocations()
	for _, w := range c.Wars {
		w.MonthLost, w.MonthTaken, w.MonthFreed = nil, nil, nil
	}
	for _, a := range c.Armies {
		a.Report = ""
	}
}

// warWeek fights one week on every front.
func (c *Campaign) warWeek(rng *rand.Rand, week int) {
	// Partition: the Soviet Union stabs Poland in the back.
	// Stalin waits for the collapse (17 September 1939: Warsaw surrounded,
	// the army broken). A Poland that holds its border in the first weeks
	// is not worth a war with its allies; he still takes his share if it
	// breaks while it fights Germany.
	if g := c.war("GER"); g != nil && c.polish() && c.Flags[FlagPartitionPact] && !c.AtWar("SOV") && g.Weeks >= 2 && c.controller("SOV") == "SOV" {
		cap := c.regionByName(nationPacks[c.me()].Capital)
		occ := c.occupiedShare()
		capLost := len(c.Regions) == 0 || cap > 0 && c.regionController(cap) != c.me()
		switch {
		case g.Weeks <= 10 && occ >= 0.05, occ >= 0.25 || capLost:
			c.logf("war", "The Red Army crosses the eastern border 'to protect the Ukrainian and Belarusian population'.")
			w := c.startWar("SOV", false)
			w.MonthLost, w.MonthTaken, w.MonthFreed = nil, nil, nil
		case g.Weeks > 10 && !c.Flags["stalin_waits"]:
			c.Flags["stalin_waits"] = true
			c.logf("diplomacy", "Poland has not collapsed. Moscow waits: the Red Army stays on the border — for now.")
		}
	}
	if len(c.Regions) > 0 {
		c.regionalWeek(rng, week)
	} else {
		power := c.warPower()
		for _, w := range append([]*War(nil), c.Wars...) {
			c.combatWeek(w, power, rng.Float64(), rng.Float64())
		}
	}
	c.checkCapitulation()
}

// warEnd closes the month: the wars without a front, the monthly report.
func (c *Campaign) warEnd(rng *rand.Rand) {
	for _, w := range append([]*War(nil), c.Wars...) {
		if !c.GameOver {
			c.distantMonth(w, rng)
		}
	}
	c.Military.Power = c.militaryPower()
	c.Player().MilitaryStock = c.Military.Power
	c.fixArmyLocations()
	for _, w := range c.Wars {
		msg := fmt.Sprintf("%s, week %d: %s", w.Name, w.Weeks, w.Report)
		if len(w.MonthLost) > 0 {
			msg += ". Lost: " + strings.Join(w.MonthLost, ", ")
		}
		if len(w.MonthTaken) > 0 {
			msg += ". Taken: " + strings.Join(w.MonthTaken, ", ")
		}
		if len(w.MonthFreed) > 0 {
			msg += ". Liberated: " + strings.Join(w.MonthFreed, ", ")
		}
		c.logf("war", "%s.", msg)
	}
}

func (c *Campaign) combatWeek(w *War, power, r1, r2 float64) {
	e := c.Nations[w.Enemy]
	w.Weeks++
	ours, theirs := c.frontRegions(w.Enemy)

	// Defensive multipliers of the Polish line.
	def, fort := 1.0, 0.0
	if len(ours) > 0 {
		def = 0
		for _, r := range ours {
			def += c.Regions[r].Defence
			fort += float64(c.fortLevel(r))
		}
		def /= float64(len(ours))
		fort /= float64(len(ours))
	}
	pol := power*c.landAllocation(w) + c.alliedFrontSupport(w)
	enemy := e.MilitaryStock * c.enemyCommitment(w)
	// Mechanised enemies break through faster; the 1939 Wehrmacht had a doctrine edge.
	enemyEdge := 1.0
	if w.Enemy == "GER" && c.Flags[FlagNazi] {
		enemyEdge = 1.15
	}
	polEff := pol
	switch w.Posture {
	case "defend":
		polEff *= 1.3 * def * (1 + fortStep*fort)
	case "delay":
		polEff *= 1.0 * def
	case "attack":
		polEff *= 0.9
	}
	enemyEff := enemy * enemyEdge
	ratio := enemyEff / math.Max(polEff, 1)
	w.PolFront, w.EnemyFront = polEff, enemyEff

	// Casualties.
	noise1, noise2 := 0.8+0.4*r1, 0.8+0.4*r2
	polLoss := enemyEff * 0.012 * noise1
	enemyLoss := polEff * 0.010 * noise2
	switch w.Posture {
	case "delay":
		polLoss *= 0.6
		enemyLoss *= 0.7
	case "attack":
		polLoss *= 1.3
		enemyLoss *= 1.2
	}
	// Allies fighting on their own fronts bleed the enemy too.
	for _, a := range w.Allies {
		if !c.profile(a).Neighbour || a == "GER" || a == "SOV" {
			enemyLoss += c.Nations[a].MilitaryStock * c.reliability(a) * 0.004 * noise2
		}
	}
	if power > 0 {
		c.applyLosses(polLoss / power)
	}
	w.PolLoss += polLoss
	w.EnemyLoss += math.Min(enemyLoss, e.MilitaryStock*0.5)
	e.MilitaryStock = math.Max(0, e.MilitaryStock-enemyLoss)
	c.Player().Stability = clamp(c.Player().Stability-0.4*polLoss/math.Max(w.PolStart, 1)*100, 0, 100)

	// Movement of the front.
	report := fmt.Sprintf("our front %.0f vs enemy %.0f (%.1f×)", polEff, enemyEff, ratio)
	if ratio > 1.15 && len(ours) > 0 {
		take := 0
		p := math.Min(0.9, (ratio-1)*0.35)
		if w.Posture == "delay" {
			p = math.Min(0.98, p+0.2) // giving ground on purpose
		}
		if r1 < p {
			take = 1
			if ratio > 3.5 && r2 < 0.5 {
				take = 2 // armoured breakthrough
			}
		}
		// The enemy drives where it already presses from several sides,
		// through the weakest defences.
		key := func(r int) float64 {
			n := 0.0
			for _, nb := range c.Regions[r].Neighbours {
				if c.regionController(nb) == w.Enemy {
					n++
				}
			}
			return n - 2*c.regionStrength(r)
		}
		sort.Slice(ours, func(i, j int) bool { return key(ours[i]) > key(ours[j]) })
		for i := 0; i < take && i < len(ours); i++ {
			c.setRegionController(ours[i], w.Enemy)
			w.MonthLost = append(w.MonthLost, c.Regions[ours[i]].Name)
		}
	} else if theirs = c.reachable(theirs); w.Posture == "attack" && ratio < 0.9 && len(theirs) > 0 {
		if r2 < math.Min(0.9, (1/ratio-1)*0.6) {
			sort.Slice(theirs, func(i, j int) bool {
				return c.Regions[theirs[i]].Value/c.heldDefence(theirs[i]) > c.Regions[theirs[j]].Value/c.heldDefence(theirs[j])
			})
			c.setRegionController(theirs[0], c.me())
			w.MonthTaken = append(w.MonthTaken, c.Regions[theirs[0]].Name)
		}
	} else if ratio < 0.9 && w.Posture != "delay" {
		// Counter-attack retakes Polish land held by the enemy.
		for r, o := range c.RegionControl {
			if o == w.Enemy && c.Regions[r].Owner == c.me() && c.adjacentToPolish(r) && r2 < 0.4 {
				delete(c.RegionControl, r)
				w.MonthFreed = append(w.MonthFreed, c.Regions[r].Name)
				break
			}
		}
	}
	w.Report = report

	// Enemy exhaustion: offers peace when it is losing badly.
	if !c.hasPendingPeace(w.Enemy) {
		held := 0.0
		for r, o := range c.RegionControl {
			if o == c.me() && c.Regions[r].Owner == w.Enemy && !c.Annexed[r] {
				held += c.Regions[r].Value
			}
		}
		switch {
		case held > 0.08 || e.MilitaryStock < w.EnemyStart*0.3:
			c.offerPeace(w, "annex")
		case e.MilitaryStock < w.EnemyStart*0.5 || (w.Weeks > 26 && ratio < 0.9):
			c.offerPeace(w, "white")
		}
	}
}

func (c *Campaign) regionStrength(r int) float64 {
	s := c.Regions[r].Defence
	if p := c.Province(r); p != nil {
		s += 0.15 * float64(c.fortLevel(r))
		if p.Name == c.pack().Capital {
			s += 0.5
		}
	}
	return s
}

func (c *Campaign) adjacentToPolish(r int) bool {
	for _, nb := range c.Regions[r].Neighbours {
		if c.regionController(nb) == c.me() {
			return true
		}
	}
	return false
}

func (c *Campaign) setRegionController(r int, who string) {
	if c.RegionControl == nil {
		c.RegionControl = map[int]string{}
	}
	if c.Regions[r].Owner == who && c.controller(who) == who {
		delete(c.RegionControl, r)
	} else {
		c.RegionControl[r] = who
	}
}

// checkCapitulation ends the game when Poland collapses.
func (c *Campaign) checkCapitulation() {
	if len(c.Wars) == 0 {
		return
	}
	occupied := c.occupiedShare()
	warsaw := false
	for _, p := range c.Provinces {
		if p.Name == c.pack().Capital && c.regionController(p.Region) != c.me() {
			warsaw = true
		}
	}
	power := c.militaryPower()
	start := 0.0
	for _, w := range c.Wars {
		start = math.Max(start, w.PolStart)
	}
	if occupied > 0.7 || (warsaw && occupied > 0.5 && power < start*0.3) || (len(c.Provinces) == 0 && power < start*0.15) {
		if c.me() == "JPN" && c.AtWar("USA") && !c.Flags[FlagJapanDefeated] {
			c.japanSurrenders() // as in 1945: occupied, but Japan goes on
			return
		}
		names := []string{}
		for _, w := range c.Wars {
			names = append(names, c.Nations[w.Enemy].Name)
		}
		c.GameOver = true
		c.GameOverReason = fmt.Sprintf("%s was conquered by %s in %s.", c.playerName(), strings.Join(names, " and "), c.Date)
		c.logf("war", "%s capitulates. %s", c.playerName(), c.GameOverReason)
	}
}

// --- Peace ------------------------------------------------------------------

func (c *Campaign) hasPendingPeace(enemy string) bool {
	for _, pe := range c.PendingEvents {
		if pe.ID == "peace:"+enemy {
			return true
		}
	}
	return false
}

// peaceTerms: white (status quo ante), uti_possidetis (each keeps what it holds).
func (c *Campaign) offerPeace(w *War, terms string) {
	e := c.Nations[w.Enemy]
	text := fmt.Sprintf("%s offers a white peace: all occupied land is returned.", e.Name)
	switch terms {
	case "uti_possidetis":
		text = fmt.Sprintf("%s offers peace on the present front line: each side keeps what it holds.", e.Name)
	case "annex":
		text = fmt.Sprintf("%s is beaten and sues for peace: Poland keeps the land it has taken and gets back what it lost.", e.Name)
		if !c.polish() && e.MilitaryStock > w.EnemyStart*0.5 {
			text = fmt.Sprintf("%s is losing and sues for peace: Poland keeps the land it has taken and gets back what it lost.", e.Name)
		}
	case "indemnity":
		text = fmt.Sprintf("%s dictates peace: all occupied land is returned and Poland pays an indemnity of %.0f mln zł.", e.Name, c.indemnity(w))
	case "reparations":
		text = fmt.Sprintf("%s gives up: all occupied land is returned and it pays Poland reparations of %.0f mln zł.", e.Name, c.reparations(w))
	}
	c.PendingEvents = append(c.PendingEvents, PendingEvent{
		ID: "peace:" + w.Enemy, Title: "Peace offer from " + e.Name, Date: c.Date.String(), Text: c.localise(text),
		Choices: []EventChoice{{Label: "Accept", Effect: terms}, {Label: "Fight on", Effect: ""}},
	})
	if still := c.alliesStillFighting(w); len(still) > 0 {
		pe := &c.PendingEvents[len(c.PendingEvents)-1]
		pe.Text += fmt.Sprintf(" A separate peace would abandon %s, still at war with %s: the alliance would not survive it.",
			strings.Join(still, " and "), e.Name)
	}
}

func (c *Campaign) resolvePeaceEvent(id string, choice int) error {
	enemy := strings.TrimPrefix(id, "peace:")
	for i, pe := range c.PendingEvents {
		if pe.ID != id {
			continue
		}
		c.PendingEvents = append(c.PendingEvents[:i], c.PendingEvents[i+1:]...)
		if choice == 0 {
			if w := c.war(enemy); w != nil {
				c.makePeace(w, pe.Choices[0].Effect)
			}
		}
		return nil
	}
	return ErrUnknownEvent
}

// warScore is positive when Poland is winning the war with w.Enemy.
func (c *Campaign) warScore(w *War) float64 {
	e := c.Nations[w.Enemy]
	s := 0.0
	for r, o := range c.RegionControl {
		reg := c.Regions[r]
		if c.Annexed[r] {
			continue
		}
		if o == c.me() && reg.Owner == w.Enemy {
			s += 100 * reg.Value
		}
		if o == w.Enemy && reg.Owner == c.me() {
			s -= 8
		}
	}
	if w.Distant {
		return w.Pressure
	}
	s += 60 * (w.EnemyLoss/math.Max(w.EnemyStart, 1) - w.PolLoss/math.Max(w.PolStart, 1))
	if w.Weeks > 0 {
		s += 20 * clamp(1-w.EnemyFront/math.Max(w.PolFront, 1), -2, 1)
	}
	_ = e
	return s
}

// ProposePeace asks the enemy for peace on the given terms.
func (c *Campaign) ProposePeace(enemy, terms string) (*DiplomacyResult, error) {
	w := c.war(enemy)
	if w == nil {
		return nil, &ActionError{"Not at war with that nation."}
	}
	score := c.warScore(w)
	need, ok := map[string]float64{"white": 5, "uti_possidetis": -15, "annex": 35, "indemnity": -30, "reparations": 45}[terms]
	if w.Distant {
		// No land changes hands; money does.
		need, ok = map[string]float64{"white": 5, "indemnity": math.Inf(-1), "reparations": 30}[terms]
	}
	if !ok {
		return nil, &ActionError{"Unknown peace terms."}
	}
	if w.Weeks < 2 {
		return &DiplomacyResult{Message: "The war has only just begun; no one is ready to talk."}, nil
	}
	if score < need {
		return &DiplomacyResult{Message: fmt.Sprintf("%s refuses (war score %.0f, needs %.0f).", c.Nations[enemy].Name, score, need)}, nil
	}
	c.makePeace(w, terms)
	return &DiplomacyResult{Accepted: true, Message: "Peace signed."}, nil
}

// makePeace ends a war. Terms: white, uti_possidetis, annex (Poland keeps
// what it took and gets back what it lost).
func (c *Campaign) makePeace(w *War, terms string) {
	e := c.Nations[w.Enemy]
	p := c.Player()
	gained, ceded, returned := []string{}, []string{}, []string{}
	for r, o := range c.RegionControl {
		reg := c.Regions[r]
		if c.Annexed[r] {
			continue // settled by an earlier treaty
		}
		switch {
		case o == w.Enemy && reg.Owner == c.me():
			if terms == "uti_possidetis" { // indemnity and reparations return land like a white peace
				ceded = append(ceded, reg.Name)
				c.cedeProvince(r, w.Enemy)
			} else {
				delete(c.RegionControl, r)
			}
		case o == c.me() && reg.Owner == w.Enemy:
			if terms != "annex" && terms != "uti_possidetis" || !c.annexable(r) {
				delete(c.RegionControl, r)
				if terms == "annex" || terms == "uti_possidetis" {
					returned = append(returned, reg.Name)
				}
			} else {
				gained = append(gained, reg.Name)
			}
		}
	}
	money := ""
	switch terms {
	case "indemnity":
		amt := c.indemnity(w)
		p.Treasury -= amt // what the treasury lacks is printed
		money = fmt.Sprintf(". %s pays an indemnity of %.0f mln zł", c.playerName(), amt)
		p.Stability -= 8
	case "reparations":
		amt := c.reparations(w)
		p.Treasury += amt
		e.GDP -= amt
		money = fmt.Sprintf(". %s pays %.0f mln zł in reparations", e.Name, amt)
	}
	sort.Strings(gained)
	for _, n := range gained {
		c.annexRegion(c.regionByName(n))
	}
	sort.Strings(returned)
	if !c.polish() && terms != "indemnity" {
		c.jointArmistice(w)
	}
	for _, name := range c.alliesStillFighting(w) {
		for _, a := range w.Allies {
			if c.Nations[a].Name == name {
				if t := c.treaty(c.me(), a, TreatyAlliance); t != nil {
					c.removeTreaty(t)
				}
				c.changeRelations(a, -40, -30)
				c.logf("diplomacy", "%s will not forgive the separate peace: the alliance is over.", name)
			}
		}
	}
	c.removeWar(w)
	c.Tension[w.Enemy] = 0
	if c.Truce == nil {
		c.Truce = map[string]int{}
	}
	c.Truce[w.Enemy] = c.Turn + truceMonths
	c.changeRelations(w.Enemy, 30, 10)
	if w.Enemy == "POL" && (terms == "annex" || terms == "uti_possidetis") {
		c.partitionPoland()
	}
	if c.Free && len(gained) > 0 {
		c.checkTotalConquest(w.Enemy)
	}
	msg := fmt.Sprintf("Peace with %s", e.Name)
	if len(gained) > 0 {
		msg += ". " + c.playerName() + " gains " + strings.Join(gained, ", ")
		p.Stability += 10
	}
	if len(ceded) > 0 {
		msg += ". " + c.playerName() + " cedes " + strings.Join(ceded, ", ")
		p.Stability -= 15
	}
	if len(returned) > 0 {
		verb := " go back"
		if len(returned) == 1 {
			verb = " goes back"
		}
		msg += ". Too far from " + c.playerName() + " to hold, " + strings.Join(returned, ", ") + verb
	}
	p.Stability = clamp(p.Stability+5, 0, 100)
	c.logf("war", "%s%s.", msg, money)
}

func (c *Campaign) removeWar(w *War) {
	for i, x := range c.Wars {
		if x == w {
			c.Wars = append(c.Wars[:i], c.Wars[i+1:]...)
			break
		}
	}
	if len(c.Wars) > 0 {
		c.normaliseAllocations()
	}
}

// cedeProvince permanently hands a Polish province to another nation.
func (c *Campaign) cedeProvince(r int, to string) {
	c.RegionControl[r] = to
	c.markAnnexed(r)
	p := c.Province(r)
	if p == nil {
		return
	}
	pl := c.Player()
	share := p.Population / math.Max(c.totalPopulation(), 1)
	pl.Population *= 1 - share
	pl.Capital *= 1 - (share+p.Industry)/2
	p.Ceded = true
}

// annexRegion makes an occupied foreign region Polish.
func (c *Campaign) annexRegion(r int) {
	reg := c.Regions[r]
	e := c.Nations[reg.Owner]
	c.RegionControl[r] = c.me()
	if c.Annexed[r] {
		return
	}
	c.markAnnexed(r)
	if e == nil {
		return
	}
	pl := c.Player()
	pop := e.Population * reg.Value * 0.6 // many flee or are expelled
	pl.Population += pop
	pl.Capital += e.GDP * reg.Value * 1.5
	e.Population -= pop
	e.BaseGDP *= 1 - reg.Value
	e.GDP *= 1 - reg.Value
	// New citizens are not loyal at first.
	pl.Integration = math.Max(0.5, pl.Integration-pop/pl.Population*0.5)
}

// --- Ultimatums -------------------------------------------------------------

// claims lists the Polish provinces a power demands in an ultimatum.
var claims = map[string][]string{
	"GER": {"Pomeranian Voivodeship"},
	"SOV": {"Wilno Land", "Nowogródek Voivodeship", "Polesie Voivodeship", "Wołyń Voivodeship"},
	"LTU": {"Wilno Land"},
}

// checkUltimatums: a power at full war readiness either gets what it wants or attacks.
func (c *Campaign) checkUltimatums() {
	for _, id := range c.pack().Threats {
		if len(c.pack().Claims[id]) == 0 && c.polish() {
			continue
		}
		if c.Tension[id] < 100 || c.AtWar(id) || c.hasPendingPeace(id) || c.inTruce(id) {
			continue
		}
		pending := false
		for _, pe := range c.PendingEvents {
			if pe.ID == "ultimatum:"+id {
				pending = true
			}
		}
		if pending {
			continue
		}
		e := c.Nations[id]
		var names []string
		for _, n := range c.pack().Claims[id] {
			for _, p := range c.Provinces {
				if p.Name == n && c.regionController(p.Region) == c.me() {
					names = append(names, n)
				}
			}
		}
		text := fmt.Sprintf("%s demands immediate cession of %s. Refusal means war.", e.Name, strings.Join(names, ", "))
		if len(names) == 0 || len(c.Provinces) == 0 {
			text = fmt.Sprintf("%s demands that Poland submit to its will. Refusal means war.", e.Name)
		}
		if id == "GER" {
			text = "Germany demands Danzig and the Pomeranian corridor. " + text
		}
		c.PendingEvents = append(c.PendingEvents, PendingEvent{
			ID: "ultimatum:" + id, Title: "Ultimatum from " + e.Name, Date: c.Date.String(), Text: c.localise(text),
			Choices: []EventChoice{
				{Label: "Refuse — we will fight", Effect: "War"},
				{Label: "Give in", Effect: "Cede the provinces; stability −20. The demands may not end here."},
			},
		})
		c.logf("war", "Ultimatum from %s.", e.Name)
	}
}

func (c *Campaign) resolveUltimatum(id string, choice int) error {
	enemy := strings.TrimPrefix(id, "ultimatum:")
	for i, pe := range c.PendingEvents {
		if pe.ID != id {
			continue
		}
		c.PendingEvents = append(c.PendingEvents[:i], c.PendingEvents[i+1:]...)
		if choice == 0 {
			c.startWar(enemy, false)
			return nil
		}
		for _, n := range c.pack().Claims[enemy] {
			for _, p := range c.Provinces {
				if p.Name == n && c.regionController(p.Region) == c.me() {
					c.cedeProvince(p.Region, enemy)
				}
			}
		}
		if enemy == "GER" {
			c.Control["DAN"] = "GER"
		}
		c.Tension[enemy] = 0
		c.changeRelations(enemy, 30, 15)
		c.Player().Stability = clamp(c.Player().Stability-20, 0, 100)
		c.Politics.Legitimacy -= 10
		c.logf("war", "Poland gives in to %s's ultimatum.", c.Nations[enemy].Name)
		return nil
	}
	return ErrUnknownEvent
}

// FrontView is the UI summary of a war.
type FrontView struct {
	*War
	EnemyName  string   `json:"enemy_name"`
	Score      float64  `json:"score"`
	Commitment float64  `json:"commitment"`
	Ours       []int    `json:"ours"`
	Theirs     []int    `json:"theirs"`
	Occupied   []string `json:"occupied"`
	Taken      []string `json:"taken"`
	// Intelligence on enemy concentrations (estimates).
	EnemyForces []ForceEstimate `json:"enemy_forces"`
	NukeTargets []NukeTarget    `json:"nuke_targets"`
}

// Fronts summarises all wars.
func (c *Campaign) Fronts() []FrontView {
	out := []FrontView{}
	for _, w := range c.Wars {
		if w.forces == nil && len(c.Regions) > 0 {
			def, _ := c.regionDefence() // e.g. after loading a save
			c.deployEnemy(w, def, c.rng(), false)
		}
		ours, theirs := c.frontRegions(w.Enemy)
		f := FrontView{War: w, EnemyName: c.Nations[w.Enemy].Name, Score: c.warScore(w), Commitment: c.enemyCommitment(w),
			Ours: ours, Theirs: theirs, Occupied: []string{}, Taken: []string{}, EnemyForces: c.enemyEstimates(w), NukeTargets: c.nukeTargets(w)}
		for r, o := range c.RegionControl {
			if o == w.Enemy && c.Regions[r].Owner == c.me() {
				f.Occupied = append(f.Occupied, c.Regions[r].Name)
			}
			if o == c.me() && c.Regions[r].Owner == w.Enemy {
				f.Taken = append(f.Taken, c.Regions[r].Name)
			}
		}
		sort.Strings(f.Occupied)
		sort.Strings(f.Taken)
		if f.Ours == nil {
			f.Ours = []int{}
		}
		if f.Theirs == nil {
			f.Theirs = []int{}
		}
		out = append(out, f)
	}
	return out
}

// alliesStillFighting: Polish allies at war with w's enemy on their own.
func (c *Campaign) alliesStillFighting(w *War) []string {
	var out []string
	for _, a := range w.Allies {
		if c.controller(a) == a && c.aiWarBetween(w.Enemy, a) != nil && c.allied(c.me(), a) {
			out = append(out, c.Nations[a].Name)
		}
	}
	return out
}

// joinWestAgainstGermany: Poland honours its alliance and attacks Germany
// while it is at war in the west.
func (c *Campaign) joinWestAgainstGermany() {
	aw := c.aiWarBetween("GER", "FRA")
	w := c.startWar("GER", true)
	w.Aggressor = false // a war of alliance, not of conquest: the guarantees hold
	if aw != nil {
		for _, a := range aw.SideB {
			if a != c.me() && c.controller(a) == a && !contains(w.Allies, a) {
				w.Allies = append(w.Allies, a)
			}
		}
	}
	c.Flags[FlagFoughtGermany] = true
	c.Player().Stability = clamp(c.Player().Stability+5, 0, 100)
	c.changeRelations("FRA", 15, 10)
	c.changeRelations("GBR", 15, 10)
	c.logf("war", "WAR: Poland honours its alliance with France and attacks Germany.")
}

// acceptReckoning: Poland, Germany's defeated ally, submits to the victors.
func (c *Campaign) acceptReckoning() {
	var back []string
	for _, r := range sortedIntKeys(c.Annexed) {
		if c.Regions[r].Owner == "SOV" && c.regionController(r) == c.me() {
			c.returnRegion(r)
			back = append(back, c.Regions[r].Name)
		}
	}
	m := &c.Military
	for id := range m.Units {
		m.Units[id] *= 2.0 / 3
	}
	m.Reserves *= 2.0 / 3
	c.normaliseArmies()
	p := c.Player()
	p.Treasury -= clamp(0.03*p.GDP, 0, math.Max(p.Treasury, 0))
	c.Tension["SOV"] = 0 // the settlement is guaranteed by the victors
	c.changeRelations("SOV", 20, 10)
	for _, id := range []string{"FRA", "GBR", "USA"} {
		c.changeRelations(id, 15, 10)
	}
	msg := "Poland accepts the victors' terms: its army is cut by a third and it pays reparations"
	if len(back) > 0 {
		msg += "; " + strings.Join(back, ", ") + " return to the Soviet Union"
	}
	c.logf("diplomacy", "%s.", msg)
}

// returnRegion hands an annexed region back to its 1921 owner.
func (c *Campaign) returnRegion(r int) {
	reg := c.Regions[r]
	delete(c.RegionControl, r)
	delete(c.Annexed, r)
	pl, e := c.Player(), c.Nations[reg.Owner]
	if e == nil {
		return
	}
	share := math.Min(0.3, e.Population*reg.Value*0.6/math.Max(pl.Population, 1))
	e.Population += pl.Population * share
	pl.Population *= 1 - share
	pl.Capital *= 1 - share
	e.BaseGDP /= math.Max(1-reg.Value, 0.5)
	e.GDP /= math.Max(1-reg.Value, 0.5)
}

// annexable: a treaty can make Polish only land bordering Poland as it
// stood before the war (1921 territory or earlier annexations).
func (c *Campaign) annexable(r int) bool {
	if c.Free {
		return true // free history: what is held at the peace is kept
	}
	if !c.polish() {
		return c.heldFromHome(r) // the front line, if it is joined to home
	}
	for _, nb := range c.Regions[r].Neighbours {
		if c.Regions[nb].Owner == c.me() || c.Annexed[nb] && c.regionController(nb) == c.me() {
			return true
		}
	}
	return false
}

func (c *Campaign) markAnnexed(r int) {
	if c.Annexed == nil {
		c.Annexed = map[int]bool{}
	}
	c.Annexed[r] = true
}

// reachable keeps the enemy regions Poland can realistically conquer and
// hold: those bordering Polish land (as of 1921 or annexed by treaty).
func (c *Campaign) reachable(regions []int) []int {
	var out []int
	for _, r := range regions {
		for _, nb := range c.Regions[r].Neighbours {
			reg := c.Regions[nb]
			if (reg.Owner == c.me() || c.Annexed[nb]) && c.regionController(nb) == c.me() {
				out = append(out, r)
				break
			}
		}
	}
	return out
}
