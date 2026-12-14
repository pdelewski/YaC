package campaign

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
)

// Field armies: the player groups formations into armies, places them in
// provinces and gives them orders. Formations not assigned to any army form
// the territorial garrison, spread over the whole country. Combat is
// resolved province by province each week (see regionalWeek).

// Army orders.
const (
	OrderHold   = "hold"
	OrderDelay  = "delay"
	OrderMove   = "move"
	OrderAttack = "attack"
)

// ArmyOrders describes the orders for the UI.
var ArmyOrders = map[string]string{
	OrderHold:    "Hold the province: full bonus from terrain and fortifications. A holding army also helps a neighbouring province under attack (with half its strength) and counter-attacks at once to retake one just lost, when the odds are good.",
	OrderDelay:   "Fighting retreat: give ground when pressed, with light losses.",
	OrderMove:    "Move by rail to another province (two provinces a week in wartime).",
	OrderAttack:  "Attack a neighbouring enemy-held province and advance into it if successful.",
	OrderLand:    "Land from the sea on an enemy coast: the army must be in a Polish port and a Polish fleet must hold the sea off the target.",
	OrderShip:    "Ship by sea to one of our coasts — a beachhead, an island, another theatre: about a week a sea zone, through seas the enemy does not hold.",
	OrderAirdrop: "Drop airborne brigades on an enemy province up to four provinces beyond the front.",
}

// Army is a field army.
type Army struct {
	ID       string             `json:"id"`
	Name     string             `json:"name"`
	Location int                `json:"location"` // region index
	Units    map[string]float64 `json:"units"`
	Order    string             `json:"order"`
	Target   int                `json:"target,omitempty"`
	Auto     bool               `json:"auto"` // commanded by the general staff
	Supplied bool               `json:"supplied"`
	Strength float64            `json:"strength"` // combat value last computed
	Report   string             `json:"report,omitempty"`
	// Fatigue 0..100: worn out by attacking, fighting and marching;
	// recovers while the army holds. Rested counts the quiet weeks since
	// the last battle: an attack prepared for a week hits harder.
	Fatigue float64 `json:"fatigue,omitempty"`
	// Sail: weeks still at sea on a voyage (order ship).
	Sail   int `json:"sail,omitempty"`
	Rested int `json:"rested,omitempty"`
	// The army's last move (this month, or this week when fought week by
	// week): where from, and how: march | advance | retreat | landing | airdrop.
	From  int    `json:"from,omitempty"`
	Moved string `json:"moved,omitempty"`
}

// Fatigue per week.
const (
	fatigueAttack   = 12 // an assault that breaks through
	fatigueRepulsed = 18 // more when it fails
	fatigueDefend   = 4  // holding off an attack (replacements make up for more)
	fatigueSupport  = 3  // helping a neighbouring province
	fatigueMarch    = 3  // on the move
	recoverSupplied = 20 // a quiet week in supply
	recoverFighting = 6  // replacements reach a supplied army even in battle
	recoverCutOff   = 5
	prepBonus       = 1.10 // an attack prepared for at least a week
)

// attackOrg: how fatigue and preparation change an army's blow.
func attackOrg(a *Army) float64 {
	f := 1 - 0.5*a.Fatigue/100
	if a.Rested >= 1 {
		f *= prepBonus
	}
	return f
}

// defenceOrg: how fatigue weakens an army's defence.
func defenceOrg(a *Army) float64 {
	return 1 - 0.3*a.Fatigue/100
}

func (a *Army) tire(f float64) {
	a.Fatigue = clamp(a.Fatigue+f, 0, 100)
	a.Rested = 0
}

const maxArmies = 12

// --- strength ---------------------------------------------------------------

func (c *Campaign) unitsPower(units map[string]float64) float64 {
	p := 0.0
	for _, id := range sortedKeys(units) {
		if ut := unitTypeByID[id]; ut != nil && ut.Branch != "navy" {
			p += units[id] * ut.Power * c.unitQuality(ut)
		}
	}
	return p
}

// pool is the number of formations of a type not assigned to any army.
func (c *Campaign) pool(id string) float64 {
	n := c.Military.Units[id]
	for _, a := range c.Armies {
		n -= a.Units[id]
	}
	return math.Max(0, n)
}

func (c *Campaign) poolUnits() map[string]float64 {
	out := map[string]float64{}
	for id := range c.Military.Units {
		if p := c.pool(id); p > 1e-6 {
			out[id] = p
		}
	}
	return out
}

// reservePower is the value of reservists and spare equipment: mobilised in
// wartime, a cadre in peacetime.
func (c *Campaign) reservePower() float64 {
	m := &c.Military
	per := 900.0
	if len(c.Wars) > 0 {
		per = 2500
	}
	r := m.Reserves * per
	if m.Doctrine == "mass" {
		r *= 1.5
	}
	return r + m.Stockpile*0.3
}

// reserveShares: the part of the reserves serving with field armies (the
// rest fills the garrisons).
func (c *Campaign) armyUnitsPower() float64 {
	s := 0.0
	for _, a := range c.Armies {
		s += c.unitsPower(a.Units)
	}
	return s
}

func (c *Campaign) armyReserveShare(a *Army) float64 {
	total := c.armyUnitsPower()
	if total <= 0 {
		return 0
	}
	return 0.6 * c.unitsPower(a.Units) / total
}

func (c *Campaign) garrisonReserveShare() float64 {
	if c.armyUnitsPower() <= 0 {
		return 1
	}
	return 0.4
}

func (c *Campaign) armyStrength(a *Army) float64 {
	return c.unitsPower(a.Units) + c.reservePower()*c.armyReserveShare(a)
}

// garrisonPower is the strength of everything outside the field armies.
func (c *Campaign) garrisonPower() float64 {
	return c.unitsPower(c.poolUnits()) + c.reservePower()*c.garrisonReserveShare()
}

// --- setup and bookkeeping --------------------------------------------------

func (c *Campaign) regionByName(name string) int {
	for i, r := range c.Regions {
		if r.Name == name {
			return i
		}
	}
	return 0
}

// initArmies forms the armies of 1921 out of the forces of the war of 1920.
func (c *Campaign) initArmies() {
	if len(c.Regions) == 0 {
		return
	}
	if !c.polish() {
		c.initNationArmies()
		return
	}
	c.Armies = nil
	for _, a := range []struct {
		name, at string
		units    map[string]float64
	}{
		{"1st Army", "Warsaw Voivodeship", map[string]float64{"infantry": 8, "cavalry": 3, "artillery": 1, "fighter": 5}},
		{"2nd Army", "Nowogródek Voivodeship", map[string]float64{"infantry": 8, "cavalry": 3, "artillery": 1, "fighter": 5}},
		{"3rd Army", "Poznań Voivodeship", map[string]float64{"infantry": 8, "cavalry": 2, "artillery": 1, "fighter": 5}},
	} {
		loc := c.regionByName(a.at)
		if loc == 0 {
			loc = c.capitalRegion()
		}
		c.Armies = append(c.Armies, &Army{ID: c.newID("a"), Name: a.name, Location: loc, Units: a.units, Order: OrderHold, Auto: true, Supplied: true})
	}
	c.normaliseArmies()
}

// normaliseArmies keeps army contents within the national totals (after
// disbanding or losses outside the armies).
func (c *Campaign) normaliseArmies() {
	for id, n := range c.Military.Units {
		sum := 0.0
		for _, a := range c.Armies {
			sum += a.Units[id]
		}
		if sum > n+1e-9 && sum > 0 {
			for _, a := range c.Armies {
				a.Units[id] *= n / sum
			}
		}
	}
	for _, a := range c.Armies {
		for id, n := range a.Units {
			if n < 1e-6 {
				delete(a.Units, id)
			}
		}
	}
}

// capitalRegion is the seat of government: Warsaw, or the most valuable
// province still held.
func (c *Campaign) capitalRegion() int {
	if r := c.regionByName(c.pack().Capital); r > 0 && c.regionController(r) == c.me() {
		return r
	}
	// The government moves to the largest part of the country still held.
	best, bv := 0, -1.0
	for _, r := range c.polishRegions() {
		if c.Regions[r].Owner != c.me() {
			continue
		}
		if v := float64(len(c.distances(r))) + c.Regions[r].Value; v > bv {
			best, bv = r, v
		}
	}
	if best == 0 {
		if rs := c.polishRegions(); len(rs) > 0 {
			best = rs[0]
		}
	}
	return best
}

// distances from r through Polish-held provinces (BFS).
func (c *Campaign) distances(from int) map[int]int {
	d := map[int]int{from: 0}
	queue := []int{from}
	for len(queue) > 0 {
		r := queue[0]
		queue = queue[1:]
		for _, nb := range c.Regions[r].Neighbours {
			if _, seen := d[nb]; seen || !c.passable(nb) {
				continue
			}
			d[nb] = d[r] + 1
			queue = append(queue, nb)
		}
	}
	return d
}

