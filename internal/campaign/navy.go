package campaign

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"

	"civilization/internal/worldmap"
)

// The navy: the seas are divided into zones; Polish ships sail in fleets the
// player commands (hold a zone, move, raid shipping, bombard a coast), enemy
// navies are spread over their home waters, and a fleet that wins a zone
// gives Poland control of it: sea lanes for imports, supply for troops
// landed on a foreign coast, and the landings themselves. Airborne brigades
// land from the air.

// SeaZone is a part of the world ocean.
type SeaZone struct {
	ID   string   `json:"id"`
	Name string   `json:"name"`
	Lon  float64  `json:"lon"`
	Lat  float64  `json:"lat"`
	X    float64  `json:"x"` // tile coordinates of the label (and of fleets there)
	Y    float64  `json:"y"`
	Adj  []string `json:"adj"`
}

var seaZones = []SeaZone{
	{ID: "baltic_s", Name: "South Baltic", Lon: 17.5, Lat: 56.1, Adj: []string{"baltic_n", "straits"}},
	{ID: "baltic_n", Name: "North Baltic", Lon: 20.5, Lat: 58.8, Adj: []string{"baltic_s"}},
	{ID: "straits", Name: "Danish Straits", Lon: 11.3, Lat: 56.8, Adj: []string{"baltic_s", "north_sea"}},
	{ID: "north_sea", Name: "North Sea", Lon: 3, Lat: 56, Adj: []string{"straits", "channel", "norwegian", "atlantic_n"}},
	{ID: "channel", Name: "English Channel", Lon: -2.5, Lat: 50, Adj: []string{"north_sea", "biscay", "atlantic_n"}},
	{ID: "norwegian", Name: "Norwegian Sea", Lon: 3, Lat: 66, Adj: []string{"north_sea", "barents", "atlantic_n"}},
	{ID: "barents", Name: "Barents Sea", Lon: 40, Lat: 73, Adj: []string{"norwegian"}},
	{ID: "biscay", Name: "Bay of Biscay", Lon: -6, Lat: 45.5, Adj: []string{"channel", "atlantic_n", "w_med", "atlantic_s"}},
	{ID: "atlantic_n", Name: "North Atlantic", Lon: -30, Lat: 48, Adj: []string{"north_sea", "channel", "norwegian", "biscay", "atlantic_w", "atlantic_s"}},
	{ID: "atlantic_w", Name: "Western Atlantic", Lon: -68, Lat: 36, Adj: []string{"atlantic_n", "caribbean", "atlantic_s"}},
	{ID: "caribbean", Name: "Caribbean", Lon: -75, Lat: 16, Adj: []string{"atlantic_w", "atlantic_s", "pacific_e"}},
	{ID: "atlantic_s", Name: "South Atlantic", Lon: -20, Lat: -10, Adj: []string{"atlantic_n", "atlantic_w", "biscay", "caribbean", "indian"}},
	{ID: "w_med", Name: "Western Mediterranean", Lon: 5, Lat: 39.5, Adj: []string{"biscay", "c_med"}},
	{ID: "c_med", Name: "Central Mediterranean", Lon: 18, Lat: 35, Adj: []string{"w_med", "adriatic", "e_med"}},
	{ID: "adriatic", Name: "Adriatic", Lon: 15.5, Lat: 43, Adj: []string{"c_med"}},
	{ID: "e_med", Name: "Eastern Mediterranean", Lon: 28, Lat: 34, Adj: []string{"c_med", "black", "indian"}},
	{ID: "black", Name: "Black Sea", Lon: 34, Lat: 43.5, Adj: []string{"e_med"}},
	{ID: "indian", Name: "Indian Ocean", Lon: 70, Lat: 5, Adj: []string{"e_med", "atlantic_s", "s_china", "java"}},
	{ID: "s_china", Name: "South China Sea", Lon: 114, Lat: 12, Adj: []string{"indian", "pacific_w", "e_china", "java"}},
	{ID: "pacific_w", Name: "Philippine Sea", Lon: 141, Lat: 27, Adj: []string{"s_china", "pacific_n", "e_china", "japan_sea", "c_pacific", "s_pacific"}},
	{ID: "pacific_n", Name: "North Pacific", Lon: 175, Lat: 42, Adj: []string{"pacific_w", "pacific_e", "hawaii", "c_pacific"}},
	{ID: "pacific_e", Name: "Eastern Pacific", Lon: -135, Lat: 25, Adj: []string{"pacific_n", "caribbean", "hawaii"}},
	// The Pacific of the island war (after the older zones, which keep their order).
	{ID: "japan_sea", Name: "Sea of Japan", Lon: 135, Lat: 41.5, Adj: []string{"pacific_w", "e_china"}},
	{ID: "e_china", Name: "East China Sea", Lon: 125, Lat: 29, Adj: []string{"japan_sea", "pacific_w", "s_china"}},
	{ID: "java", Name: "Java Sea", Lon: 112, Lat: -5, Adj: []string{"s_china", "indian", "s_pacific"}},
	{ID: "s_pacific", Name: "Coral Sea", Lon: 155, Lat: -12, Adj: []string{"java", "pacific_w", "c_pacific"}},
	{ID: "c_pacific", Name: "Central Pacific", Lon: 172, Lat: 8, Adj: []string{"pacific_w", "s_pacific", "pacific_n", "hawaii"}},
	{ID: "hawaii", Name: "Hawaiian Waters", Lon: -157, Lat: 21, Adj: []string{"c_pacific", "pacific_n", "pacific_e"}},
}

var seaZoneIdx = func() map[string]int {
	m := map[string]int{}
	for i, z := range seaZones {
		m[z.ID] = i
	}
	return m
}()

