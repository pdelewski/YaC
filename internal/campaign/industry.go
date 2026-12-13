package campaign

import (
	"fmt"
	"math"
	"sort"
)

// Industry: specific plants in provinces, the raw materials and goods they
// exchange, and the production capacity they give the armed forces.
//
// Goods are abstract units per month. Mines and wells extract raw materials
// where the province has them; power plants, steelworks and refineries turn
// them into power, steel and fuel; factories and armament works consume
// steel and power. In peacetime shortages are imported and surpluses
// exported (money); in wartime trade is cut, and plants without inputs or
// in occupied provinces stand still.

// Goods.
const (
	GoodCoal  = "coal"
	GoodOre   = "ore"
	GoodOil   = "oil"
	GoodSteel = "steel"
	GoodFuel  = "fuel"
	GoodPower = "power"
)

// GoodNames and world prices (mln zł per unit).
var Goods = []struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"` // 0 = cannot be traded
}{
	{GoodCoal, "Coal", 0.6}, {GoodOre, "Iron ore", 0.8}, {GoodOil, "Crude oil", 1.5},
	{GoodSteel, "Steel", 2.5}, {GoodFuel, "Fuel", 2.5}, {GoodPower, "Electricity", 0},
}

func goodPrice(g string) float64 {
	for _, x := range Goods {
		if x.ID == g {
			return x.Price
		}
	}
	return 0
}

// PlantType is a kind of industrial installation (per level).
type PlantType struct {
	ID       string             `json:"id"`
	Name     string             `json:"name"`
	Resource string             `json:"resource,omitempty"` // province must have it
	Tech     string             `json:"tech,omitempty"`     // technology needed
	Inputs   map[string]float64 `json:"inputs,omitempty"`
	Outputs  map[string]float64 `json:"outputs,omitempty"`
	Branch   string             `json:"branch,omitempty"` // military production capacity: army, armour, air, navy
	Capacity float64            `json:"capacity,omitempty"`
	Capital  float64            `json:"capital"`  // added to the capital stock when a level is completed
	Industry float64            `json:"industry"` // province share of national industry per level
	Stage    int                `json:"-"`        // 0 extraction, 1 power, 2 processing, 3 manufacturing
}

// PlantTypes: one project builds one level.
var PlantTypes = []PlantType{
	{ID: "coal_mine", Name: "Coal mine", Resource: "coal", Outputs: map[string]float64{GoodCoal: 3}, Capital: 150, Industry: 0.01},
	{ID: "iron_mine", Name: "Iron ore mine", Resource: "iron", Outputs: map[string]float64{GoodOre: 2}, Capital: 100, Industry: 0.005},
	{ID: "oil_wells", Name: "Oil wells", Resource: "oil", Outputs: map[string]float64{GoodOil: 2}, Capital: 120, Industry: 0.005},
	{ID: "power", Name: "Power plant", Inputs: map[string]float64{GoodCoal: 1}, Outputs: map[string]float64{GoodPower: 3}, Capital: 250, Stage: 1},
	{ID: "steelworks", Name: "Steelworks", Inputs: map[string]float64{GoodCoal: 2, GoodOre: 2, GoodPower: 1},
		Outputs: map[string]float64{GoodSteel: 2}, Capital: 350, Industry: 0.02, Stage: 2},
	{ID: "refinery", Name: "Oil refinery", Inputs: map[string]float64{GoodOil: 2, GoodPower: 0.5},
		Outputs: map[string]float64{GoodFuel: 2}, Capital: 150, Industry: 0.005, Stage: 2},
	{ID: "synthetic_fuel", Name: "Synthetic fuel plant", Tech: "synthetic_fuel", Inputs: map[string]float64{GoodCoal: 4, GoodPower: 1},
		Outputs: map[string]float64{GoodFuel: 2}, Capital: 200, Industry: 0.01, Stage: 2},
	{ID: "industry", Name: "Industrial plant", Inputs: map[string]float64{GoodSteel: 0.5, GoodPower: 1}, Capital: 450, Industry: 0.02, Stage: 3},
	{ID: "arms_works", Name: "Armament works", Inputs: map[string]float64{GoodSteel: 1, GoodPower: 0.5},
		Branch: "army", Capacity: 6, Capital: 150, Industry: 0.01, Stage: 3},
	{ID: "vehicle_works", Name: "Vehicle & tank works", Inputs: map[string]float64{GoodSteel: 1.5, GoodPower: 0.5},
		Branch: "armour", Capacity: 6, Capital: 200, Industry: 0.01, Stage: 3},
	{ID: "aircraft_works", Name: "Aircraft works", Inputs: map[string]float64{GoodSteel: 0.5, GoodPower: 1},
		Branch: "air", Capacity: 6, Capital: 150, Industry: 0.01, Stage: 3},
	{ID: "shipyard", Name: "Shipyard", Inputs: map[string]float64{GoodSteel: 1.5, GoodPower: 0.5},
		Branch: "navy", Capacity: 6, Capital: 200, Industry: 0.01, Stage: 3},
}

