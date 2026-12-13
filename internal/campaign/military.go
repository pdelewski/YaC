package campaign

import (
	"fmt"
	"math"
)

// UnitType is a kind of military formation.
type UnitType struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Branch    string  `json:"branch"`               // army, armour, air, navy
	Cost      float64 `json:"cost"`                 // mln zł to raise and equip
	Upkeep    float64 `json:"upkeep"`               // mln zł per month
	Power     float64 `json:"power"`                // base combat value
	TechBonus string  `json:"tech_bonus,omitempty"` // technology that raises its quality by 30%
	Requires  string  `json:"requires,omitempty"`   // technology needed to build it
}

// UnitTypes lists the formations that can be raised.
var UnitTypes = []UnitType{
	{"infantry", "Infantry division", "army", 30, 1.2, 60, "infantry_weapons", ""},
	{"cavalry", "Cavalry brigade", "army", 14, 0.6, 35, "", ""},
	{"armour", "Armoured brigade", "armour", 60, 2.0, 120, "tanks", ""},
	{"motorised", "Motorised brigade", "armour", 45, 1.6, 90, "motorisation", "automotive"},
	{"artillery", "Heavy artillery regiment", "army", 20, 0.6, 30, "anti_tank", ""},
	{"aa", "Anti-aircraft regiment", "army", 15, 0.4, 20, "anti_aircraft", ""},
	{"fighter", "Fighter squadron", "air", 12, 0.4, 25, "aviation", ""},
	{"bomber", "Bomber squadron", "air", 18, 0.6, 30, "aviation", "aviation"},
	{"destroyer", "Destroyer", "navy", 25, 0.5, 20, "", ""},
	{"submarine", "Submarine", "navy", 15, 0.3, 15, "", ""},
	{"carrier", "Aircraft carrier", "navy", 250, 5, 160, "radar", "naval_aviation"},
	{"jet_fighter", "Jet fighter wing", "air", 40, 1.0, 90, "satellites", "jet_propulsion"},
	{"helicopter", "Helicopter regiment", "air", 30, 0.8, 60, "", "helicopters"},
	{"mbt", "Tank brigade (MBT)", "armour", 90, 2.5, 220, "precision_weapons", "main_battle_tank"},
	{"missile", "Missile brigade", "army", 120, 2.0, 300, "precision_weapons", "ballistic_missiles"},
	{"paratroopers", "Airborne brigade", "army", 45, 1.2, 45, "", "aviation"},
}

var unitTypeByID = func() map[string]*UnitType {
	m := map[string]*UnitType{}
	for i := range UnitTypes {
		m[UnitTypes[i].ID] = &UnitTypes[i]
	}
	return m
}()

// Doctrines shape how the army fights.
var Doctrines = map[string]struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}{
	"defensive": {"Defensive", "Fortified lines and infantry: infantry, artillery and fortifications +15%."},
	"mobile":    {"Mobile warfare", "Manoeuvre with cavalry, armour and motorised troops: those +20%."},
	"mass":      {"Mass army", "Large trained reserves: reserves count 50% more, unit upkeep −10%."},
}

// BuildOrder is a unit in the production queue.
type BuildOrder struct {
	Unit     string  `json:"unit"`
	Progress float64 `json:"progress"` // mln zł spent
}

// Military is the player's armed forces.
type Military struct {
	Units          map[string]float64 `json:"units"`
	Queue          []BuildOrder       `json:"queue"`
	Reserves       float64            `json:"reserves"`       // trained reservists, millions
	TrainingShare  float64            `json:"training_share"` // share of free military money spent on training
	Stockpile      float64            `json:"stockpile"`      // spare equipment, mln zł (replaces war losses)
	Doctrine       string             `json:"doctrine"`
	DoctrineMonths int                `json:"doctrine_months"` // months left adapting to a new doctrine
	Upkeep         float64            `json:"upkeep"`          // last month
	Free           float64            `json:"free"`            // last month's money after upkeep
	Power          float64            `json:"power"`
	Nukes          int                `json:"nukes,omitempty"`      // atomic bombs ready
	NukeBuild      int                `json:"nuke_build,omitempty"` // months until the next bomb
}

func newMilitary() Military {
	return Military{
		Units: map[string]float64{
			"infantry": 30, "cavalry": 10, "armour": 0.5, "artillery": 4, "fighter": 20, "destroyer": 2,
		},
		Reserves:      1.0, // veterans of 1918–1920
		TrainingShare: 0.3,
		Doctrine:      "mobile",
	}
}

// unitQuality is the multiplier on a unit type's base power.
func (c *Campaign) unitQuality(ut *UnitType) float64 {
	m := &c.Military
	q := 1 + c.techModifiers().Military
	if ut.TechBonus != "" && c.Tech.Researched[ut.TechBonus] {
		q += 0.3
	}
	switch m.Doctrine {
	case "defensive":
		if ut.ID == "infantry" || ut.ID == "artillery" {
			q += 0.15
		}
	case "mobile":
		if ut.ID == "cavalry" || ut.Branch == "armour" {
			q += 0.2
		}
	}
	if m.DoctrineMonths > 0 {
		q *= 0.9
	}
	if (ut.Branch == "armour" || ut.Branch == "air") && c.Industry.Initialised && c.Industry.FuelFactor > 0 {
		q *= c.Industry.FuelFactor // tanks and aircraft without fuel
	}
	return q
}