func zoneName(id string) string {
	if i, ok := seaZoneIdx[id]; ok {
		return seaZones[i].Name
	}
	return id
}

// navalShare: the part of a nation's forces at sea.
func navalShare(id string) float64 {
	switch id {
	case "GBR":
		return 0.3
	case "JPN":
		return 0.25
	case "USA":
		return 0.22
	case "NLD":
		return 0.15
	case "FRA", "ITA", "SWE":
		return 0.12
	case "ESP", "NOR", "DNK":
		return 0.1
	case "GER":
		return 0.08
	case "SOV":
		return 0.05
	case "CHN":
		return 0 // river gunboats: China has no navy to hold a sea
	}
	return 0.04
}

// navalBases: where a power keeps its fleets (shares by zone).
var navalBases = map[string]map[string]float64{
	"GER": {"north_sea": 0.6, "baltic_s": 0.4},
	"SOV": {"baltic_n": 0.45, "black": 0.4, "japan_sea": 0.15},
	"GBR": {"north_sea": 0.35, "channel": 0.15, "atlantic_n": 0.15, "w_med": 0.1, "e_med": 0.1, "indian": 0.1, "s_china": 0.05},
	"USA": {"atlantic_w": 0.5, "pacific_e": 0.1, "hawaii": 0.25, "s_china": 0.05, "c_pacific": 0.05, "s_pacific": 0.05},
	"FRA": {"channel": 0.2, "biscay": 0.2, "w_med": 0.6},
	"ITA": {"c_med": 0.5, "w_med": 0.25, "adriatic": 0.25},
	"JPN": {"pacific_w": 0.4, "e_china": 0.2, "japan_sea": 0.15, "c_pacific": 0.1, "s_china": 0.15},
	"NLD": {"java": 1},
	"SWE": {"baltic_n": 0.6, "baltic_s": 0.4},
}

// assignZones finds the sea zones each coastal region touches.
func (c *Campaign) assignZones(m *worldmap.Map) {
	if m == nil || len(c.Regions) != len(m.Regions) {
		return
	}
	for i := range seaZones {
		seaZones[i].X, seaZones[i].Y = m.TileXY(seaZones[i].Lon, seaZones[i].Lat)
	}
	zoneOf := func(x, y int) string {
		lon := m.Lon0 + (float64(x)+0.5)*m.DLon
		lat := m.Lat0 - (float64(y)+0.5)*m.DLat
		best, bd := "", math.Inf(1)
		for _, z := range seaZones {
			dl := math.Mod(math.Abs(lon-z.Lon), 360)
			if dl > 180 {
				dl = 360 - dl
			}
			dx := dl * math.Cos((lat+z.Lat)/2*math.Pi/180)
			d := dx*dx + (lat-z.Lat)*(lat-z.Lat)
			if d < bd {
				best, bd = z.ID, d
			}
		}
		return best
	}
	counts := make([]map[string]int, len(c.Regions))
	for y := 0; y < m.Height; y++ {
		for x := 0; x < m.Width; x++ {
			k := y*m.Width + x
			r := int(m.Region[k])
			if r == 0 || !m.Regions[r].Coastal {
				continue
			}
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				nx, ny := (x+d[0]+m.Width)%m.Width, y+d[1]
				if ny < 0 || ny >= m.Height {
					continue
				}
				if j := ny*m.Width + nx; m.Terrain[j] == worldmap.Ocean && m.Region[j] == 0 {
					if counts[r] == nil {
						counts[r] = map[string]int{}
					}
					counts[r][zoneOf(nx, ny)]++
				}
			}
		}
	}
	for r := range c.Regions {
		c.Regions[r].Zones = nil
		total := 0
		for _, n := range counts[r] {
			total += n
		}
		for _, z := range sortedKeys(counts[r]) {
			if n := counts[r][z]; n >= 3 || float64(n) >= 0.25*float64(total) {
				c.Regions[r].Zones = append(c.Regions[r].Zones, z)
			}
		}
	}
}

// --- fleets ------------------------------------------------------------------

// Fleet orders.
const (
	FleetHold    = "hold"
	FleetMove    = "move"
	FleetRaid    = "raid"
	FleetBombard = "bombard"
)

// FleetOrders describes the orders for the UI.
var FleetOrders = map[string]string{
	FleetHold:    "Hold the zone: fight any enemy fleet there and keep the sea for Polish shipping, supply and landings.",
	FleetMove:    "Sail to another zone (three zones a month).",
	FleetRaid:    "Raid enemy shipping in the zone: submarines sink cargo and avoid battle unless the enemy is overwhelming.",
	FleetBombard: "Bombard an enemy coastal province in the zone: supports landings and attacks there and wears down its defenders.",
	FleetStrike:  "Surprise strike: the carriers sail to a foreign fleet base in the zone and their aircraft attack the ships there, then turn for home. As the act that starts a war — or in the first month of a war we started — the ships are caught at anchor; later the enemy is on alert and it is a battle. Needs aircraft carriers.",
}

// Fleet is a group of warships under one command.
type Fleet struct {
	ID       string             `json:"id"`
	Name     string             `json:"name"`
	Zone     string             `json:"zone"`
	Ships    map[string]float64 `json:"ships"`
	Order    string             `json:"order"`
	Target   string             `json:"target,omitempty"` // zone to sail to
	Region   int                `json:"region,omitempty"` // province to bombard
	Victim   string             `json:"victim,omitempty"` // the navy a strike is sent against
	From     string             `json:"from,omitempty"`   // where a striking force returns to
	Report   string             `json:"report,omitempty"`
	Strength float64            `json:"strength"`
}