// path from a to b through Polish-held provinces, excluding a; nil if none.
func (c *Campaign) path(a, b int) []int {
	if a == b {
		return []int{}
	}
	parent := map[int]int{a: a}
	queue := []int{a}
	for len(queue) > 0 {
		r := queue[0]
		queue = queue[1:]
		for _, nb := range c.Regions[r].Neighbours {
			if _, seen := parent[nb]; seen || !c.passable(nb) {
				continue
			}
			parent[nb] = r
			if nb == b {
				var p []int
				for x := b; x != a; x = parent[x] {
					p = append([]int{x}, p...)
				}
				return p
			}
			queue = append(queue, nb)
		}
	}
	return nil
}

// fixArmyLocations moves armies out of provinces Poland no longer holds.
func (c *Campaign) fixArmyLocations() {
	if len(c.Regions) == 0 {
		return
	}
	capital := c.capitalRegion()
	for _, a := range c.Armies {
		if a.Location > 0 && a.Location < len(c.Regions) && c.passable(a.Location) {
			continue
		}
		best := 0
		if a.Location > 0 && a.Location < len(c.Regions) {
			for _, nb := range c.Regions[a.Location].Neighbours {
				if c.regionController(nb) == c.me() {
					best = nb
					break
				}
			}
		}
		if best == 0 {
			best = capital
		}
		a.Location = best
		if a.Order == OrderMove || a.Order == OrderAttack {
			a.Order = OrderHold
		}
	}
}

// --- player commands ---------------------------------------------------------

func (c *Campaign) army(id string) *Army {
	for _, a := range c.Armies {
		if a.ID == id {
			return a
		}
	}
	return nil
}

// CreateArmy forms a new, empty army.
func (c *Campaign) CreateArmy(name string, location int) (*Army, error) {
	if len(c.Regions) == 0 {
		return nil, &ActionError{"Armies need the world map."}
	}
	if len(c.Armies) >= maxArmies {
		return nil, &ActionError{fmt.Sprintf("At most %d armies.", maxArmies)}
	}
	if location == 0 {
		location = c.capitalRegion()
	}
	if location <= 0 || location >= len(c.Regions) || c.regionController(location) != c.me() {
		return nil, &ActionError{"An army must be formed on Polish-held land."}
	}
	if name == "" {
		name = ordinal(len(c.Armies)+1) + " Army"
	}
	if len(name) > 40 {
		name = name[:40]
	}
	a := &Army{ID: c.newID("a"), Name: name, Location: location, Units: map[string]float64{}, Order: OrderHold, Supplied: true}
	c.Armies = append(c.Armies, a)
	return a, nil
}

// DisbandArmy returns an army's formations to the garrison.
func (c *Campaign) DisbandArmy(id string) error {
	for i, a := range c.Armies {
		if a.ID == id {
			c.Armies = append(c.Armies[:i], c.Armies[i+1:]...)
			return nil
		}
	}
	return &ActionError{"No such army."}
}

// AssignUnits moves formations between the garrison and an army
// (count > 0: into the army).
func (c *Campaign) AssignUnits(id, unit string, count float64) error {
	a := c.army(id)
	if a == nil {
		return &ActionError{"No such army."}
	}
	ut := unitTypeByID[unit]
	if ut == nil {
		return &ActionError{"Unknown unit type."}
	}
	if ut.Branch == "navy" {
		return &ActionError{"Ships stay with the fleet."}
	}
	if count > 0 {
		count = math.Min(count, c.pool(unit))
		if count < 1e-6 {
			return &ActionError{"No such formations left in the garrison."}
		}
	} else {
		count = math.Max(count, -a.Units[unit])
	}
	a.Units[unit] += count
	if a.Units[unit] < 1e-6 {
		delete(a.Units, unit)
	}
	return nil
}

// OrderArmy gives an army an order. auto hands it back to the general staff.
func (c *Campaign) OrderArmy(id, order string, target int, auto bool) error {
	a := c.army(id)
	if a == nil {
		return &ActionError{"No such army."}
	}
	if auto {
		a.Auto = true
		return nil
	}
	if _, ok := ArmyOrders[order]; !ok {
		return &ActionError{"Unknown order."}
	}
	switch order {
	case OrderMove:
		if target <= 0 || target >= len(c.Regions) || !c.passable(target) {
			return &ActionError{"Armies move only through our provinces and those of our allies."}
		}
		if c.path(a.Location, target) == nil {
			return &ActionError{"No route to " + c.Regions[target].Name + "."}
		}
		if len(c.Wars) == 0 {
			a.Location, order = target, OrderHold // peacetime: arrives this month
		}
	case OrderAttack:
		if !c.attackable(a.Location, target) {
			return &ActionError{"The target must be a neighbouring province held by an enemy."}
		}
	case OrderLand:
		if !containsInt(c.landingOptions(a), target) {
			return &ActionError{"A landing needs an army in one of our ports, a fleet at sea and an enemy coast as the target."}
		}
	case OrderAirdrop:
		if !containsInt(c.airdropOptions(a), target) {
			return &ActionError{"An airdrop needs an army of airborne brigades only and an enemy province within four provinces of Polish-held land."}
		}
	case OrderShip:
		if !containsInt(c.shipOptions(a), target) {
			return &ActionError{"Shipping needs an army in a port, a coast of ours as the destination and a way through seas the enemy does not hold."}
		}
		a.Sail = 0
	default:
		target = 0
	}
	a.Order, a.Target, a.Auto = order, target, false
	return nil
}

// attackable: target borders from and is held by a nation Poland fights.
func (c *Campaign) attackable(from, target int) bool {
	if target <= 0 || target >= len(c.Regions) || !c.AtWar(c.regionController(target)) {
		return false
	}
	for _, nb := range c.Regions[from].Neighbours {
		if nb == target {
			return true
		}
	}
	return false
}

// --- weekly war on the map -----------------------------------------------------

// supplyNetwork: provinces connected to the capital.
func (c *Campaign) supplyNetwork() map[int]int {
	d := c.distances(c.capitalRegion())
	// Beachheads and conquered coasts are supplied over a sea Poland holds.
	for _, r := range c.seaSupplied(d) {
		if _, ok := d[r]; ok {
			continue
		}
		for x, n := range c.distances(r) {
			if old, ok := d[x]; !ok || n+1 < old {
				d[x] = n + 1
			}
		}
	}
	return d
}

func (c *Campaign) supplyFactor(a *Army) float64 {
	f := 1.0
	if !a.Supplied {
		f *= 0.7
	}
	if reg := c.Regions[a.Location]; reg.Owner != c.me() && !c.Annexed[a.Location] {
		f *= 0.9 // hostile population, long supply lines
	}
	return f
}

func (c *Campaign) enemyEdge(w *War) float64 {
	e := c.airEdge(w)
	q := 1.0
	if !c.polish() && w.Enemy != "CHN" {
		// The quality of the two armies, as in the wars between the
		// computer's powers (the Wehrmacht of 1940, the Red Army after the
		// purge, the Japanese of 1941), softened: a player's generalship
		// makes up for some of it.
		q = clamp(math.Sqrt(c.fightingQuality(w.Enemy)/c.fightingQuality(c.me())), 0.8, 1.25)
	}
	if w.Enemy == "GER" && c.Flags[FlagNazi] {
		q = math.Max(q, 1.15) // mechanised doctrine
	}
	if c.me() == "GER" && c.Flags[FlagNazi] {
		q = math.Min(q, 1/1.15) // our mechanised doctrine
	}
	if c.me() == "SOV" && c.Flags["purge"] && c.Date.Before(1942, 7) {
		q *= 1.15 // our officer corps shot in the purge: colonels command corps
	}
	if w.Surprise && w.Weeks < 12 {
		e *= 1.3 // struck without warning: airfields and depots lost in days
	}
	e *= q
	if !c.polish() && w.Aggressor && w.Weeks < 12 {
		e *= 0.75 // strategic surprise: the enemy is caught unprepared
	}
	if w.Enemy == "SOV" && c.Flags["purge"] && c.me() != "SOV" && c.Date.Before(1942, 7) {
		e *= 0.8 // a Red Army without its commanders
	}
	return e
}

func (c *Campaign) terrainDefence(r int) float64 {
	d := c.Regions[r].Defence
	if c.Regions[r].Name == c.pack().Capital {
		d += 0.4 // a fortified capital
	}
	return d
}

func (c *Campaign) holdMultiplier(r int) float64 {
	return 1.3 * c.terrainDefence(r) * c.fortFactor(r)
}