var plantTypeByID = func() map[string]*PlantType {
	m := map[string]*PlantType{}
	for i := range PlantTypes {
		m[PlantTypes[i].ID] = &PlantTypes[i]
	}
	return m
}()

// plants1921: Upper Silesia and the Dąbrowa basin, the Borysław oil field,
// Warsaw and Łódź industry, Cegielski in Poznań, the arms works of Warsaw
// and Skarżysko.
var plants1921 = map[string]map[string]int{
	"Silesian Voivodeship":    {"coal_mine": 4, "iron_mine": 1, "steelworks": 2, "power": 2, "industry": 1},
	"Kielce Voivodeship":      {"coal_mine": 2, "iron_mine": 1, "steelworks": 1, "arms_works": 1},
	"Kraków Voivodeship":      {"coal_mine": 1, "power": 1},
	"Lwów Voivodeship":        {"oil_wells": 1, "refinery": 1},
	"Stanisławów Voivodeship": {"oil_wells": 1},
	"Warsaw Voivodeship":      {"arms_works": 1, "power": 1, "industry": 1},
	"Łódź Voivodeship":        {"industry": 2, "power": 1},
	"Poznań Voivodeship":      {"vehicle_works": 1, "industry": 1},
}

// cop1936: the Central Industrial Region.
var cop1936 = map[string]map[string]int{
	"Lwów Voivodeship":   {"steelworks": 1, "power": 1}, // Stalowa Wola, Rożnów
	"Kraków Voivodeship": {"aircraft_works": 1},         // Mielec
	"Kielce Voivodeship": {"arms_works": 1},             // Starachowice, Pionki
}

// Relocation is a plant level being moved by rail.
type Relocation struct {
	Type       string `json:"type"`
	From       int    `json:"from"`
	To         int    `json:"to"`
	MonthsLeft int    `json:"months_left"`
}

// IndustryState is last month's industrial balance.
type IndustryState struct {
	Initialised  bool                   `json:"initialised"`
	Goods        map[string]*GoodStatus `json:"goods"`
	Capacity     map[string]float64     `json:"capacity"`      // military production, mln zł/month by branch
	CapacityUsed map[string]float64     `json:"capacity_used"` // last month
	Working      map[string]float64     `json:"working"`       // input satisfaction by plant type
	FuelFactor   float64                `json:"fuel_factor"`   // armour and aircraft effectiveness
	Shortage     float64                `json:"shortage"`      // manufacturing idle share
	ImportAccess float64                `json:"import_access"` // share of shortages that can be imported
	Trade        float64                `json:"trade"`         // mln zł/month, exports − imports
	Baseline     float64                `json:"baseline"`      // the 1921 trade (already in the economy)
	Relocations  []Relocation           `json:"relocations"`
	ArmsImports  float64                `json:"arms_imports"` // last month, mln zł spent abroad on the queue
}