// SeaBattle is a naval engagement this month (shown on the map).
type SeaBattle struct {
	Zone    string  `json:"zone"`
	Name    string  `json:"name"`
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	Won     bool    `json:"won"`
	Text    string  `json:"text"`
	Landing int     `json:"landing,omitempty"` // region of a landing (sea or air)
	Kind    string  `json:"kind"`              // battle, landing, airdrop, raid
}

func isShip(id string) bool {
	ut := unitTypeByID[id]
	return ut != nil && ut.Branch == "navy"
}

// homePort: the Polish-held coastal province ships sail from, and its zone.
func (c *Campaign) homePort() (int, string) {
	if mb := c.mainBaseZone(); mb != "" {
		for _, p := range c.Provinces {
			if c.isPort(p) && containsStr(c.Regions[p.Region].Zones, mb) {
				return p.Region, mb
			}
		}
	}
	best, zone := 0, ""
	for _, p := range c.Provinces {
		r := p.Region
		if p.Ceded || c.regionController(r) != c.me() || r <= 0 || r >= len(c.Regions) || len(c.Regions[r].Zones) == 0 {
			continue
		}
		if best == 0 || p.Port && !c.provinceHasPort(best) {
			best, zone = r, c.Regions[r].Zones[0]
		}
	}
	if best == 0 {
		// Conquered coasts serve as ports too.
		for _, r := range c.polishRegions() {
			if len(c.Regions[r].Zones) > 0 {
				return r, c.Regions[r].Zones[0]
			}
		}
	}
	return best, zone
}

func (c *Campaign) provinceHasPort(r int) bool {
	p := c.Province(r)
	return p != nil && p.Port
}

// portShips: ships not in any fleet, in harbour.
func (c *Campaign) portShips() map[string]float64 {
	out := map[string]float64{}
	for id, n := range c.Military.Units {
		if isShip(id) && n > 1e-6 {
			out[id] = n
		}
	}
	for _, f := range c.Fleets {
		for id, n := range f.Ships {
			out[id] -= n
		}
	}
	for id, n := range out {
		if n < 1e-6 {
			delete(out, id)
		}
	}
	return out
}

func (c *Campaign) fleet(id string) *Fleet {
	for _, f := range c.Fleets {
		if f.ID == id {
			return f
		}
	}
	return nil
}

// fleetPower: battle strength; submarines count half against warships.
func (c *Campaign) fleetPower(f *Fleet, battle bool) float64 {
	p := 0.0
	for id, n := range f.Ships {
		ut := unitTypeByID[id]
		if ut == nil {
			continue
		}
		v := n * ut.Power * c.unitQuality(ut)
		if battle && id == "submarine" {
			v *= 0.5
		}
		p += v
	}
	return p
}

// CreateFleet forms a fleet from the ships in port, in the home port or in
// another of our ports (zone).
func (c *Campaign) CreateFleet(name string, zones ...string) (*Fleet, error) {
	port, zone := c.homePort()
	if port == 0 {
		return nil, &ActionError{"Poland holds no coast to sail from."}
	}
	if len(zones) > 0 && zones[0] != "" {
		if !c.isPortZone(zones[0]) {
			return nil, &ActionError{"None of our ports opens on the " + zoneName(zones[0]) + "."}
		}
		zone = zones[0]
	}
	ships := c.portShips()
	if len(ships) == 0 {
		return nil, &ActionError{"No ships in port: build destroyers or submarines (Military tab)."}
	}
	if len(c.Fleets) >= 8 {
		return nil, &ActionError{"At most 8 fleets."}
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = fmt.Sprintf("Fleet %d", len(c.Fleets)+1)
	}
	if len(name) > 40 {
		name = name[:40]
	}
	f := &Fleet{ID: c.newID("f"), Name: name, Zone: zone, Ships: ships, Order: FleetHold}
	f.Strength = c.fleetPower(f, false)
	c.Fleets = append(c.Fleets, f)
	return f, nil
}

// AssignShips moves ships between the port and a fleet in the home zone.
func (c *Campaign) AssignShips(id, unit string, count float64) error {
	f := c.fleet(id)
	if f == nil {
		return &ActionError{"No such fleet."}
	}
	if !isShip(unit) {
		return &ActionError{"Only ships sail with a fleet."}
	}
	if !c.isPortZone(f.Zone) {
		return &ActionError{"Ships join or leave a fleet in one of our ports (" + zoneNames(c.portZones()) + ")."}
	}
	if count > 0 {
		count = math.Min(count, c.portShips()[unit])
		if count < 1e-6 {
			return &ActionError{"No such ships in port."}
		}
	} else {
		count = math.Max(count, -f.Ships[unit])
	}
	f.Ships[unit] += count
	if f.Ships[unit] < 1e-6 {
		delete(f.Ships, unit)
	}
	f.Strength = c.fleetPower(f, false)
	return nil
}

// DisbandFleet sends the ships back to port.
func (c *Campaign) DisbandFleet(id string) error {
	for i, f := range c.Fleets {
		if f.ID == id {
			c.Fleets = append(c.Fleets[:i], c.Fleets[i+1:]...)
			return nil
		}
	}
	return &ActionError{"No such fleet."}
}