// regionDefence is the effective defence of every Polish-held province,
// with the contribution of each army (key = army ID, "" = garrison).
func (c *Campaign) regionDefence() (map[int]float64, map[int]map[string]float64) {
	polish := c.polishRegions()
	total, contrib := map[int]float64{}, map[int]map[string]float64{}
	if len(polish) == 0 {
		return total, contrib
	}
	// The garrison mans the borders first.
	weight, wsum := map[int]float64{}, 0.0
	atWar := map[string]bool{}
	for _, w := range c.Wars {
		atWar[w.Enemy] = true
	}
	over := c.overseasSet()
	for _, r := range polish {
		if over[r] && !c.polish() {
			weight[r] = 0 // a beachhead: only the armies shipped there
			continue
		}
		weight[r] = 1
		if c.coastThreatened(r) {
			weight[r] = 2.5 // the coast is manned against a landing
		}
		for _, nb := range c.Regions[r].Neighbours {
			o := c.regionController(nb)
			switch {
			case atWar[o]:
				weight[r] = 4
			case o != c.me() && o != "" && !c.allied(c.me(), o) && weight[r] < 2:
				weight[r] = 2
			}
		}
		wsum += weight[r]
	}
	gp := c.garrisonPower()
	allied := map[int]float64{}
	for _, w := range c.Wars {
		ours, _ := c.frontRegions(w.Enemy)
		if s := c.alliedFrontSupport(w); s > 0 && len(ours) > 0 {
			for _, r := range ours {
				allied[r] += s / float64(len(ours))
			}
		}
	}
	for _, r := range polish {
		g := 0.0
		if wsum > 0 {
			g = gp * weight[r] / wsum
		}
		contrib[r] = map[string]float64{"": g * c.holdMultiplier(r)}
		total[r] = g*c.holdMultiplier(r) + allied[r]*c.terrainDefence(r)
	}
	for _, a := range c.Armies {
		r := a.Location
		if _, ok := total[r]; !ok {
			continue
		}
		s := a.Strength * c.supplyFactor(a) * defenceOrg(a)
		switch a.Order {
		case OrderShip:
			if a.Sail > 0 {
				s = 0 // at sea
			} else {
				s *= 0.5 * c.terrainDefence(r) // embarking
			}
		case OrderHold:
			s *= c.holdMultiplier(r)
		case OrderDelay:
			s *= c.terrainDefence(r)
		case OrderMove:
			s *= 0.5 * c.terrainDefence(r)
		case OrderAttack:
			s *= 0.3 * c.terrainDefence(r)
		}
		contrib[r][a.ID] = s
		total[r] += s
	}
	return total, contrib
}

// supportShare: the part of its strength an army holding next to an
// attacked province brings to its defence.
const supportShare = 0.5

// lostProvince: a province the enemy took this week, with the force that
// took it and the armies that fell back from it.
type lostProvince struct {
	r     int
	enemy string
	att   float64
	here  []*Army
}

// counterattacks: armies holding next to a province lost this week strike
// back at once, while the enemy is still disorganised, when the odds are
// good.
func (c *Campaign) counterattacks(rng *rand.Rand, week int, lost []lostProvince, enemies map[string]*War, fought map[*Army]bool, polLossByWar map[string]float64) {
	for _, f := range lost {
		w := enemies[f.enemy]
		if w == nil || c.regionController(f.r) == c.me() {
			continue
		}
		var group []*Army
		att := 0.0
		for _, a := range c.Armies {
			if a.Order != OrderHold || a.Fatigue > 60 || !a.Supplied || containsArmy(f.here, a) ||
				!containsInt(c.Regions[f.r].Neighbours, a.Location) || c.regionController(a.Location) != c.me() {
				continue
			}
			group = append(group, a)
			att += c.attackShare(a) * 0.8 // a hasty attack
		}
		def := f.att*0.6*c.heldDefence(f.r) + 1
		if len(group) == 0 || att < def*1.3 {
			continue // no army near, or too weak to try
		}
		ratio := def / att
		chance := math.Min(0.9, (1/ratio-1)*0.6)
		n := 0.8 + 0.4*rng.Float64()
		polLoss, enemyLoss := def*0.012*1.3*n, att*0.012*n
		c.enemyLoss(w, enemyLoss)
		polLossByWar[w.Enemy] += polLoss
		for _, a := range group {
			if a.Strength > 0 {
				c.armyLoss(a, polLoss*(c.attackShare(a)*0.8/att)/a.Strength)
			}
			fought[a] = true
		}
		b := c.newBattle(week, f.r, f.enemy, "counterattack", true, group)
		b.Attack, b.Defence, b.OurLoss, b.EnemyLoss, b.Chance = att, def, polLoss, enemyLoss, chance
		if rng.Float64() < chance {
			b.Result = "taken"
			b.Note = fmt.Sprintf("Counter-attacked at once at %s (a %s chance) before the enemy could dig in.", oddsText(att, def), pctText(chance))
			c.setRegionController(f.r, c.me())
			if w.forces != nil {
				w.forces[f.r] = 0
			}
			w.MonthFreed = append(w.MonthFreed, c.Regions[f.r].Name)
			for _, a := range group {
				a.tire(fatigueAttack)
				a.Report = "Counter-attacked and retook " + c.Regions[f.r].Name + "."
			}
		} else {
			b.Result = "held"
			b.Note = fmt.Sprintf("A counter-attack at %s (a %s chance) failed to retake it.", oddsText(att, def), pctText(chance))
			for _, a := range group {
				a.tire(fatigueAttack + fatigueRepulsed)
				a.Report = "Counter-attack on " + c.Regions[f.r].Name + " failed."
			}
		}
	}
}

func containsArmy(list []*Army, a *Army) bool {
	for _, x := range list {
		if x == a {
			return true
		}
	}
	return false
}

// enemyReserve: the share of the enemy's committed army held back to meet
// Polish attacks wherever they come.
const enemyReserve = 0.2

// deployEnemy spreads the enemy's committed army over its provinces facing
// Poland, concentrating on the month's main thrusts.
func (c *Campaign) deployEnemy(w *War, def map[int]float64, rng *rand.Rand, newMonth bool) {
	e := c.Nations[w.Enemy]
	_, theirs := c.frontRegions(w.Enemy)
	sort.Ints(theirs)
	w.forces = map[int]float64{}
	if len(theirs) == 0 {
		return
	}
	valid := len(w.Thrusts) > 0
	for _, t := range w.Thrusts {
		if !containsInt(theirs, t) {
			valid = false
		}
	}
	capital := c.capitalRegion()
	if newMonth || !valid {
		type cand struct {
			r     int
			score float64
		}
		var cs []cand
		for _, t := range theirs {
			best := 0.0
			for _, r := range c.Regions[t].Neighbours {
				if c.regionController(r) != c.me() {
					continue
				}
				v := 1 + 3*c.Regions[r].Value
				if r == capital {
					v += 2
				}
				best = math.Max(best, v/math.Max(def[r], 1))
			}
			cs = append(cs, cand{t, best * (0.75 + 0.5*rng.Float64())})
		}
		sort.Slice(cs, func(i, j int) bool { return cs[i].score > cs[j].score })
		w.Thrusts = nil
		for i := 0; i < len(cs) && i < 2; i++ {
			w.Thrusts = append(w.Thrusts, cs[i].r)
		}
	}
	weights, sum := map[int]float64{}, 0.0
	for _, t := range theirs {
		wt := 1.0
		if containsInt(w.Thrusts, t) {
			wt = 2.5
		}
		weights[t] = wt
		sum += wt
	}
	committed := e.MilitaryStock * c.enemyCommitment(w)
	for _, t := range theirs {
		w.forces[t] = committed * (1 - enemyReserve) * weights[t] / sum
	}
}

// staffOrders: the general staff commands the armies left to it.
func (c *Campaign) staffOrders() {
	// The staff plans its campaigns on our own roads; marching through an
	// ally's land is the player's decision.
	c.ownRoads = true
	defer func() { c.ownRoads = false }()
	var auto []*Army
	for _, a := range c.Armies {
		if a.Auto {
			auto = append(auto, a)
		}
	}
	if len(auto) == 0 {
		return
	}
	atWar := len(c.Wars) > 0
	threat, primary := map[int]float64{}, map[int]*War{}
	capital := c.capitalRegion()
	if atWar {
		for _, w := range c.Wars {
			for _, t := range sortedIntKeys(w.forces) {
				var nbs []int
				for _, r := range c.Regions[t].Neighbours {
					if c.regionController(r) == c.me() {
						nbs = append(nbs, r)
					}
				}
				for _, r := range nbs {
					s := w.forces[t] / float64(len(nbs))
					if primary[r] == nil || s > threat[r] {
						primary[r] = w
					}
					threat[r] += s
				}
			}
		}
	} else {
		for _, r := range c.polishRegions() {
			for _, nb := range c.Regions[r].Neighbours {
				p := c.regionController(nb)
				if p == "" || p == c.me() || c.allied(c.me(), p) || c.Nations[p] == nil {
					continue
				}
				threat[r] += c.Nations[p].MilitaryStock * (0.1 + c.Tension[p]/100) / 4
			}
		}
	}
	// Water-filling: each army goes where the uncovered threat is largest.
	need := map[int]float64{}
	for r, t := range threat {
		v := 1 + 2*c.Regions[r].Value
		if r == capital {
			v += 1
		}
		need[r] = t * v
	}
	if atWar {
		c.planOffensive(auto, need)
	}
	_, contrib := c.regionDefence()
	for r := range need {
		for id, s := range contrib[r] {
			if a := c.army(id); id == "" || (a != nil && !a.Auto) {
				need[r] -= s
			}
		}
	}
	sort.SliceStable(auto, func(i, j int) bool { return auto[i].Strength > auto[j].Strength })
	regions := sortedIntKeys(need)
	count := map[int]int{}
	for _, a := range auto {
		dist := c.distances(a.Location)
		best, bestScore := a.Location, math.Inf(-1)
		for _, r := range regions {
			d, ok := dist[r]
			if !ok {
				continue
			}
			s := need[r] / (1 + 0.15*float64(d)) / float64(1+count[r])
			if s > bestScore {
				best, bestScore = r, s
			}
		}
		if bestScore == math.Inf(-1) {
			best = a.Location // nothing threatened (or no route)
		}
		need[best] -= a.Strength * c.holdMultiplier(best)
		count[best]++
		a.Target = 0
		if best != a.Location {
			if !atWar {
				a.Location, a.Order = best, OrderHold
			} else {
				a.Order, a.Target = OrderMove, best
			}
			continue
		}
		a.Order = OrderHold
		w := primary[best]
		if w == nil {
			continue
		}
		if w.Posture == "delay" {
			a.Order = OrderDelay
		}
	}
	if atWar {
		c.staffOffensives(auto)
	}
}