// militaryPower computes the combat value of the armed forces.
func (c *Campaign) militaryPower() float64 {
	m := &c.Military
	p := 0.0
	for id, n := range m.Units {
		if ut := unitTypeByID[id]; ut != nil {
			p += n * ut.Power * c.unitQuality(ut)
		}
	}
	reserves := m.Reserves * 900 // reservists form new divisions on mobilisation
	if m.Doctrine == "mass" {
		reserves *= 1.5
	}
	return p + reserves + m.Stockpile*0.3
}

func (c *Campaign) militaryUpkeep() float64 {
	u := 0.0
	for id, n := range c.Military.Units {
		if ut := unitTypeByID[id]; ut != nil {
			u += n * ut.Upkeep
		}
	}
	if c.Military.Doctrine == "mass" {
		u *= 0.9
	}
	return u
}

// militaryTick spends the military budget: upkeep first, then training and
// the production queue. Too little money disbands units.
func (c *Campaign) militaryTick(budget float64, foreignShare float64) {
	m := &c.Military
	if m.Units == nil {
		*m = newMilitary()
	}
	if m.DoctrineMonths > 0 {
		m.DoctrineMonths--
	}
	m.Upkeep = c.militaryUpkeep()
	free := budget - m.Upkeep
	m.Free = free
	m.Reserves *= 1 - 0.003 // reservists age out

	if free < 0 {
		// Disband the most expensive formations first, a little each month.
		shortfall := -free
		for _, id := range []string{"armour", "motorised", "bomber", "destroyer", "infantry", "cavalry", "fighter", "artillery", "aa", "submarine"} {
			ut := unitTypeByID[id]
			if shortfall <= 0 || m.Units[id] <= 0 {
				continue
			}
			cut := math.Min(m.Units[id], shortfall/ut.Upkeep/6) // spread over ~6 months
			m.Units[id] -= cut
			shortfall -= cut * ut.Upkeep * 6
		}
		if c.Turn%6 == 0 {
			c.logf("warning", "The military budget does not cover upkeep (%.1f mln zł/month): units are being disbanded.", m.Upkeep)
		}
		return
	}

	training := free * m.TrainingShare
	m.Reserves += training * 0.001 // 1 mln zł trains about 1,000 reservists
	free -= training

	// Equipment bought abroad (arms-purchase condition) is a bit better.
	efficiency := 1 + 0.1*foreignShare
	// Domestic factories set the pace; what they cannot make is bought
	// abroad at a premium — in peacetime, or overland in wartime.
	limited := c.Industry.Initialised
	capLeft := map[string]float64{}
	for b, v := range c.Industry.Capacity {
		capLeft[b] = v
	}
	c.Industry.CapacityUsed = map[string]float64{}
	c.Industry.ArmsImports = 0
	importShare := c.Industry.ImportAccess
	const importPremium = 1.4
	kept := m.Queue[:0]
	for i := range m.Queue {
		o := m.Queue[i]
		ut := unitTypeByID[o.Unit]
		if free > 0.001 {
			need := ut.Cost - o.Progress
			dom := math.Min(need, free*efficiency)
			if limited {
				dom = math.Min(dom, capLeft[ut.Branch])
				capLeft[ut.Branch] -= dom
				c.Industry.CapacityUsed[ut.Branch] += dom
			}
			o.Progress += dom
			free -= dom / efficiency
			if limited && o.Progress < ut.Cost-1e-9 && importShare > 0 {
				// Abroad: the open market is limited too.
				budget := free * importShare
				buy := math.Min(ut.Cost-o.Progress, budget/importPremium)
				o.Progress += buy
				free -= buy * importPremium
				c.Industry.ArmsImports += buy * importPremium
			}
		}
		if o.Progress >= ut.Cost-1e-9 {
			m.Units[o.Unit]++
			c.logf("military", "New formation ready: %s.", ut.Name)
			continue
		}
		kept = append(kept, o)
	}
	m.Queue = kept
	m.Stockpile += free // unspent money buys spare equipment
	m.Stockpile *= 1 - 0.005
}

// QueueUnit adds formations to the production queue.
func (c *Campaign) QueueUnit(id string, count int) error {
	ut := unitTypeByID[id]
	if ut == nil {
		return &ActionError{"Unknown unit type."}
	}
	if ut.Requires != "" && !c.Tech.Researched[ut.Requires] {
		return &ActionError{fmt.Sprintf("%s requires %s.", ut.Name, techByID[ut.Requires].Name)}
	}
	if count < 1 || count > 20 || len(c.Military.Queue)+count > 40 {
		return &ActionError{"The production queue holds at most 40 orders."}
	}
	for i := 0; i < count; i++ {
		c.Military.Queue = append(c.Military.Queue, BuildOrder{Unit: id})
	}
	return nil
}