// OrderFleet gives a fleet an order: zone for move, region for bombard.
func (c *Campaign) OrderFleet(id, order, zone string, region int) error {
	f := c.fleet(id)
	if f == nil {
		return &ActionError{"No such fleet."}
	}
	switch order {
	case FleetHold, FleetRaid:
		f.Target, f.Region = "", 0
	case FleetMove:
		if _, ok := seaZoneIdx[zone]; !ok {
			return &ActionError{"Unknown sea zone."}
		}
		if zone == f.Zone {
			f.Order, f.Target = FleetHold, ""
			return nil
		}
		f.Target, f.Region = zone, 0
		if len(c.Wars) == 0 {
			f.Zone, f.Target, order = zone, "", FleetHold // peacetime: there this month
		}
	case FleetStrike:
		if err := c.strikeOrder(f, zone); err != nil {
			return err
		}
	case FleetBombard:
		if region <= 0 || region >= len(c.Regions) || !c.AtWar(c.regionController(region)) {
			return &ActionError{"Bombard an enemy-held province."}
		}
		if !containsStr(c.Regions[region].Zones, f.Zone) {
			// Sail there first, then bombard.
			z := c.nearestZone(f.Zone, c.Regions[region].Zones)
			if z == "" {
				return &ActionError{c.Regions[region].Name + " cannot be reached from the sea."}
			}
			f.Target = z
		} else {
			f.Target = ""
		}
		f.Region = region
	default:
		return &ActionError{"Unknown order."}
	}
	f.Order = order
	return nil
}

// zonePath: zones to sail through from a to b, excluding a.
func zonePath(a, b string) []string {
	if a == b {
		return []string{}
	}
	parent := map[string]string{a: a}
	queue := []string{a}
	for len(queue) > 0 {
		z := queue[0]
		queue = queue[1:]
		for _, nb := range seaZones[seaZoneIdx[z]].Adj {
			if _, seen := parent[nb]; seen {
				continue
			}
			parent[nb] = z
			if nb == b {
				var p []string
				for x := b; x != a; x = parent[x] {
					p = append([]string{x}, p...)
				}
				return p
			}
			queue = append(queue, nb)
		}
	}
	return nil
}

func (c *Campaign) nearestZone(from string, zones []string) string {
	best, bl := "", 1<<30
	for _, z := range zones {
		if p := zonePath(from, z); p != nil && len(p) < bl {
			best, bl = z, len(p)
		}
	}
	return best
}