// planOffensive: on the offensive and clearly stronger overall, the staff
// masses most of its armies next to the weakest valuable enemy province.
func (c *Campaign) planOffensive(auto []*Army, need map[int]float64) {
	force := 0.0
	for _, a := range auto {
		force += a.Strength
	}
	depth := c.depthFromPoland()
	for _, w := range c.Wars {
		if w.Posture != "attack" || c.polFront(w) < 1.2*w.EnemyFront {
			continue
		}
		bestT, bestR, bestScore := 0, 0, 0.0
		for _, t := range sortedIntKeys(w.forces) {
			if depth[t] > 2 {
				continue // beyond reach of the supply lines
			}
			_, def := c.attackOdds(nil, w, t, depth)
			score := (1 + 3*c.Regions[t].Value) * math.Pow(0.8, float64(depth[t])) / def
			if c.Regions[t].Owner == c.me() {
				score *= 2 // liberate Polish land first
			}
			stage, stageDef := 0, -1.0
			for _, r := range c.Regions[t].Neighbours {
				if c.regionController(r) == c.me() && need[r] > stageDef {
					stage, stageDef = r, need[r]
				}
			}
			if stage > 0 && score > bestScore {
				bestT, bestR, bestScore = t, stage, score
			}
		}
		if bestT > 0 {
			need[bestR] += force * 0.6 * c.holdMultiplier(bestR)
		}
	}
}

// staffOffensives: armies holding next to a weak enemy province attack it
// together when they are clearly stronger (on the defensive only to win
// back Polish land).
func (c *Campaign) staffOffensives(auto []*Army) {
	free := map[*Army]bool{}
	for _, a := range auto {
		if a.Order == OrderHold && a.Fatigue <= 60 {
			free[a] = true
		}
	}
	depth := c.depthFromPoland()
	for {
		bestT, bestR := 0, 0.0
		var bestGroup []*Army
		seen := map[int]bool{}
		for _, a := range auto {
			if !free[a] {
				continue
			}
			for _, t := range c.Regions[a.Location].Neighbours {
				w := c.war(c.regionController(t))
				if seen[t] || w == nil || w.Posture == "delay" {
					continue
				}
				seen[t] = true
				need := 1.3
				if w.Posture == "defend" {
					if c.Regions[t].Owner != c.me() {
						continue
					}
					need = 1.2
				}
				var group []*Army
				for _, b := range auto {
					if free[b] && containsInt(c.Regions[t].Neighbours, b.Location) {
						group = append(group, b)
					}
				}
				att, def := c.attackOdds(group, w, t, depth)
				ratio := att / def
				if ratio > need && ratio > bestR {
					bestT, bestR, bestGroup = t, ratio, enough(c, group, w, t, depth)
				}
			}
		}
		if bestT == 0 {
			return
		}
		for _, a := range bestGroup {
			a.Order, a.Target = OrderAttack, bestT
			delete(free, a)
		}
	}
}

// enough: the strongest armies of a group until the odds are comfortable;
// the rest stay free for another blow the same week.
func enough(c *Campaign, group []*Army, w *War, t int, depth map[int]int) []*Army {
	sorted := append([]*Army(nil), group...)
	sort.SliceStable(sorted, func(i, j int) bool { return c.attackShare(sorted[i]) > c.attackShare(sorted[j]) })
	for n := 1; n < len(sorted); n++ {
		att, def := c.attackOdds(sorted[:n], w, t, depth)
		if att/def >= 2.2 {
			return sorted[:n]
		}
	}
	return sorted
}

// attackShare: an army's own part of an assault.
func (c *Campaign) attackShare(a *Army) float64 {
	return a.Strength * 0.9 * c.supplyFactor(a) * attackOrg(a)
}

// attackStrength of armies attacking together, with allied help.
func (c *Campaign) attackStrength(as []*Army, w *War) float64 {
	att := 0.0
	for _, a := range as {
		att += c.attackShare(a)
	}
	if len(as) > 0 {
		if ours, _ := c.frontRegions(w.Enemy); len(ours) > 0 {
			att += 0.5 * c.alliedFrontSupport(w) / float64(len(ours))
		}
	}
	return att
}

// attackOdds: the attackers' and defenders' strength in an assault on t.
// Supply lines stretch as the army advances beyond Polish land, and vast
// provinces swallow armies.
func (c *Campaign) attackOdds(as []*Army, w *War, t int, depth map[int]int) (att, def float64) {
	att = c.attackStrength(as, w) * math.Pow(0.8, math.Max(0, float64(depth[t]-1)))
	space := c.spaceFactor(t)
	if !c.polish() {
		space = 1 + (space-1)*(1-mobileShare(c, as)) // panzers cross the space infantry cannot
		att *= c.russianSeasons(t)
		att *= c.chinaDepth(t)
	}
	return att, c.enemyHoldStrength(w, t) * space
}

// russianSeasons: the autumn mud and the winter in Russia slow every
// attack there.
func (c *Campaign) russianSeasons(t int) float64 {
	if c.Regions[t].Owner != "SOV" {
		return 1
	}
	switch c.Date.Month {
	case 10, 11:
		return 0.7 // rasputitsa
	case 12, 1, 2:
		return 0.5 // the Russian winter
	case 3, 4:
		return 0.8 // the spring thaw
	}
	return 1
}

// mobileShare: the part of the armies' strength that is armour or motorised.
func mobileShare(c *Campaign, as []*Army) float64 {
	mob, all := 0.0, 0.0
	for _, a := range as {
		for id, n := range a.Units {
			ut := unitTypeByID[id]
			if ut == nil || ut.Branch == "navy" {
				continue
			}
			v := n * ut.Power
			all += v
			if id == "armour" || id == "motorised" || id == "mbt" {
				mob += v
			}
		}
	}
	if all == 0 {
		return 0
	}
	return mob / all
}

// depthFromPoland: steps from every region to land Poland held before the
// war (1921 territory or annexed by treaty) and holds now.
func (c *Campaign) depthFromPoland() map[int]int {
	d := map[int]int{}
	var queue []int
	for _, r := range c.polishRegions() {
		if c.Regions[r].Owner == c.me() || c.Annexed[r] {
			d[r] = 0
			queue = append(queue, r)
		}
	}
	if !c.polish() {
		// A beachhead overseas is supplied by sea: its depth runs from the beach.
		for r := range c.overseasSet() {
			if _, seen := d[r]; !seen && len(c.Regions[r].Zones) > 0 && c.regionController(r) == c.me() {
				d[r] = 0
				queue = append(queue, r)
			}
		}
	}
	for len(queue) > 0 {
		r := queue[0]
		queue = queue[1:]
		for _, nb := range c.Regions[r].Neighbours {
			if _, seen := d[nb]; !seen {
				d[nb] = d[r] + 1
				queue = append(queue, nb)
			}
		}
	}
	return d
}

// spaceFactor: a province much larger than a Polish voivodeship takes more
// to conquer.
func (c *Campaign) spaceFactor(r int) float64 {
	ref, n := 0.0, 0
	for _, p := range c.Provinces {
		ref += float64(c.Regions[p.Region].Tiles)
		n++
	}
	if n == 0 || ref == 0 {
		return 1
	}
	return clamp(math.Sqrt(float64(c.Regions[r].Tiles)/(ref/float64(n))), 1, 2.5)
}