// GoodStatus is a good's monthly balance.
type GoodStatus struct {
	Production  float64 `json:"production"`
	Demand      float64 `json:"demand"`
	Imports     float64 `json:"imports"`
	Exports     float64 `json:"exports"`
	Satisfied   float64 `json:"satisfied"` // share of demand met
	MilitaryUse float64 `json:"military_use,omitempty"`
}

func (c *Campaign) initIndustry() {
	for _, p := range c.Provinces {
		p.Plants = map[string]int{}
		for t, n := range plants1921[p.Name] {
			p.Plants[t] = n
		}
	}
	c.Industry = IndustryState{Initialised: true, FuelFactor: 1, ImportAccess: 1}
	c.industryTick()
	c.Industry.Baseline = c.Industry.Trade
}

// importAccess: blockade in wartime. Imports come only overland through
// friendly neighbours not at war (Romania above all).
func (c *Campaign) importAccess() float64 {
	if len(c.Wars) == 0 {
		return 1
	}
	if c.japanPlayed() {
		return c.japanImports()
	}
	access := 0.0
	for _, id := range []string{"ROU", "LVA", "CZE", "HUN", "LTU", "SOV"} {
		if c.Nations[id] == nil || c.controller(id) != id || c.AtWar(id) || c.aiAtWar(id) {
			continue
		}
		if c.allied(c.me(), id) || c.Nations[id].Relations > 20 {
			if id == "SOV" {
				access += 0.4
			} else {
				access += 0.15
			}
		}
	}
	return math.Min(0.5, access) + c.seaLane()
}

// activePlants: plant levels in provinces Poland holds.
func (c *Campaign) activePlants() map[string]float64 {
	out := map[string]float64{}
	for _, p := range c.Provinces {
		if p.Ceded || c.regionController(p.Region) != c.me() {
			continue
		}
		for t, n := range p.Plants {
			out[t] += float64(n)
		}
	}
	return out
}

// militaryFuelDemand: tanks, motorised troops and aircraft burn fuel.
func (c *Campaign) militaryFuelDemand() float64 {
	d := 0.0
	for id, n := range c.Military.Units {
		ut := unitTypeByID[id]
		if ut == nil {
			continue
		}
		switch ut.Branch {
		case "armour":
			d += 0.15 * n
		case "air":
			d += 0.03 * n
		case "navy":
			d += 0.1 * n
		}
	}
	if len(c.Wars) > 0 {
		d *= 2.5 // in combat
	}
	return d
}