func containsStr(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// --- enemy navies -------------------------------------------------------------

// navy: a nation's fleet strength (tracked once it matters).
func (c *Campaign) navy(id string) float64 {
	if c.Navies == nil {
		c.Navies = map[string]float64{}
	}
	if _, ok := c.Navies[id]; !ok {
		if n := c.Nations[id]; n != nil {
			c.Navies[id] = n.MilitaryStock * navalShare(id)
		}
	}
	return c.Navies[id]
}

// presence: a nation's warships in a zone.
func (c *Campaign) presence(id, zone string) float64 {
	if c.controller(id) != id {
		return 0
	}
	w := navalBases[id]
	if pb := c.pacificBases(id); pb != nil {
		w = pb
	}
	if w == nil {
		// Spread over the waters of its coasts.
		cnt, total := map[string]float64{}, 0.0
		for _, r := range c.Regions {
			if r.Owner == id {
				for _, z := range r.Zones {
					cnt[z] += 0.05 + r.Value
					total += 0.05 + r.Value
				}
			}
		}
		if total == 0 {
			return 0
		}
		return c.invasionFleet(id, zone, c.navy(id)*cnt[zone]/total*(1-c.struck(id, zone)))
	}
	p := c.navy(id) * w[zone] * (1 - c.struck(id, zone))
	if id == "USA" {
		p *= c.usPacificFleet(zone)
	}
	return c.invasionFleet(id, zone, p)
}

// enemyPresence: all enemy warships in a zone, by nation.
func (c *Campaign) enemyPresence(zone string) (float64, map[string]float64) {
	by, sum := map[string]float64{}, 0.0
	for _, w := range c.Wars {
		if p := c.presence(w.Enemy, zone); p > 0.5 {
			by[w.Enemy] = p
			sum += p
		}
	}
	return sum, by
}

// alliedPresence: warships of nations fighting alongside Poland.
func (c *Campaign) alliedPresence(zone string) float64 {
	seen, sum := map[string]bool{}, 0.0
	for _, w := range c.Wars {
		for _, a := range w.Allies {
			if !seen[a] && !c.AtWar(a) {
				seen[a] = true
				sum += c.presence(a, zone) * 0.5
			}
		}
	}
	return sum
}

// --- the month at sea ----------------------------------------------------------

// navalMonth: fleets sail, fight, raid and bombard; sea control is settled.
func (c *Campaign) navalMonth() {
	if len(c.Regions) == 0 {
		return
	}
	rng := rand.New(rand.NewSource(c.Seed + int64(c.Turn)*7919 + 31))
	c.SeaBattles = nil
	c.bombard = map[int]float64{}
	c.syncFleets()
	c.repairs()
	for _, f := range c.Fleets {
		f.Report = ""
		steps := 3
		if len(c.Wars) == 0 && f.Order != FleetStrike {
			steps = 99 // in peace a fleet is there at once; a striking force sails unseen
		}
		if f.Target != "" {
			p := zonePath(f.Zone, f.Target)
			switch {
			case p == nil:
				f.Target = ""
			case len(p) <= steps:
				f.Zone, f.Target = f.Target, ""
				f.Report = "Arrived in the " + zoneName(f.Zone) + "."
				if f.Order == FleetMove {
					f.Order = FleetHold
				}
			default:
				f.Zone = p[steps-1]
				f.Report = "Sailing to the " + zoneName(f.Target) + "."
			}
		}
	}
	// Navies rebuild towards their share of the forces.
	for id, n := range c.Navies {
		if e := c.Nations[id]; e != nil {
			if t := e.MilitaryStock * navalShare(id); n < t {
				c.Navies[id] = n + (t-n)*0.03
			}
		}
	}
	struck := c.carrierStrikes(rng) // may start a war
	if len(c.Wars) == 0 {
		c.SeaControl = nil
		return
	}
	c.SeaControl = map[string]string{}
	byZone := map[string][]*Fleet{}
	for _, f := range c.Fleets {
		if !struck[f] {
			byZone[f.Zone] = append(byZone[f.Zone], f)
		}
	}
	for _, z := range seaZones {
		E, enemies := c.enemyPresence(z.ID)
		fleets := byZone[z.ID]
		var fighters, raiders []*Fleet
		for _, f := range fleets {
			if f.Order == FleetRaid {
				raiders = append(raiders, f)
			} else {
				fighters = append(fighters, f)
			}
		}
		P := 0.0
		for _, f := range fighters {
			P += c.fleetPower(f, true)
		}
		A := 0.0
		if len(fleets) > 0 {
			A = c.alliedPresence(z.ID)
		}
		R := 0.0
		for _, f := range raiders {
			R += c.fleetPower(f, true)
		}
		// Bombers strike enemy ships off the Polish coast and where Polish
		// fleets fight.
		if c.Air.sea > 0 && E > 0 && (len(fleets) > 0 || c.offPolishCoast(z.ID)) {
			if len(fleets) > 0 {
				P += c.Air.sea * 0.5
			} else {
				for _, id := range sortedKeys(enemies) {
					d := math.Min(enemies[id]*0.08, c.Air.sea*0.1*enemies[id]/E)
					c.Navies[id] = math.Max(0, c.Navies[id]-d)
					if w := c.war(id); w != nil {
						c.enemyLoss(w, d)
					}
				}
			}
		}
		// Raiders avoid battle unless the enemy is overwhelming.
		if E > 2*(P+A+R) && R > 0 {
			fighters = append(fighters, raiders...)
			P += R
		}
		switch {
		case len(fleets) == 0:
			if E > 0 {
				c.SeaControl[z.ID] = c.strongest(enemies)
			}
			continue
		case E <= 0:
			if P > 0 {
				c.SeaControl[z.ID] = c.me()
			}
		case P > 0:
			ours, theirs := navalAirEdge(c.fleetCarrierShare(fighters), c.enemyCarrierShare(enemies))
			c.seaBattle(z, fighters, (P+A)*ours, E*theirs, enemies, rng)
		default:
			c.SeaControl[z.ID] = c.strongest(enemies)
		}
		c.raid(z, raiders, rng)
	}
	for _, f := range c.Fleets {
		if f.Order == FleetBombard && f.Region > 0 && f.Target == "" {
			c.shellCoast(f)
		}
		f.Strength = c.fleetPower(f, false)
	}
}

func (c *Campaign) strongest(by map[string]float64) string {
	best, bv := "", 0.0
	for _, id := range sortedKeys(by) {
		if by[id] > bv {
			best, bv = id, by[id]
		}
	}
	return best
}

// seaBattle: Polish (and allied) ships against the enemy in a zone.
func (c *Campaign) seaBattle(z SeaZone, fleets []*Fleet, P, E float64, enemies map[string]float64, rng *rand.Rand) {
	luck := 0.8 + 0.4*rng.Float64()
	ratio := P * luck / math.Max(E, 1)
	polFrac := clamp(0.15/ratio, 0.03, 0.7)
	dealt := math.Min(E*0.6, P*0.15*luck)
	lost := 0.0
	for _, f := range fleets {
		for id, n := range f.Ships {
			d := n * polFrac
			f.Ships[id] = n - d
			c.Military.Units[id] = math.Max(0, c.Military.Units[id]-d)
			lost += d
			if f.Ships[id] < 0.05 {
				c.Military.Units[id] = math.Max(0, c.Military.Units[id]-f.Ships[id])
				delete(f.Ships, id)
			}
		}
	}
	for _, id := range sortedKeys(enemies) {
		d := dealt * enemies[id] / E
		c.Navies[id] = math.Max(0, c.Navies[id]-d)
		if w := c.war(id); w != nil {
			c.enemyLoss(w, d)
		}
	}
	won := ratio >= 1
	if won {
		c.SeaControl[z.ID] = c.me()
	} else {
		c.SeaControl[z.ID] = c.strongest(enemies)
	}
	var names []string
	for _, id := range sortedKeys(enemies) {
		names = append(names, nationLabel(c, id))
	}
	outcome := "the enemy holds the sea"
	if won {
		outcome = "the sea is ours"
	}
	text := fmt.Sprintf("Naval battle in the %s against %s: we lose %.1f ships, the enemy about %.0f of its strength — %s.",
		z.Name, strings.Join(names, " and "), lost, dealt, outcome)
	c.logf("war", "%s", text)
	for _, f := range fleets {
		f.Report = fmt.Sprintf("Battle in the %s: %s.", z.Name, outcome)
	}
	c.SeaBattles = append(c.SeaBattles, SeaBattle{Zone: z.ID, Name: z.Name, X: z.X, Y: z.Y, Won: won, Text: text, Kind: "battle"})
	c.cleanFleets()
}

// raid: submarines and destroyers sink the enemy's merchant ships.
func (c *Campaign) raid(z SeaZone, raiders []*Fleet, rng *rand.Rand) {
	if len(raiders) == 0 {
		return
	}
	R := 0.0
	for _, f := range raiders {
		for id, n := range f.Ships {
			if ut := unitTypeByID[id]; ut != nil {
				w := 0.5
				if id == "submarine" {
					w = 1.5
				}
				R += n * ut.Power * c.unitQuality(ut) * w
			}
		}
	}
	// The enemies whose shipping uses this zone.
	targets := map[string]bool{}
	for _, w := range c.Wars {
		if c.presence(w.Enemy, z.ID) > 0 {
			targets[w.Enemy] = true
		}
		for _, r := range c.Regions {
			if r.Owner == w.Enemy && containsStr(r.Zones, z.ID) {
				targets[w.Enemy] = true
			}
		}
	}
	if len(targets) == 0 {
		for _, f := range raiders {
			f.Report = "No enemy shipping in the " + z.Name + "."
		}
		return
	}
	luck := 0.7 + 0.6*rng.Float64()
	var parts []string
	for _, id := range sortedKeys(boolKeys(targets)) {
		e := c.Nations[id]
		d := math.Min(e.GDP*0.02, R*0.6*luck/float64(len(targets)))
		if c.SeaControl[z.ID] != c.me() && c.SeaControl[z.ID] != "" {
			d *= 0.6 // escorted convoys
		}
		e.GDP -= d
		if w := c.war(id); w != nil {
			w.Pressure += d / math.Max(e.GDP, 1) * 400
		}
		parts = append(parts, fmt.Sprintf("%s %.0f mln", nationLabel(c, id), d))
	}
	text := fmt.Sprintf("Raiders in the %s sink cargo: %s of the enemy's trade lost.", z.Name, strings.Join(parts, ", "))
	c.logf("war", "%s", text)
	for _, f := range raiders {
		f.Report = text
	}
	c.SeaBattles = append(c.SeaBattles, SeaBattle{Zone: z.ID, Name: z.Name, X: z.X, Y: z.Y, Won: true, Text: text, Kind: "raid"})
}

func boolKeys(m map[string]bool) map[string]int {
	out := map[string]int{}
	for k := range m {
		out[k] = 1
	}
	return out
}

// shellCoast: a fleet bombards a coastal province.
func (c *Campaign) shellCoast(f *Fleet) {
	r := f.Region
	w := c.war(c.regionController(r))
	if w == nil || !containsStr(c.Regions[r].Zones, f.Zone) {
		f.Order, f.Region = FleetHold, 0
		return
	}
	if c.SeaControl[f.Zone] != c.me() {
		f.Report = "Cannot close the coast of " + c.Regions[r].Name + ": the enemy holds the sea."
		return
	}
	p := c.fleetPower(f, false)
	air := c.carrierStrike(f)
	c.bombard[r] += p*0.6 + air
	c.enemyLoss(w, p*0.03+air*0.05)
	f.Report = "Shelling " + c.Regions[r].Name + "."
	if air > 0 {
		f.Report = "Shelling and bombing " + c.Regions[r].Name + " from the carriers."
	}
}

// syncFleets keeps fleets within the ships that exist.
func (c *Campaign) syncFleets() {
	for id := range c.Military.Units {
		if !isShip(id) {
			continue
		}
		sum := 0.0
		for _, f := range c.Fleets {
			sum += f.Ships[id]
		}
		if have := c.Military.Units[id]; sum > have+1e-9 && sum > 0 {
			for _, f := range c.Fleets {
				f.Ships[id] *= have / sum
			}
		}
	}
	c.cleanFleets()
}

// cleanFleets removes sunk fleets.
func (c *Campaign) cleanFleets() {
	kept := c.Fleets[:0]
	for _, f := range c.Fleets {
		n := 0.0
		for _, s := range f.Ships {
			n += s
		}
		if n >= 0.05 {
			kept = append(kept, f)
		} else {
			c.logf("war", "%s is lost: its last ships are sunk.", f.Name)
		}
	}
	c.Fleets = kept
}

// seaHeld: Poland controls a zone this month (or no enemy contests it and a
// Polish fleet is there).
func (c *Campaign) seaHeld(zone string) bool {
	return c.SeaControl[zone] == c.me()
}

// seaSupplied: held coastal provinces supplied over a sea Poland controls.
func (c *Campaign) seaSupplied(land map[int]int) []int {
	if len(c.SeaControl) == 0 {
		return nil
	}
	port, _ := c.homePort()
	if _, ok := land[port]; !ok || port == 0 {
		return nil
	}
	var homes []string
	for _, z := range c.portZones() {
		for r := range land {
			if containsStr(c.Regions[r].Zones, z) {
				homes = append(homes, z) // a port still joined to the capital
				break
			}
		}
	}
	var out []int
	for _, r := range append(c.polishRegions(), c.stagingRegions()...) {
		if _, ok := land[r]; ok {
			continue
		}
	zones:
		for _, z := range c.Regions[r].Zones {
			if !c.seaHeld(z) && !(c.regionController(r) != c.me() && c.friendlySea(z)) {
				continue
			}
			for _, h := range homes {
				if c.seaRoute(h, z) || !c.polish() && zonePath(h, z) != nil { // convoys sail with the escort
					out = append(out, r)
					break zones
				}
			}
		}
	}
	return out
}

// seaRoute: a way from a to b through zones the enemy does not hold.
func (c *Campaign) seaRoute(a, b string) bool {
	seen := map[string]bool{a: true}
	queue := []string{a}
	for len(queue) > 0 {
		z := queue[0]
		queue = queue[1:]
		if z == b {
			return true
		}
		for _, nb := range seaZones[seaZoneIdx[z]].Adj {
			if seen[nb] {
				continue
			}
			seen[nb] = true
			if o := c.SeaControl[nb]; o != "" && o != c.me() && nb != b {
				continue
			}
			queue = append(queue, nb)
		}
	}
	return false
}

// seaLane: in a war, imports reach Gdynia if Poland holds its waters and
// the way out to the North Sea.
func (c *Campaign) seaLane() float64 {
	_, home := c.homePort()
	if home == "" || !c.seaHeld(home) || !c.seaRoute(home, c.marketZone()) {
		return 0
	}
	return 0.3
}

// --- landings ------------------------------------------------------------------

const (
	OrderLand    = "land"
	OrderAirdrop = "airdrop"
)

// landingOptions: enemy coasts an army in a Polish port can land on.
func (c *Campaign) landingOptions(a *Army) []int {
	out := []int{}
	if len(c.Wars) == 0 || a.Location <= 0 || len(c.Regions[a.Location].Zones) == 0 || len(c.Fleets) == 0 && c.polish() {
		return out
	}
	from := c.Regions[a.Location].Zones
	for r, reg := range c.Regions {
		if r == 0 || len(reg.Zones) == 0 || !c.AtWar(c.regionController(r)) || c.attackable(a.Location, r) {
			continue
		}
		ok := c.polish() // Poland's campaign keeps its old rule
		for _, f := range from {
			for _, z := range reg.Zones {
				if f == z || zonePath(f, z) != nil { // the convoy sails with its escort
					ok = true
				}
			}
		}
		if ok {
			out = append(out, r)
		}
	}
	return out
}

// airborne: an army made only of airborne brigades.
func airborne(a *Army) bool {
	n := 0.0
	for id, v := range a.Units {
		if v < 0.05 {
			continue
		}
		if id != "paratroopers" {
			return false
		}
		n += v
	}
	return n >= 0.5
}

const airdropRange = 4

// airdropOptions: enemy provinces within reach of transport aircraft.
func (c *Campaign) airdropOptions(a *Army) []int {
	out := []int{}
	if len(c.Wars) == 0 || !airborne(a) {
		return out
	}
	d := map[int]int{}
	var queue []int
	for _, r := range c.polishRegions() {
		d[r] = 0
		queue = append(queue, r)
	}
	for len(queue) > 0 {
		r := queue[0]
		queue = queue[1:]
		if d[r] >= airdropRange {
			continue
		}
		for _, nb := range c.Regions[r].Neighbours {
			if _, seen := d[nb]; !seen {
				d[nb] = d[r] + 1
				queue = append(queue, nb)
			}
		}
	}
	for _, r := range sortedIntKeys(d) {
		if d[r] > 0 && c.AtWar(c.regionController(r)) {
			out = append(out, r)
		}
	}
	return out
}

// landingDefence: a coast is defended even far from any front.
func (c *Campaign) landingDefence(w *War, t int) float64 {
	e := c.Nations[w.Enemy]
	garrison := e.MilitaryStock * (0.03 + 0.25*c.Regions[t].Value) * c.Regions[t].Defence
	return math.Max(math.Max(c.enemyHoldStrength(w, t)*c.spaceFactor(t), garrison), c.homelandDefence(w, t))
}

// landings: armies ordered to land from the sea or the air go in this week.
func (c *Campaign) landings(rng *rand.Rand, enemies map[string]*War, polLossByWar map[string]float64) {
	for _, a := range c.Armies {
		if a.Order != OrderLand && a.Order != OrderAirdrop {
			continue
		}
		t := a.Target
		w := enemies[c.regionController(t)]
		if w == nil || t <= 0 {
			a.Order, a.Target = OrderHold, 0
			continue
		}
		name := c.Regions[t].Name
		sea := a.Order == OrderLand
		cover, landZone := 1.0, ""
		if sea {
			zone := ""
			for _, z := range c.Regions[t].Zones {
				if c.seaHeld(z) && c.fleetIn(z) || c.alliedHold(z) {
					zone = z
				}
			}
			if zone == "" {
				a.Report = fmt.Sprintf("Waiting to land in %s: a fleet of ours must hold the %s.", name, zoneNames(c.Regions[t].Zones))
				continue
			}
			landZone = zone
			cover = c.carrierCover(zone)
		} else if !containsInt(c.airdropOptions(a), t) {
			a.Order, a.Target = OrderHold, 0
			a.Report = name + " is out of the transports' range."
			continue
		}
		att := c.attackStrength([]*Army{a}, w) * cover
		lifted := ""
		if sea && !c.polish() {
			if lift := c.liftIn(landZone) * cover; att > lift {
				att = lift
				lifted = fmt.Sprintf(" Only %s could go ashore in the first wave: more warships off the beach would carry more.", fmtNum(lift))
			}
		}
		mult := 0.6 // landing craft and beaches
		if !sea {
			mult = 0.75 // scattered drops, light weapons
		}
		att = att*mult*(1+0.2*w.AirSupport) + c.bombard[t]
		if !sea && w.Sky < -0.3 {
			att *= 0.7 // transports shot down on the way
		}
		def := c.landingDefence(w, t)
		ratio := def / math.Max(att, 1)
		n1, n2 := 0.8+0.4*rng.Float64(), 0.8+0.4*rng.Float64()
		polLoss := def * 0.02 * n1
		c.enemyLoss(w, att*0.012*n2)
		if a.Strength > 0 {
			c.armyLoss(a, polLoss/a.Strength)
		}
		polLossByWar[w.Enemy] += polLoss
		kind := "landing"
		if !sea {
			kind = "airdrop"
		}
		reg := c.Regions[t]
		bi := len(c.Battles)
		b := c.newBattle(c.fightingWeek, t, w.Enemy, kind, true, []*Army{a})
		b.Attack, b.Defence, b.OurLoss, b.EnemyLoss, b.Result = att, def, polLoss, att*0.012*n2, "held"
		if ratio < 0.9 {
			b.Chance = math.Min(0.9, (1/ratio-1)*0.7)
		}
		b.Note = fmt.Sprintf("At %s the %s was thrown back.%s", oddsText(att, def), kind, lifted)
		from := a.Location
		if ratio < 0.9 && rng.Float64() < math.Min(0.9, (1/ratio-1)*0.7) {
			b := c.battleAt(bi)
			b.Result = "taken"
			b.Note = fmt.Sprintf("Ashore at %s (a %s chance).", oddsText(att, def), pctText(b.Chance))
			a.From, a.Moved = from, kind
			c.setRegionController(t, c.me())
			if w.forces != nil {
				w.forces[t] = 0
			}
			w.MonthTaken = append(w.MonthTaken, name)
			a.Location, a.Order, a.Target = t, OrderHold, 0
			verb := "Landed in"
			if !sea {
				verb = "Dropped on"
			}
			a.Report = verb + " " + name + " and took it."
			text := fmt.Sprintf("%s: %s %s — the beachhead holds.", a.Name, strings.ToLower(verb), name)
			c.logf("war", "%s", text)
			c.SeaBattles = append(c.SeaBattles, SeaBattle{Name: name, X: reg.X, Y: reg.Y, Won: true, Text: text, Landing: t, Kind: kind})
		} else {
			extra := 0.15
			if !sea {
				extra = 0.3
			}
			c.armyLoss(a, extra)
			a.Order, a.Target = OrderHold, 0
			a.Report = fmt.Sprintf("The %s in %s failed; the survivors are back.", kind, name)
			text := fmt.Sprintf("%s: the %s in %s is thrown back with heavy losses.", a.Name, kind, name)
			c.logf("war", "%s", text)
			c.SeaBattles = append(c.SeaBattles, SeaBattle{Name: name, X: reg.X, Y: reg.Y, Won: false, Text: text, Landing: t, Kind: kind})
		}
		a.Strength = c.armyStrength(a)
	}
}

// offPolishCoast: a zone touching a coast Poland holds.
func (c *Campaign) offPolishCoast(zone string) bool {
	for _, r := range c.polishRegions() {
		if containsStr(c.Regions[r].Zones, zone) {
			return true
		}
	}
	return false
}

func (c *Campaign) fleetIn(zone string) bool {
	for _, f := range c.Fleets {
		if f.Zone == zone && f.Order != FleetRaid {
			return true
		}
	}
	return false
}

func zoneNames(zones []string) string {
	var out []string
	for _, z := range zones {
		out = append(out, zoneName(z))
	}
	sort.Strings(out)
	return strings.Join(out, " or the ")
}

// --- views ---------------------------------------------------------------------

// SeaZoneView is a zone for the UI.
type SeaZoneView struct {
	SeaZone
	Control string  `json:"control,omitempty"`
	Enemy   float64 `json:"enemy,omitempty"` // enemy warships there (estimate)
}

// FleetView is a fleet for the UI.
type FleetView struct {
	*Fleet
	ZoneName       string  `json:"zone_name"`
	TargetName     string  `json:"target_name,omitempty"`
	RegionName     string  `json:"region_name,omitempty"`
	X              float64 `json:"x"`
	Y              float64 `json:"y"`
	BombardOptions []int   `json:"bombard_options"`
	AtHome         bool    `json:"at_home"`
}

// NavyView summarises the navy.
type NavyView struct {
	Zones     []SeaZoneView      `json:"zones"`
	Fleets    []FleetView        `json:"fleets"`
	Port      map[string]float64 `json:"port"`
	HomeZone  string             `json:"home_zone"`
	HomePort  string             `json:"home_port"`
	PortZones []SeaZone          `json:"port_zones"` // where fleets form and take ships
	Orders    map[string]string  `json:"orders"`
	SeaLane   bool               `json:"sea_lane"`
	Shipyards int                `json:"shipyards"`
}

func (c *Campaign) navyView() NavyView {
	port, home := c.homePort()
	v := NavyView{Zones: []SeaZoneView{}, Fleets: []FleetView{}, Port: c.portShips(), HomeZone: home, Orders: FleetOrders}
	if port > 0 {
		v.HomePort = c.Regions[port].Name
	}
	v.SeaLane = len(c.Wars) > 0 && c.seaLane() > 0
	v.PortZones = []SeaZone{}
	for _, z := range c.portZones() {
		v.PortZones = append(v.PortZones, seaZones[seaZoneIdx[z]])
	}
	for _, p := range c.Provinces {
		v.Shipyards += p.Plants["shipyard"]
	}
	for _, z := range seaZones {
		zv := SeaZoneView{SeaZone: z, Control: c.SeaControl[z.ID]}
		if len(c.Wars) > 0 {
			zv.Enemy, _ = c.enemyPresence(z.ID)
		}
		v.Zones = append(v.Zones, zv)
	}
	byZone := map[string]int{}
	for _, f := range c.Fleets {
		z := seaZones[seaZoneIdx[f.Zone]]
		fv := FleetView{Fleet: f, ZoneName: z.Name, X: z.X, Y: z.Y, BombardOptions: []int{}, AtHome: f.Zone == home || c.isPortZone(f.Zone)}
		// Fleets in one zone sit side by side.
		fv.X += float64(byZone[f.Zone]) * 6
		byZone[f.Zone]++
		if f.Target != "" {
			fv.TargetName = zoneName(f.Target)
		}
		if f.Region > 0 {
			fv.RegionName = c.Regions[f.Region].Name
		}
		f.Strength = c.fleetPower(f, false)
		if len(c.Wars) > 0 {
			for r, reg := range c.Regions {
				if r > 0 && containsStr(reg.Zones, f.Zone) && c.AtWar(c.regionController(r)) {
					fv.BombardOptions = append(fv.BombardOptions, r)
				}
			}
		}
		v.Fleets = append(v.Fleets, fv)
	}
	return v
}