// expectedForce: the enemy force deployEnemy will put in t this week.
func (c *Campaign) expectedForce(w *War, t int) float64 {
	_, theirs := c.frontRegions(w.Enemy)
	sum, wt := 0.0, 0.0
	for _, r := range theirs {
		x := 1.0
		if containsInt(w.Thrusts, r) {
			x = 2.5
		}
		sum += x
		if r == t {
			wt = x
		}
	}
	if wt == 0 || sum == 0 {
		return w.forces[t]
	}
	return c.Nations[w.Enemy].MilitaryStock * c.enemyCommitment(w) * (1 - enemyReserve) * wt / sum
}

// enemyHoldStrength is the defence of an enemy-held province.
func (c *Campaign) enemyHoldStrength(w *War, t int) float64 {
	reserve := c.Nations[w.Enemy].MilitaryStock * c.enemyCommitment(w) * enemyReserve
	return (w.forces[t]+reserve)*c.enemyEdge(w)*c.heldDefence(t)*1.1 + 1
}

// moveArmies advances armies under move orders.
func (c *Campaign) moveArmies(steps int) {
	for _, a := range c.Armies {
		if a.Order != OrderMove {
			continue
		}
		p := c.path(a.Location, a.Target)
		if p == nil {
			a.Order, a.Target = OrderHold, 0
			continue
		}
		a.Moved = "march"
		if len(p) <= steps {
			a.Location, a.Order, a.Target = a.Target, OrderHold, 0
			continue
		}
		a.Location = p[steps-1]
	}
}

// landLossWeight: how much of a land battle's losses a formation takes.
// Aircraft are lost in the air war (air.go) and at sea (free.go); on the
// ground battle they lose only the machines caught on their airfields.
func landLossWeight(id string) float64 {
	if ut := unitTypeByID[id]; ut != nil {
		switch ut.Branch {
		case "air":
			return 0.25
		case "navy":
			return 0
		}
	}
	return 1
}

// armyLoss destroys a share of an army.
func (c *Campaign) armyLoss(a *Army, frac float64) {
	frac = clamp(frac, 0, 0.9)
	m := &c.Military
	share := c.armyReserveShare(a)
	for _, id := range sortedKeys(a.Units) {
		l := a.Units[id] * frac * landLossWeight(id)
		a.Units[id] -= l
		m.Units[id] = math.Max(0, m.Units[id]-l)
	}
	m.Reserves *= 1 - frac*share*0.8
	m.Stockpile *= 1 - frac*share
}

// garrisonLoss destroys a share of the garrison (all of it, not one province).
func (c *Campaign) garrisonLoss(frac float64) {
	frac = clamp(frac, 0, 0.9)
	m := &c.Military
	share := c.garrisonReserveShare()
	for id, p := range c.poolUnits() {
		if unitTypeByID[id] != nil && unitTypeByID[id].Branch == "navy" {
			continue
		}
		m.Units[id] = math.Max(0, m.Units[id]-p*frac)
	}
	m.Reserves *= 1 - frac*share*0.8
	m.Stockpile *= 1 - frac*share
}

func (c *Campaign) enemyLoss(w *War, loss float64) {
	e := c.Nations[w.Enemy]
	loss = math.Min(loss, e.MilitaryStock*0.3)
	e.MilitaryStock -= loss
	w.EnemyLoss += loss
}

// destroyArmy: an encircled army is lost.
func (c *Campaign) destroyArmy(a *Army) {
	c.armyLoss(a, 0.9)
	for id, n := range a.Units {
		c.Military.Units[id] = math.Max(0, c.Military.Units[id]-n)
	}
	for i, x := range c.Armies {
		if x == a {
			c.Armies = append(c.Armies[:i], c.Armies[i+1:]...)
			break
		}
	}
	c.Player().Stability = clamp(c.Player().Stability-5, 0, 100)
	c.logf("war", "The %s is encircled and destroyed.", a.Name)
}

// retreat pulls an army out of a fallen province toward the capital.
func (c *Campaign) retreat(a *Army, supply map[int]int) {
	best, bd := 0, math.MaxInt32
	for _, nb := range c.Regions[a.Location].Neighbours {
		if c.regionController(nb) != c.me() {
			continue
		}
		d, ok := supply[nb]
		if !ok {
			d = 1000
		}
		if d < bd {
			best, bd = nb, d
		}
	}
	if best == 0 {
		c.destroyArmy(a)
		return
	}
	loss := 0.12
	if a.Order == OrderDelay {
		loss = 0.03
	}
	c.armyLoss(a, loss)
	a.Report = fmt.Sprintf("Fell back from %s to %s.", c.Regions[a.Location].Name, c.Regions[best].Name)
	a.Moved = "retreat"
	a.Location = best
	if a.Order != OrderDelay {
		a.Order, a.Target = OrderHold, 0
	}
}