// industryTick computes the month's balance of goods, plant activity,
// military capacity and raw-material trade.
func (c *Campaign) industryTick() {
	ind := &c.Industry
	if ind.Goods == nil {
		ind.Goods = map[string]*GoodStatus{}
	}
	plants := c.activePlants()
	access := c.importAccess()
	exportOK := len(c.Wars) == 0
	ind.ImportAccess = access
	goods := map[string]*GoodStatus{}
	for _, g := range Goods {
		goods[g.ID] = &GoodStatus{Satisfied: 1}
	}
	// Civilian fuel use grows with the economy (cars, lorries, tractors).
	civFuel := 0.5 + 0.5*c.Player().GDP/16000
	goods[GoodFuel].Demand += civFuel
	goods[GoodFuel].MilitaryUse = c.militaryFuelDemand()
	goods[GoodFuel].Demand += goods[GoodFuel].MilitaryUse
	for t, n := range plants {
		for g, q := range plantTypeByID[t].Inputs {
			goods[g].Demand += q * n
		}
	}
	working := map[string]float64{}
	ratio := func(g string) float64 { return goods[g].Satisfied }
	settle := func(g string) {
		gs := goods[g]
		price := goodPrice(g)
		if gs.Production >= gs.Demand {
			if exportOK && price > 0 {
				gs.Exports = gs.Production - gs.Demand
			}
		} else if price > 0 {
			gs.Imports = (gs.Demand - gs.Production) * c.goodAccess(g, access)
		}
		if gs.Demand > 0 {
			gs.Satisfied = math.Min(1, (gs.Production+gs.Imports)/gs.Demand)
		}
	}
	// Work through the stages: extraction, power, processing, manufacturing.
	types := make([]*PlantType, 0, len(PlantTypes))
	for i := range PlantTypes {
		types = append(types, &PlantTypes[i])
	}
	sort.SliceStable(types, func(i, j int) bool { return types[i].Stage < types[j].Stage })
	settled := map[string]bool{}
	stage := -1
	for _, pt := range types {
		if pt.Stage != stage {
			// Goods consumed from here on are complete: everything producing
			// them belongs to earlier stages.
			stage = pt.Stage
			for _, g := range Goods {
				if !settled[g.ID] && producedBefore(g.ID, stage) {
					settle(g.ID)
					settled[g.ID] = true
				}
			}
		}
		w := 1.0
		for g := range pt.Inputs {
			w = math.Min(w, ratio(g))
		}
		working[pt.ID] = w
		for g, q := range pt.Outputs {
			goods[g].Production += q * plants[pt.ID] * w
		}
	}
	for _, g := range Goods {
		if !settled[g.ID] {
			settle(g.ID)
		}
	}
	ind.Goods = goods
	ind.Working = working

	// Military production capacity.
	ind.Capacity = map[string]float64{}
	for t, n := range plants {
		pt := plantTypeByID[t]
		if pt.Branch != "" {
			ind.Capacity[pt.Branch] += pt.Capacity * n * working[t] * (1 + c.techModifiers().Industry)
		}
	}
	// Fuel: the army comes after essential civilian use.
	fuel := goods[GoodFuel]
	ind.FuelFactor = 1
	if fuel.MilitaryUse > 0 {
		left := fuel.Production + fuel.Imports - civFuel
		ind.FuelFactor = clamp(left/fuel.MilitaryUse, 0.3, 1)
	}
	// Idle manufacturing (wartime output loss).
	mf, total := 0.0, 0.0
	for t, n := range plants {
		if pt := plantTypeByID[t]; pt.Stage == 3 {
			mf += n * (1 - working[t])
			total += n
		}
	}
	ind.Shortage = 0
	if total > 0 {
		ind.Shortage = mf / total
	}
	ind.Trade = 0
	for _, g := range Goods {
		gs := goods[g.ID]
		ind.Trade += (gs.Exports - gs.Imports) * g.Price
	}
}

// producedBefore: is good g produced only by plants of stages < stage?
func producedBefore(g string, stage int) bool {
	for _, pt := range PlantTypes {
		if _, ok := pt.Outputs[g]; ok && pt.Stage >= stage {
			return false
		}
	}
	return true
}

// rawTradeBalance is the budget line: raw-material trade compared with 1921
// (the 1921 trade is already part of the economy's output).
func (c *Campaign) rawTradeBalance() float64 {
	if !c.Industry.Initialised {
		return 0
	}
	return c.Industry.Trade - c.Industry.Baseline
}

// plantAllowed checks whether a plant level can be built in a province.
func (c *Campaign) plantAllowed(p *Province, typ string) string {
	pt := plantTypeByID[typ]
	if pt == nil {
		return ""
	}
	if pt.Resource != "" && !contains(p.Resources, pt.Resource) {
		return "no " + pt.Resource + " here"
	}
	if pt.Tech != "" && !c.Tech.Researched[pt.Tech] {
		return "needs " + techByID[pt.Tech].Name
	}
	if typ == "shipyard" && !p.Coastal {
		return "no coast"
	}
	if p.Plants[typ] >= 6 {
		return "max level"
	}
	return ""
}