// DequeueUnit removes an order from the queue (money already spent is lost).
func (c *Campaign) DequeueUnit(index int) error {
	q := c.Military.Queue
	if index < 0 || index >= len(q) {
		return &ActionError{"No such order."}
	}
	c.Military.Queue = append(q[:index], q[index+1:]...)
	return nil
}

// DisbandUnit removes formations to save upkeep.
func (c *Campaign) DisbandUnit(id string, count int) error {
	if c.Military.Units[id] < float64(count) || count < 1 {
		return &ActionError{"Not enough formations of that type."}
	}
	c.Military.Units[id] -= float64(count)
	c.Military.Reserves += float64(count) * 0.01 // soldiers go to the reserve
	return nil
}

// SetMilitaryPolicy changes doctrine and the training share.
func (c *Campaign) SetMilitaryPolicy(doctrine string, training float64) error {
	if _, ok := Doctrines[doctrine]; !ok {
		return &ActionError{"Unknown doctrine."}
	}
	if training < 0 || training > 1 {
		return &ActionError{"Training share must be between 0 and 100%."}
	}
	m := &c.Military
	if doctrine != m.Doctrine {
		m.Doctrine = doctrine
		m.DoctrineMonths = 12
		c.logf("military", "New military doctrine: %s. The army needs about a year to adapt.", Doctrines[doctrine].Name)
	}
	m.TrainingShare = training
	return nil
}

// ---- Arms market -----------------------------------------------------------

// ArmsOffer is equipment or a licence a nation is willing to sell.
type ArmsOffer struct {
	Item  string  `json:"item"`  // unit type or technology ID
	Price float64 `json:"price"` // per unit, or for the licence
	From  int     `json:"from"`  // first year available
}

// ArmsCatalog lists what each nation sells: units (AgreementArms) and
// production licences (AgreementLicence).
var ArmsCatalog = map[string]struct {
	Units    []ArmsOffer `json:"units"`
	Licences []ArmsOffer `json:"licences"`
}{
	"FRA": {[]ArmsOffer{{"armour", 55, 1921}, {"fighter", 13, 1921}, {"bomber", 17, 1925}, {"artillery", 18, 1921}},
		[]ArmsOffer{{"tanks", 350, 1925}, {"motorisation", 300, 1930}}},
	"GBR": {[]ArmsOffer{{"fighter", 14, 1921}, {"destroyer", 24, 1921}, {"bomber", 18, 1930}},
		[]ArmsOffer{{"aviation", 300, 1925}, {"radar", 500, 1938}}},
	"ITA": {[]ArmsOffer{{"fighter", 12, 1921}, {"bomber", 16, 1925}, {"submarine", 13, 1921}}, []ArmsOffer{{"aviation", 280, 1928}}},
	"CZE": {[]ArmsOffer{{"infantry", 26, 1921}, {"armour", 50, 1930}, {"artillery", 17, 1921}}, []ArmsOffer{{"anti_tank", 220, 1930}}},
	"SWE": {[]ArmsOffer{{"aa", 13, 1932}}, []ArmsOffer{{"anti_aircraft", 180, 1932}}},
	"USA": {[]ArmsOffer{{"fighter", 13, 1921}, {"motorised", 40, 1930}}, []ArmsOffer{{"automotive", 320, 1924}, {"mass_production", 450, 1928}}},
	"GER": {[]ArmsOffer{{"armour", 55, 1935}, {"fighter", 12, 1935}}, []ArmsOffer{{"chemistry", 260, 1926}, {"synthetic_fuel", 420, 1934}}},
	"SOV": {[]ArmsOffer{{"armour", 45, 1932}}, []ArmsOffer{}},
}

func (c *Campaign) armsOffer(partner, item string, licence bool) *ArmsOffer {
	cat, ok := ArmsCatalog[partner]
	if !ok {
		return nil
	}
	list := cat.Units
	if licence {
		list = cat.Licences
	}
	for i := range list {
		if list[i].Item == item && c.Date.Year >= list[i].From {
			return &list[i]
		}
	}
	return nil
}

// deliverArms applies a signed arms or licence agreement.
func (c *Campaign) deliverArms(a *Agreement) {
	switch a.Type {
	case AgreementArms:
		c.Military.Units[a.Terms.Sector] += float64(a.Terms.Quantity)
		c.logf("military", "Delivered from %s: %d × %s.", c.Nations[a.Partner].Name, a.Terms.Quantity, unitTypeByID[a.Terms.Sector].Name)
	case AgreementLicence:
		t := techByID[a.Terms.Sector]
		c.Tech.Progress[t.ID] += t.Cost * 0.7
		if c.Tech.Progress[t.ID] >= t.Cost {
			c.Tech.Progress[t.ID] = t.Cost - 1 // finishes when researched next month
		}
		c.logf("research", "Licence bought from %s: %s (70%% of the research done).", c.Nations[a.Partner].Name, t.Name)
	}
}