// regionalWeek resolves one week of all wars on the map.
func (c *Campaign) regionalWeek(rng *rand.Rand, week int) {
	c.fightingWeek = week
	enemies := map[string]*War{}
	for _, w := range c.Wars {
		enemies[w.Enemy] = w
		w.Weeks++
		w.Attacks = nil
	}
	c.sailing()
	for _, a := range c.Armies {
		a.Strength = c.armyStrength(a)
	}
	def, _ := c.regionDefence()
	for _, w := range c.Wars {
		c.deployEnemy(w, def, rng, week == 0)
		w.EnemyFront = c.Nations[w.Enemy].MilitaryStock * c.enemyCommitment(w) * c.enemyEdge(w)
	}
	c.staffOrders()
	start := map[*Army]int{}
	for _, a := range c.Armies {
		start[a] = a.Location
	}
	fought := map[*Army]bool{}
	for _, a := range c.Armies {
		if a.Order == OrderMove {
			a.tire(fatigueMarch)
			fought[a] = true
		}
	}
	c.moveArmies(2)
	supply := c.supplyNetwork()
	for _, a := range c.Armies {
		_, a.Supplied = supply[a.Location]
	}
	def, contrib := c.regionDefence()
	polLossByWar := map[string]float64{}

	// The enemy picks its blows.
	capital := c.capitalRegion()
	attacks := map[int]map[string]float64{}
	// Worn-out or cut-off armies invite a counter-blow even from a weaker
	// enemy.
	weak := map[int]float64{}
	for _, a := range c.Armies {
		k := 1 - 0.6*math.Max(0, a.Fatigue-40)/100 // only an army really worn out
		if !a.Supplied {
			k -= 0.2
		}
		if v, ok := weak[a.Location]; !ok || k < v {
			weak[a.Location] = math.Max(k, 0.4)
		}
	}
	weakness := func(r int) float64 {
		if v, ok := weak[r]; ok {
			return v
		}
		return 1
	}
	for _, w := range c.Wars {
		edge := c.enemyEdge(w)
		// An enemy weaker overall stays on the defensive and only strikes
		// where Polish lines are thin; so does one attacked by Poland.
		threshold := 1.1 + 0.6*clamp(1.3-w.EnemyFront/math.Max(c.polFront(w)-c.alliedFrontSupport(w), 1), 0, 1)
		if w.Aggressor {
			threshold = math.Max(threshold, 1.5)
		}
		for _, t := range sortedIntKeys(w.forces) {
			f := w.forces[t] * edge
			if !c.polish() && w.Enemy == "SOV" && c.Regions[t].Owner == "SOV" && (c.Date.Month == 12 || c.Date.Month <= 2) {
				f *= 1.25 // the winter counter-offensive: troops made for the cold
			}
			best, bestScore := 0, 0.0
			for _, r := range c.Regions[t].Neighbours {
				if c.regionController(r) != c.me() {
					continue
				}
				v := 1 + 3*c.Regions[r].Value
				if r == capital {
					v += 1
				}
				if s := f / math.Max(def[r], 1) * v / weakness(r); s > bestScore {
					best, bestScore = r, s
				}
			}
			if best > 0 && f/math.Max(def[best], 1) > threshold*weakness(best) {
				if attacks[best] == nil {
					attacks[best] = map[string]float64{}
				}
				attacks[best][w.Enemy] += f
				w.Attacks = append(w.Attacks, [2]int{t, best})
			}
		}
	}

	// Landings from the sea and the air.
	c.landings(rng, enemies, polLossByWar)
	if week == 0 {
		for _, w := range c.Wars {
			c.planInvasion(w, def)
		}
	}

	// Polish attacks.
	byTarget := map[int][]*Army{}
	for _, a := range c.Armies {
		if a.Order != OrderAttack {
			continue
		}
		if !c.attackable(a.Location, a.Target) {
			a.Order, a.Target = OrderHold, 0
			continue
		}
		byTarget[a.Target] = append(byTarget[a.Target], a)
	}
	// Like the enemy's, Polish breakthroughs are limited by overall superiority.
	polLimits, polTaken := map[string]int{}, map[string]int{}
	for _, w := range c.Wars {
		overall := c.polFront(w) / math.Max(w.EnemyFront, 1)
		polLimits[w.Enemy] = 1
		if overall > 2 {
			polLimits[w.Enemy] += int(rng.Float64() + (overall-2)/3)
		}
	}
	depth := c.depthFromPoland()
	for _, t := range sortedIntKeys(byTarget) {
		as := byTarget[t]
		w := enemies[c.regionController(t)]
		att, defence := c.attackOdds(as, w, t, depth)
		ratio := defence / math.Max(att, 1)
		n1, n2 := 0.8+0.4*rng.Float64(), 0.8+0.4*rng.Float64()
		polLoss := defence * 0.012 * 1.3 * n1
		c.enemyLoss(w, att*0.010*1.2*n2)
		for _, a := range as {
			if a.Strength > 0 {
				c.armyLoss(a, polLoss*(c.attackShare(a)/math.Max(att, 1))/a.Strength)
			}
		}
		polLossByWar[w.Enemy] += polLoss
		bi := len(c.Battles)
		b := c.newBattle(week, t, w.Enemy, "attack", true, as)
		b.Attack, b.Defence, b.OurLoss, b.EnemyLoss = att, defence, polLoss, att*0.010*1.2*n2
		if ratio < 0.9 {
			b.Chance = math.Min(0.9, (1/ratio-1)*0.6)
		}
		switch {
		case ratio >= 0.9:
			b.Note = fmt.Sprintf("Too weak: at %s the attack cannot break through (it needs more than 1.1:1).", oddsText(att, defence))
		case polTaken[w.Enemy] >= polLimits[w.Enemy]:
			b.Note = fmt.Sprintf("The odds were %s, but the front gave way elsewhere: at this overall balance only %d breakthrough(s) a week.", oddsText(att, defence), polLimits[w.Enemy])
		default:
			b.Note = fmt.Sprintf("At %s (a %s chance) the defence held this week.", oddsText(att, defence), pctText(b.Chance))
		}
		if ratio < 0.9 && polTaken[w.Enemy] < polLimits[w.Enemy] && rng.Float64() < math.Min(0.9, (1/ratio-1)*0.6) {
			polTaken[w.Enemy]++
			b := c.battleAt(bi)
			b.Result = "taken"
			b.Note = fmt.Sprintf("Broke through at %s (a %s chance).", oddsText(att, defence), pctText(b.Chance))
			name := c.Regions[t].Name
			if c.Regions[t].Owner == c.me() {
				w.MonthFreed = append(w.MonthFreed, name)
			} else {
				w.MonthTaken = append(w.MonthTaken, name)
			}
			c.setRegionController(t, c.me())
			// A pocket: at overwhelming odds the armour closes the ring round
			// the defenders (Białystok-Minsk, Kiev, Vyazma in 1941).
			if odds := att / math.Max(defence, 1); odds >= 2 && w.forces[t] > 0 {
				trapped := w.forces[t] * clamp((odds-1.5)/2.5, 0, 0.7) * (0.5 + mobileShare(c, as))
				c.enemyLoss(w, trapped)
				b.EnemyLoss += trapped
				b.Note += fmt.Sprintf(" The defenders were encircled: %s trapped.", fmtNum(trapped))
			}
			w.forces[t] = 0
			for _, a := range as {
				a.tire(fatigueAttack)
				a.Moved = "advance"
				fought[a] = true
				a.Location, a.Order, a.Target = t, OrderHold, 0
				a.Report = "Took " + name + "."
			}
		} else {
			c.battleAt(bi).Result = "held"
			for _, a := range as {
				a.tire(fatigueAttack + fatigueRepulsed)
				fought[a] = true
				a.Report = "Attack on " + c.Regions[t].Name + " held."
			}
		}
	}

	// Defensive battles.
	supply = c.supplyNetwork()
	type fall struct {
		r     int
		enemy string
		ratio float64
		here  []*Army
		att   float64
	}
	defBattle := map[int]int{}
	var falls []fall
	// The most dangerous attacks first: neighbouring armies come to their
	// aid, each to one battle a week.
	attackSum := func(r int) float64 {
		t := 0.0
		for _, f := range attacks[r] {
			t += f
		}
		return t
	}
	order := sortedIntKeys(attacks)
	sort.SliceStable(order, func(i, j int) bool {
		return attackSum(order[i])/math.Max(def[order[i]], 1) > attackSum(order[j])/math.Max(def[order[j]], 1)
	})
	attacked := map[int]bool{}
	for _, r := range order {
		attacked[r] = true
	}
	supporting := map[*Army]bool{}
	for _, r := range order {
		if c.regionController(r) != c.me() {
			continue
		}
		A, main, mainF := 0.0, "", 0.0
		for _, id := range sortedKeys(attacks[r]) {
			f := attacks[r][id]
			A += f
			if f > mainF {
				main, mainF = id, f
			}
		}
		D := math.Max(def[r], 1)
		var support []*Army
		if A/D > 0.9 && contrib[r] != nil {
			for _, a := range c.Armies {
				if supporting[a] || a.Order != OrderHold || a.Location == r || attacked[a.Location] ||
					!containsInt(c.Regions[r].Neighbours, a.Location) || c.regionController(a.Location) != c.me() {
					continue
				}
				s := a.Strength * c.supplyFactor(a) * defenceOrg(a) * supportShare * c.terrainDefence(r)
				contrib[r][a.ID] = s
				D += s
				supporting[a] = true
				support = append(support, a)
				a.tire(fatigueSupport)
				fought[a] = true
			}
		}
		ratio := A / D
		var here []*Army
		delay := true
		for _, a := range c.Armies {
			if a.Location == r {
				here = append(here, a)
				if a.Order != OrderDelay {
					delay = false
				}
			}
		}
		if len(here) == 0 {
			delay = false
		}
		for _, a := range here {
			a.tire(fatigueDefend)
			fought[a] = true
		}
		n1, n2 := 0.8+0.4*rng.Float64(), 0.8+0.4*rng.Float64()
		// A held position favours the defender.
		polLoss, enemyLoss := A*0.009*n1, D*0.012*n2
		if delay {
			polLoss *= 0.6
			enemyLoss *= 0.7
		}
		for id, s := range contrib[r] {
			frac := polLoss * s / D
			if id == "" {
				if g := c.garrisonPower(); g > 0 {
					c.garrisonLoss(frac / g)
				}
			} else if a := c.army(id); a != nil && a.Strength > 0 {
				c.armyLoss(a, frac/a.Strength)
			}
		}
		for _, id := range sortedKeys(attacks[r]) {
			c.enemyLoss(enemies[id], enemyLoss*attacks[r][id]/A)
			polLossByWar[id] += polLoss * attacks[r][id] / A
		}
		defBattle[r] = len(c.Battles)
		b := c.newBattle(week, r, main, "defence", false, here)
		for _, a := range support {
			b.Armies = append(b.Armies, a.Name+" (from "+c.Regions[a.Location].Name+")")
		}
		b.Attack, b.Defence, b.OurLoss, b.EnemyLoss, b.Result = A, D, polLoss, enemyLoss, "repulsed"
		for _, w := range c.Wars {
			for _, at := range w.Attacks {
				if at[1] == r && !containsInt(b.From, at[0]) {
					b.From = append(b.From, at[0])
				}
			}
		}
		b.Note = fmt.Sprintf("At %s our defence was strong enough: the enemy needs more than 1.15:1 to break in.", oddsText(A, D))
		if ratio > 1.15 {
			p := math.Min(0.9, (ratio-1)*0.35)
			if delay {
				p = math.Min(0.98, p+0.2)
			}
			b.Chance = p
			b.Note = fmt.Sprintf("At %s (a %s chance for the enemy) the line held this week.", oddsText(A, D), pctText(p))
			if delay {
				b.Note += " A fighting retreat gives ground easily but saves the army."
			}
			if rng.Float64() < p {
				falls = append(falls, fall{r, main, ratio, here, A})
				c.battleAt(defBattle[r]).Note = fmt.Sprintf("The enemy broke in at %s, but it could exploit only so many breakthroughs this week; the line was patched.", oddsText(A, D))
			}
		} else if len(here) == 0 {
			b.Note += " Only the garrison was here."
		}
	}
	// How many breakthroughs an enemy achieves in a week depends on its
	// overall superiority over Poland and its allies; local superiority
	// decides where.
	sort.SliceStable(falls, func(i, j int) bool { return falls[i].ratio > falls[j].ratio })
	taken, limits := map[string]int{}, map[string]int{}
	for _, w := range c.Wars {
		// A fortified front is broken less often: the enemy must reduce the
		// bunkers first (the gaps in the line still decide where).
		overall := w.EnemyFront / math.Max(c.polFront(w), 1) / c.frontFort(w.Enemy)
		// Near parity the front stalls; at 3:1 about one province a week.
		limits[w.Enemy] = int(math.Max(0, (overall-0.8)/2.2) + rng.Float64())
	}
	var fallen []lostProvince
	for _, f := range falls {
		if taken[f.enemy] >= limits[f.enemy] {
			continue
		}
		taken[f.enemy]++
		fallen = append(fallen, lostProvince{f.r, f.enemy, f.att, f.here})
		if i, ok := defBattle[f.r]; ok {
			b := c.battleAt(i)
			b.Result = "lost"
			b.Note = fmt.Sprintf("The line broke at %s (a %s chance for the enemy).", oddsText(b.Attack, b.Defence), pctText(b.Chance))
			if len(f.here) > 0 {
				b.Note += " Our armies fell back."
			}
		}
		w := enemies[f.enemy]
		w.MonthLost = append(w.MonthLost, c.Regions[f.r].Name)
		c.setRegionController(f.r, f.enemy)
		for _, a := range f.here {
			c.retreat(a, supply)
		}
	}
	c.counterattacks(rng, week, fallen, enemies, fought, polLossByWar)
	if week == 1 {
		c.enemyLandings(rng, week, enemies, polLossByWar)
	}

	// Cut-off armies wither; allies bleed the enemy on their own fronts.
	// Armies out of battle recover.
	supply = c.supplyNetwork()
	for _, a := range append([]*Army(nil), c.Armies...) {
		_, ok := supply[a.Location]
		if !ok {
			a.Supplied = false
			c.armyLoss(a, 0.04)
		}
		if fought[a] && ok {
			a.Fatigue = math.Max(0, a.Fatigue-recoverFighting)
		}
		if s, seen := start[a]; seen && s != a.Location && a.From == 0 {
			a.From = s
		}
		if !fought[a] {
			if ok {
				a.Fatigue = math.Max(0, a.Fatigue-recoverSupplied)
			} else {
				a.Fatigue = math.Max(0, a.Fatigue-recoverCutOff)
			}
			a.Rested = min(a.Rested+1, 9)
		}
		a.Strength = c.armyStrength(a)
	}
	def, _ = c.regionDefence()
	for _, w := range c.Wars {
		n2 := 0.8 + 0.4*rng.Float64()
		for _, a := range w.Allies {
			if !c.profile(a).Neighbour || a == "GER" || a == "SOV" {
				c.enemyLoss(w, c.Nations[a].MilitaryStock*c.reliability(a)*0.004*n2)
			}
		}
		// Comparable figures: the whole army and the allies' help against the
		// enemy's committed forces (defensive bonuses come on top locally).
		w.PolFront = c.polFront(w)
		e := c.Nations[w.Enemy]
		w.EnemyFront = e.MilitaryStock * c.enemyCommitment(w) * c.enemyEdge(w)
		ratio := w.EnemyFront / math.Max(w.PolFront, 1)
		w.Report = fmt.Sprintf("our forces %.0f vs enemy %.0f (%s)", w.PolFront, w.EnemyFront, balanceText(ratio))
		w.PolLoss += polLossByWar[w.Enemy]
		c.Player().Stability = clamp(c.Player().Stability-0.4*polLossByWar[w.Enemy]/math.Max(w.PolStart, 1)*100*c.warWeariness(), 0, 100)
		c.checkExhaustion(w, ratio)
	}
}