// addPlant completes a plant level.
func (c *Campaign) addPlant(p *Province, typ string, capital bool) {
	pt := plantTypeByID[typ]
	if p.Plants == nil {
		p.Plants = map[string]int{}
	}
	p.Plants[typ]++
	p.Industry += pt.Industry
	c.normaliseIndustry()
	if capital {
		c.Player().Capital += pt.Capital
	}
}

// RelocatePlant moves one level of a plant to another province by rail
// (three months, 30% of its cost; the plant stands idle meanwhile).
func (c *Campaign) RelocatePlant(from int, typ string, to int) error {
	src, dst := c.Province(from), c.Province(to)
	pt := plantTypeByID[typ]
	if src == nil || dst == nil || pt == nil || from == to {
		return &ActionError{"Choose a plant and another Polish province."}
	}
	if src.Plants[typ] < 1 {
		return &ActionError{"There is no such plant in " + src.Name + "."}
	}
	if c.regionController(from) != c.me() || c.regionController(to) != c.me() || dst.Ceded {
		return &ActionError{"Both provinces must be in Polish hands."}
	}
	if pt.Resource != "" {
		return &ActionError{"Mines and wells cannot be moved."}
	}
	if why := c.plantAllowed(dst, typ); why != "" {
		return &ActionError{fmt.Sprintf("Cannot rebuild in %s: %s.", dst.Name, why)}
	}
	cost := c.projectTypeCost(typ) * 0.3
	n := c.Player()
	n.Treasury -= cost
	src.Plants[typ]--
	src.Industry = math.Max(0, src.Industry-pt.Industry)
	c.normaliseIndustry()
	c.Industry.Relocations = append(c.Industry.Relocations, Relocation{Type: typ, From: from, To: to, MonthsLeft: 3})
	c.logf("economy", "Evacuating a %s from %s to %s (%.0f mln zł).", pt.Name, src.Name, dst.Name, cost)
	return nil
}

func (c *Campaign) projectTypeCost(typ string) float64 {
	if pt := projectTypeByID[typ]; pt != nil {
		return pt.Cost
	}
	return 150
}

// relocationsTick: plants in transit arrive (or are lost with the province).
func (c *Campaign) relocationsTick() {
	kept := c.Industry.Relocations[:0]
	for _, r := range c.Industry.Relocations {
		r.MonthsLeft--
		if r.MonthsLeft > 0 {
			kept = append(kept, r)
			continue
		}
		dst := c.Province(r.To)
		if dst == nil || c.regionController(r.To) != c.me() {
			c.logf("warning", "The evacuated %s was lost on the way.", plantTypeByID[r.Type].Name)
			continue
		}
		c.addPlant(dst, r.Type, false)
		c.logf("economy", "The %s is working again in %s.", plantTypeByID[r.Type].Name, dst.Name)
	}
	c.Industry.Relocations = kept
}

// monthlyIndustry: run every turn before the economy.
func (c *Campaign) monthlyIndustry() {
	if len(c.Provinces) == 0 {
		return
	}
	if !c.Industry.Initialised {
		c.initIndustry()
	}
	c.relocationsTick()
	c.industryTick()
}

// PlantView lists a province's plants for the UI.
type PlantView struct {
	Type    string  `json:"type"`
	Name    string  `json:"name"`
	Level   int     `json:"level"`
	Working float64 `json:"working"`
}

// PlantsOf lists a province's plants.
func (c *Campaign) PlantsOf(p *Province) []PlantView {
	out := []PlantView{}
	for _, pt := range PlantTypes {
		if n := p.Plants[pt.ID]; n > 0 {
			w := c.Industry.Working[pt.ID]
			if c.regionController(p.Region) != c.me() {
				w = 0
			}
			out = append(out, PlantView{pt.ID, pt.Name, n, w})
		}
	}
	return out
}