// polFront: the Polish army's share facing w's enemy (split between fronts
// by the enemy forces on each) plus the allies' help there.
func (c *Campaign) polFront(w *War) float64 {
	if s, ok := c.overseasFront(w); ok && !c.polish() {
		return s + c.alliedFrontSupport(w)
	}
	// A land front draws on the army as the other land fronts let it; a war
	// fought only at sea and in the air does not hold divisions back.
	share, total := 1.0, 0.0
	for _, o := range c.Wars {
		if !o.Distant || w.Distant {
			total += o.EnemyFront
		}
	}
	if total > 0 && total > w.EnemyFront {
		share = w.EnemyFront / total
	}
	// A Soviet Union not at war with Japan still keeps its Far Eastern
	// armies on the Amur.
	if c.me() == "SOV" && w.Enemy != "JPN" && !c.AtWar("JPN") {
		share *= 1 - c.farEastShare("SOV")
	}
	return c.warPowerNow()*share + c.alliedFrontSupport(w)
}

// balanceText describes the enemy/Polish force ratio.
func balanceText(ratio float64) string {
	switch {
	case ratio >= 1.05:
		return fmt.Sprintf("enemy %.1f× stronger", ratio)
	case ratio <= 0.95:
		return fmt.Sprintf("we are %.1f× stronger", 1/math.Max(ratio, 0.01))
	}
	return "even"
}

// warPowerNow: the whole army, field armies and garrison.
func (c *Campaign) warPowerNow() float64 {
	return c.unitsPower(c.Military.Units) + c.reservePower()
}

// checkExhaustion: the enemy offers peace when it is losing badly.
func (c *Campaign) checkExhaustion(w *War, ratio float64) {
	if w.Distant || c.hasPendingPeace(w.Enemy) {
		return
	}
	e := c.Nations[w.Enemy]
	held := 0.0
	for r, o := range c.RegionControl {
		if o == c.me() && c.Regions[r].Owner == w.Enemy && !c.Annexed[r] {
			held += c.Regions[r].Value
		}
	}
	if w.PeaceOffered > 0 && w.Weeks-w.PeaceOffered < 8 {
		return // a refused offer is not repeated at once
	}
	if !c.polish() {
		// A great power gives up only when a real part of its land is lost
		// (or its army is broken), and does not keep asking.
		total := 0.0
		for i, r := range c.Regions {
			if i > 0 && r.Owner == w.Enemy {
				total += r.Value
			}
		}
		if w.PeaceOffered > 0 && w.Weeks-w.PeaceOffered < 16 {
			return
		}
		if total > 0 {
			held /= total
		}
		capital := false
		if pk := nationPacks[w.Enemy]; pk != nil {
			r := c.regionByName(pk.Capital)
			capital = r > 0 && c.regionController(r) == c.me()
		}
		terms := ""
		if w.Enemy == "USA" && c.japanPlayed() && c.Flags[FlagPearlHarbor] && e.MilitaryStock > w.EnemyStart*0.3 {
			return // after Pearl Harbor: unconditional surrender, nothing less
		}
		if w.Enemy == "CHN" {
			// China trades space for time: it gives in only when most of
			// the country that matters is lost or its armies are gone.
			if c.controlsRegion("Sichuan") && e.MilitaryStock < w.EnemyStart*0.5 || e.MilitaryStock < w.EnemyStart*0.15 {
				terms = "annex"
			}
			if terms != "" {
				w.PeaceOffered = w.Weeks
				c.offerPeace(w, terms)
			}
			return
		}
		switch {
		case e.MilitaryStock < w.EnemyStart*0.3 || held > 0.35 || capital || held > 0.2 && e.MilitaryStock < w.EnemyStart*0.6 || w.Nuked > 0:
			terms = "annex"
		case (e.MilitaryStock < w.EnemyStart*0.5 || (w.Weeks > 26 && ratio < 0.9)) && !c.noCompromise(w.Enemy):
			terms = "white"
		}
		if terms != "" {
			w.PeaceOffered = w.Weeks
			c.offerPeace(w, terms)
		}
		return
	}
	// A power gives up land only when it is beaten, not merely because a
	// province has been lost.
	beaten := w.Weeks >= 8 && (ratio < 0.7 || e.MilitaryStock < w.EnemyStart*0.6) || w.Nuked > 0
	terms := ""
	switch {
	case e.MilitaryStock < w.EnemyStart*0.3 || held > 0.25 || held > 0.08 && beaten:
		terms = "annex"
	case e.MilitaryStock < w.EnemyStart*0.5 || (w.Weeks > 26 && ratio < 0.9):
		terms = "white"
	}
	if terms != "" {
		w.PeaceOffered = w.Weeks
		c.offerPeace(w, terms)
	}
}

// armiesTick: monthly upkeep of the armies (after production and losses).
func (c *Campaign) armiesTick() {
	if len(c.Regions) == 0 {
		return
	}
	if c.Armies == nil {
		c.initArmies()
	}
	c.normaliseArmies()
	c.fixArmyLocations()
	c.autoReinforce()
	for _, a := range c.Armies {
		a.Strength = c.armyStrength(a)
	}
	if len(c.Wars) == 0 {
		for _, a := range c.Armies {
			// A month of peace: four quiet weeks.
			a.Fatigue = math.Max(0, a.Fatigue-4*recoverSupplied)
			a.Rested = min(a.Rested+4, 9)
			a.Report = ""
			if a.Order == OrderMove {
				if c.path(a.Location, a.Target) != nil {
					a.Location = a.Target
				}
				a.Order, a.Target = OrderHold, 0
			}
			if a.Order == OrderAttack {
				a.Order, a.Target = OrderHold, 0
			}
		}
		c.staffOrders()
	}
}

// autoReinforce: new formations join the general staff's armies, keeping a
// garrison at home.
func (c *Campaign) autoReinforce() {
	var auto []*Army
	for _, a := range c.Armies {
		if a.Auto {
			auto = append(auto, a)
		}
	}
	if len(auto) == 0 {
		return
	}
	for _, id := range sortedKeys(c.Military.Units) {
		ut := unitTypeByID[id]
		if ut == nil || ut.Branch == "navy" {
			continue
		}
		extra := c.pool(id) - 0.2*c.Military.Units[id]
		if extra < 0.5 {
			continue
		}
		for _, a := range auto {
			a.Units[id] += extra / float64(len(auto))
		}
	}
}

// --- view ------------------------------------------------------------------------

// ArmyView is an army as the UI shows it.
type ArmyView struct {
	*Army
	LocationName   string  `json:"location_name"`
	TargetName     string  `json:"target_name,omitempty"`
	X              float64 `json:"x"`
	Y              float64 `json:"y"`
	AttackOptions  []int   `json:"attack_options"`
	LandingOptions []int   `json:"landing_options"`
	ShipOptions    []int   `json:"ship_options"`
	AirdropOptions []int   `json:"airdrop_options"`
	// Forecasts: the expected outcome of an attack on each neighbouring
	// enemy province, by the staff's estimate.
	Forecasts []AttackForecast `json:"forecasts,omitempty"`
}

// AttackForecast is the staff's estimate of an assault.
type AttackForecast struct {
	Target   int      `json:"target"`
	Name     string   `json:"name"`
	Attack   float64  `json:"attack"`  // our blow, with the armies already ordered there
	Defence  float64  `json:"defence"` // the enemy's hold, estimate ±20%
	Odds     float64  `json:"odds"`    // attack / defence
	Chance   float64  `json:"chance"`  // of taking it this week
	Loss     float64  `json:"loss"`    // expected share of this army lost per week
	With     []string `json:"with,omitempty"`
	Factors  []string `json:"factors"`
	OrgAfter float64  `json:"org_after"` // organisation after a successful week
	Advice   string   `json:"advice"`
}

// forecast: what an attack by a (and the armies already ordered there)
// on t should bring.
func (c *Campaign) forecast(a *Army, t int, depth map[int]int) AttackForecast {
	w := c.war(c.regionController(t))
	f := AttackForecast{Target: t, Name: c.Regions[t].Name, Factors: []string{}}
	if w == nil {
		return f
	}
	group := []*Army{a}
	for _, b := range c.Armies {
		if b != a && b.Order == OrderAttack && b.Target == t {
			group = append(group, b)
			f.With = append(f.With, b.Name)
		}
	}
	// The enemy redeploys at the start of each week: estimate the force it
	// will hold t with, not last week's (after an advance the new front has
	// none recorded yet).
	if w.forces == nil {
		w.forces = map[int]float64{}
	}
	old, had := w.forces[t]
	w.forces[t] = c.expectedForce(w, t)
	att, def := c.attackOdds(group, w, t, depth)
	if had {
		w.forces[t] = old
	} else {
		delete(w.forces, t)
	}
	noise := 0.8 + 0.4*float64((t*7919+c.Turn*104729)%1000)/1000 // the same intelligence as the map's
	def *= noise
	f.Attack, f.Defence = math.Round(att), math.Round(def)
	f.Odds = att / math.Max(def, 1)
	if r := 1 / math.Max(f.Odds, 0.01); r < 0.9 {
		f.Chance = math.Min(0.9, (1/r-1)*0.6)
	}
	if a.Strength > 0 {
		f.Loss = def * 0.012 * 1.3 * (c.attackShare(a) / math.Max(att, 1)) / a.Strength
	}
	f.OrgAfter = 100 - clamp(a.Fatigue+fatigueAttack-recoverFighting, 0, 100)

	pct := func(x float64) string { return fmt.Sprintf("%+.0f%%", (x-1)*100) }
	reg := c.Regions[t]
	if reg.Defence > 1.01 {
		f.Factors = append(f.Factors, "terrain "+pct(1/reg.Defence)+" (enemy holds it ×"+fmt.Sprintf("%.2f", reg.Defence)+")")
	}
	if lv := c.fortLevel(t); lv > 0 {
		f.Factors = append(f.Factors, fmt.Sprintf("fortifications %s (level %d)", pct(1/c.fortFactor(t)), lv))
	}
	if sp := c.spaceFactor(t); sp > 1.01 {
		eff := sp
		if !c.polish() {
			eff = 1 + (sp-1)*(1-mobileShare(c, group))
		}
		f.Factors = append(f.Factors, fmt.Sprintf("vast province: the defence ×%.2f", eff))
	}
	if d := depth[t]; d > 1 {
		f.Factors = append(f.Factors, "long supply lines "+pct(math.Pow(0.8, float64(d-1))))
	}
	if !c.polish() {
		if s := c.russianSeasons(t); s < 1 {
			f.Factors = append(f.Factors, "season (mud, winter) "+pct(s))
		}
	}
	if !a.Supplied {
		f.Factors = append(f.Factors, "cut off "+pct(0.7))
	}
	if a.Fatigue > 0 {
		f.Factors = append(f.Factors, fmt.Sprintf("organisation %.0f%%: %s", 100-a.Fatigue, pct(1-0.5*a.Fatigue/100)))
	}
	if a.Rested >= 1 {
		f.Factors = append(f.Factors, "prepared for a week "+pct(prepBonus))
	} else {
		f.Factors = append(f.Factors, "no preparation (rest a week: "+pct(prepBonus)+")")
	}
	if e := c.enemyEdge(w); e > 1.01 {
		f.Factors = append(f.Factors, fmt.Sprintf("enemy quality ×%.2f", e))
	} else if e < 0.99 {
		f.Factors = append(f.Factors, fmt.Sprintf("enemy quality ×%.2f", e))
	}
	f.Factors = append(f.Factors, fmt.Sprintf("enemy reserve: %.0f%% of its army stands ready to meet attacks", enemyReserve*100))
	f.Factors = append(f.Factors, "the enemy's strength is an intelligence estimate (±20%), allowing for how it will redeploy this week")
	switch {
	case f.Odds >= 2:
		f.Advice = "Good odds: it should fall within a week or two."
	case f.Odds >= 1.3:
		f.Advice = "Fair odds: it may take a few weeks of fighting."
	case f.Odds > 1.12:
		f.Advice = "Poor odds: a costly assault that rarely breaks through. Add armies or wait."
	default:
		f.Advice = "Hopeless: the attack will be thrown back. Concentrate more armies here."
	}
	if a.Fatigue > 60 {
		f.Advice += " The army is worn out: let it rest first."
	}
	return f
}

// ArmyViews lists the armies for the UI.
func (c *Campaign) ArmyViews() []ArmyView {
	out := []ArmyView{}
	var depth map[int]int
	for _, a := range c.Armies {
		a.Strength = c.armyStrength(a)
	}
	for _, a := range c.Armies {
		if a.Location <= 0 || a.Location >= len(c.Regions) {
			continue
		}
		reg := c.Regions[a.Location]
		v := ArmyView{Army: a, LocationName: reg.Name, X: reg.X, Y: reg.Y, AttackOptions: []int{},
			LandingOptions: c.landingOptions(a), AirdropOptions: c.airdropOptions(a), ShipOptions: c.shipOptions(a)}
		if a.Target > 0 && a.Target < len(c.Regions) {
			v.TargetName = c.Regions[a.Target].Name
		}
		for _, nb := range reg.Neighbours {
			if c.AtWar(c.regionController(nb)) {
				v.AttackOptions = append(v.AttackOptions, nb)
				if depth == nil {
					depth = c.depthFromPoland()
				}
				v.Forecasts = append(v.Forecasts, c.forecast(a, nb, depth))
			}
		}
		if !c.polish() {
			for _, t := range v.LandingOptions {
				v.Forecasts = append(v.Forecasts, c.landingForecast(a, t))
			}
		}
		out = append(out, v)
	}
	return out
}

// ForceEstimate is intelligence on an enemy concentration.
type ForceEstimate struct {
	Region   int     `json:"region"`
	Name     string  `json:"name"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	Strength float64 `json:"strength"` // estimate, ±20%
	Thrust   bool    `json:"thrust"`   // reported main effort
}

func (c *Campaign) enemyEstimates(w *War) []ForceEstimate {
	out := []ForceEstimate{}
	for _, t := range sortedIntKeys(w.forces) {
		noise := 0.8 + 0.4*float64((t*7919+c.Turn*104729)%1000)/1000
		reg := c.Regions[t]
		out = append(out, ForceEstimate{t, reg.Name, reg.X, reg.Y, math.Round(w.forces[t] * noise), containsInt(w.Thrusts, t)})
	}
	return out
}

// --- helpers -----------------------------------------------------------------------

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func sortedIntKeys[V any](m map[int]V) []int {
	out := make([]int, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Ints(out)
	return out
}

func containsInt(s []int, x int) bool {
	for _, v := range s {
		if v == x {
			return true
		}
	}
	return false
}

func ordinal(n int) string {
	suffix := "th"
	if n%100 < 11 || n%100 > 13 {
		switch n % 10 {
		case 1:
			suffix = "st"
		case 2:
			suffix = "nd"
		case 3:
			suffix = "rd"
		}
	}
	return itoa(n) + suffix
}
