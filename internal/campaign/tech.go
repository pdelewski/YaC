package campaign

import "strings"

// TechModifiers are the summed effects of researched technologies.
type TechModifiers struct {
	Productivity   float64 `json:"productivity"`
	Industry       float64 `json:"industry"`
	Infrastructure float64 `json:"infrastructure"`
	Education      float64 `json:"education"`
	Integration    float64 `json:"integration"`
	TaxEfficiency  float64 `json:"tax_efficiency"`
	Research       float64 `json:"research"`
	Military       float64 `json:"military"`
	Stability      float64 `json:"stability"`
}

func (m *TechModifiers) add(o TechModifiers) {
	m.Productivity += o.Productivity
	m.Industry += o.Industry
	m.Infrastructure += o.Infrastructure
	m.Education += o.Education
	m.Integration += o.Integration
	m.TaxEfficiency += o.TaxEfficiency
	m.Research += o.Research
	m.Military += o.Military
	m.Stability += o.Stability
}

// Tech is a technology in the tree.
type Tech struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Branch      string   `json:"branch"` // industry, agriculture, infrastructure, science, military
	Description string   `json:"description"`
	Cost        float64  `json:"cost"`
	Prereqs     []string `json:"prereqs"`
	// World-knowledge gate: cannot be researched before this date anywhere.
	GateYear  int `json:"gate_year,omitempty"`
	GateMonth int `json:"gate_month,omitempty"`
	// Requires is a special requirement such as "trade:CZE" (an active trade
	// treaty with Czechoslovakia, for uranium ore).
	Requires string        `json:"requires,omitempty"`
	Effects  TechModifiers `json:"effects"`
	Unlocks  string        `json:"unlocks,omitempty"` // capability description
}

// TechState is the player's research progress.
type TechState struct {
	Researched map[string]bool    `json:"researched"`
	Progress   map[string]float64 `json:"progress"`
	Current    string             `json:"current"`
	Pool       float64            `json:"pool"` // unspent research points
	LastPoints float64            `json:"last_points"`
}

// Techs is the technology tree, in display order.
var Techs = []Tech{
	// Industry
	{ID: "electrification", Name: "Electrification", Branch: "industry", Cost: 600,
		Description: "Power stations and electric motors in factories.",
		Effects:     TechModifiers{Productivity: 0.03, Industry: 0.05}},
	{ID: "steel", Name: "Modern Steelmaking", Branch: "industry", Cost: 900, Prereqs: []string{"electrification"},
		Description: "Open-hearth and electric furnaces; the base of heavy industry.",
		Effects:     TechModifiers{Productivity: 0.03, Industry: 0.10}},
	{ID: "chemistry", Name: "Chemical Industry", Branch: "industry", Cost: 900,
		Description: "Nitrogen works (Mościce), dyes, explosives.",
		Effects:     TechModifiers{Productivity: 0.02, Industry: 0.05, Military: 0.03}},
	{ID: "automotive", Name: "Automotive Industry", Branch: "industry", Cost: 1200, Prereqs: []string{"steel"},
		Description: "Licence and domestic production of trucks and engines.",
		Effects:     TechModifiers{Productivity: 0.03, Industry: 0.05}},
	{ID: "synthetic_fuel", Name: "Synthetic Fuels", Branch: "industry", Cost: 1800, Prereqs: []string{"chemistry"},
		Description: "Fuel from coal: independence from imported oil.",
		Effects:     TechModifiers{Productivity: 0.01, Military: 0.05}},
	{ID: "mass_production", Name: "Mass Production", Branch: "industry", Cost: 2000, Prereqs: []string{"automotive"},
		Description: "Assembly lines and standardised parts.",
		Effects:     TechModifiers{Productivity: 0.05, Industry: 0.15, Military: 0.05}},

	// Agriculture
	{ID: "land_consolidation", Name: "Land Reform & Consolidation", Branch: "agriculture", Cost: 500,
		Description: "Merging scattered plots and parcelling large estates.",
		Effects:     TechModifiers{Productivity: 0.03, Stability: 4}},
	{ID: "fertilisers", Name: "Artificial Fertilisers", Branch: "agriculture", Cost: 800, Prereqs: []string{"chemistry"},
		Description: "Higher yields from Polish soil.",
		Effects:     TechModifiers{Productivity: 0.04, Stability: 2}},
	{ID: "mechanised_farming", Name: "Mechanised Agriculture", Branch: "agriculture", Cost: 1200, Prereqs: []string{"automotive", "land_consolidation"},
		Description: "Tractors free labour for industry.",
		Effects:     TechModifiers{Productivity: 0.05}},

	// Infrastructure
	{ID: "rail_unification", Name: "Railway Unification", Branch: "infrastructure", Cost: 400,
		Description: "One railway system out of three partitions' networks.",
		Effects:     TechModifiers{Integration: 0.5, Infrastructure: 0.1}},
	{ID: "port_engineering", Name: "Modern Port Engineering", Branch: "infrastructure", Cost: 700,
		Description: "Deep-water harbour construction: Gdynia.",
		Effects:     TechModifiers{Productivity: 0.02, Infrastructure: 0.1}},
	{ID: "power_grid", Name: "National Power Grid", Branch: "infrastructure", Cost: 900, Prereqs: []string{"electrification"},
		Description: "High-voltage lines connecting regions.",
		Effects:     TechModifiers{Productivity: 0.03, Infrastructure: 0.2}},
	{ID: "radio", Name: "Radio Broadcasting", Branch: "infrastructure", Cost: 600,
		Description: "National radio: news, propaganda, education.",
		Effects:     TechModifiers{Integration: 0.3, Education: 0.1, Stability: 2}},
	{ID: "modern_administration", Name: "Modern Public Administration", Branch: "infrastructure", Cost: 700,
		Description: "Unified law, statistics office, efficient tax collection.",
		Effects:     TechModifiers{TaxEfficiency: 0.08, Integration: 0.3}},

	// Science
	{ID: "university_reform", Name: "University Reform", Branch: "science", Cost: 500,
		Description: "New universities and technical schools; scholarships abroad.",
		Effects:     TechModifiers{Research: 0.15, Education: 0.2}},
	{ID: "modern_physics", Name: "Modern Physics", Branch: "science", Cost: 800, Prereqs: []string{"university_reform"},
		Description: "Quantum theory and atomic structure.",
		Effects:     TechModifiers{Research: 0.05}},
	{ID: "radiochemistry", Name: "Radiochemistry", Branch: "science", Cost: 1500, Prereqs: []string{"modern_physics"},
		Description: "Building on Maria Skłodowska-Curie's work on radioactivity.",
		Effects:     TechModifiers{Research: 0.05}},
	{ID: "cryptology", Name: "Mathematical Cryptology", Branch: "science", Cost: 600, Prereqs: []string{"university_reform"},
		Description: "Mathematicians instead of linguists in the Cipher Bureau.",
		Effects:     TechModifiers{Military: 0.02}},
	{ID: "enigma", Name: "Enigma Decryption", Branch: "science", Cost: 1500, Prereqs: []string{"cryptology"}, GateYear: 1928, GateMonth: 1,
		Description: "Reading German military traffic.",
		Effects:     TechModifiers{Military: 0.08}, Unlocks: "Intelligence on German plans (diplomacy & war, later phases)"},
	{ID: "electronics", Name: "Electronics", Branch: "science", Cost: 1200, Prereqs: []string{"radio", "modern_physics"},
		Description: "Vacuum tubes, radio engineering, measurement.",
		Effects:     TechModifiers{Productivity: 0.02, Research: 0.05}},
	{ID: "radar", Name: "Radar", Branch: "science", Cost: 2500, Prereqs: []string{"electronics"}, GateYear: 1935, GateMonth: 1,
		Description: "Radio detection of aircraft.",
		Effects:     TechModifiers{Military: 0.08}},
	{ID: "jet_propulsion", Name: "Jet Propulsion", Branch: "science", Cost: 3000, Prereqs: []string{"steel", "modern_physics"}, GateYear: 1937, GateMonth: 1,
		Description: "Turbojet engines.",
		Effects:     TechModifiers{Military: 0.06}},
	{ID: "fission", Name: "Nuclear Fission", Branch: "science", Cost: 2500, Prereqs: []string{"radiochemistry"}, GateYear: 1938, GateMonth: 12,
		Description: "Splitting the uranium nucleus (discovered in December 1938).",
		Effects:     TechModifiers{Research: 0.05}},
	{ID: "enrichment", Name: "Uranium Enrichment", Branch: "science", Cost: 6000, Prereqs: []string{"fission", "chemistry"}, Requires: "trade:CZE",
		Description: "Separating U-235. Needs uranium ore: Czechoslovak Jáchymov mines (trade treaty).",
		Effects:     TechModifiers{}},
	{ID: "reactor", Name: "Nuclear Reactor", Branch: "science", Cost: 5000, Prereqs: []string{"fission", "electronics"},
		Description: "Controlled chain reaction; plutonium production.",
		Effects:     TechModifiers{Productivity: 0.02}},
	{ID: "nuclear_weapon", Name: "Nuclear Weapon", Branch: "science", Cost: 10000, Prereqs: []string{"enrichment", "reactor"},
		Description: "An atomic bomb. Changes every calculation of Poland's neighbours.",
		Effects:     TechModifiers{Military: 0.5, Stability: 5}, Unlocks: "Nuclear deterrent"},

	// Military
	{ID: "infantry_weapons", Name: "Modern Infantry Weapons", Branch: "military", Cost: 600,
		Description: "Domestic rifles and machine guns (Radom, Warsaw).",
		Effects:     TechModifiers{Military: 0.05}},
	{ID: "anti_tank", Name: "Anti-Tank Weapons", Branch: "military", Cost: 900, Prereqs: []string{"steel", "infantry_weapons"},
		Description: "37 mm guns and the Ur anti-tank rifle.",
		Effects:     TechModifiers{Military: 0.08}},
	{ID: "anti_aircraft", Name: "Anti-Aircraft Artillery", Branch: "military", Cost: 1000, Prereqs: []string{"steel"},
		Description: "40 mm guns to contest enemy air power.",
		Effects:     TechModifiers{Military: 0.06}},
	{ID: "aviation", Name: "Modern Aviation", Branch: "military", Cost: 1500, Prereqs: []string{"electrification"},
		Description: "All-metal monoplanes: fighters and bombers (PZL).",
		Effects:     TechModifiers{Military: 0.08, Industry: 0.03}},
	{ID: "naval_aviation", Name: "Naval Aviation", Branch: "military", Cost: 1800, Prereqs: []string{"aviation"}, GateYear: 1922, GateMonth: 1,
		Description: "Flight decks, arresting wires and torpedo bombers: the aircraft carrier.",
		Effects:     TechModifiers{Military: 0.03}, Unlocks: "Aircraft carriers"},
	{ID: "tanks", Name: "Tank Design", Branch: "military", Cost: 1500, Prereqs: []string{"automotive"},
		Description: "Light and medium tanks of domestic design.",
		Effects:     TechModifiers{Military: 0.08}},
	{ID: "motorisation", Name: "Motorised Logistics", Branch: "military", Cost: 1200, Prereqs: []string{"automotive"},
		Description: "Trucks instead of horse-drawn supply columns.",
		Effects:     TechModifiers{Military: 0.06}},
	{ID: "radio_command", Name: "Radio Command Network", Branch: "military", Cost: 900, Prereqs: []string{"radio"},
		Description: "Radios down to battalion level.",
		Effects:     TechModifiers{Military: 0.05}},

	// --- After 1939 -------------------------------------------------------
	{ID: "motorways", Name: "Motorways", Branch: "infrastructure", Cost: 1500, Prereqs: []string{"automotive"}, GateYear: 1933, GateMonth: 1,
		Description: "Limited-access highways for trucks and cars.",
		Effects:     TechModifiers{Infrastructure: 0.08, Productivity: 0.02}},
	{ID: "rocketry", Name: "Rocketry", Branch: "military", Cost: 3000, Prereqs: []string{"chemistry", "jet_propulsion"}, GateYear: 1942, GateMonth: 1,
		Description: "Liquid-fuelled rockets.",
		Effects:     TechModifiers{Military: 0.05}},
	{ID: "computers", Name: "Electronic Computers", Branch: "science", Cost: 4000, Prereqs: []string{"electronics", "cryptology"}, GateYear: 1946, GateMonth: 1,
		Description: "Valve computers for science, ciphers and planning.",
		Effects:     TechModifiers{Research: 0.15, Productivity: 0.02}},
	{ID: "transistor", Name: "Transistor", Branch: "science", Cost: 3500, Prereqs: []string{"electronics", "modern_physics"}, GateYear: 1947, GateMonth: 12,
		Description: "Solid-state electronics.",
		Effects:     TechModifiers{Research: 0.05, Productivity: 0.02}},
	{ID: "helicopters", Name: "Helicopters", Branch: "military", Cost: 2500, Prereqs: []string{"aviation", "jet_propulsion"}, GateYear: 1946, GateMonth: 1,
		Description: "Rotary-wing aircraft for transport and fire support.",
		Effects:     TechModifiers{Military: 0.05}, Unlocks: "Helicopter regiments"},
	{ID: "ballistic_missiles", Name: "Ballistic Missiles", Branch: "military", Cost: 6000, Prereqs: []string{"rocketry", "computers"}, GateYear: 1950, GateMonth: 1,
		Description: "Guided missiles that no fighter can stop.",
		Effects:     TechModifiers{Military: 0.12}, Unlocks: "Missile brigades"},
	{ID: "thermonuclear", Name: "Thermonuclear Weapon", Branch: "science", Cost: 12000, Prereqs: []string{"nuclear_weapon", "computers"}, GateYear: 1952, GateMonth: 11,
		Description: "The hydrogen bomb.",
		Effects:     TechModifiers{Military: 0.3, Stability: 3}},
	{ID: "nuclear_power", Name: "Nuclear Power", Branch: "infrastructure", Cost: 6000, Prereqs: []string{"reactor", "power_grid"}, GateYear: 1954, GateMonth: 6,
		Description: "Atomic power stations.",
		Effects:     TechModifiers{Productivity: 0.04, Industry: 0.05}},
	{ID: "main_battle_tank", Name: "Main Battle Tank", Branch: "military", Cost: 4000, Prereqs: []string{"tanks", "mass_production"}, GateYear: 1955, GateMonth: 1,
		Description: "Heavy armour, stabilised guns.",
		Effects:     TechModifiers{Military: 0.08}, Unlocks: "Tank brigades"},
	{ID: "television", Name: "Television", Branch: "infrastructure", Cost: 2500, Prereqs: []string{"electronics"}, GateYear: 1950, GateMonth: 1,
		Description: "Mass broadcasting into every home.",
		Effects:     TechModifiers{Stability: 3, Education: 0.03}},
	{ID: "containerisation", Name: "Containerisation", Branch: "infrastructure", Cost: 3000, Prereqs: []string{"port_engineering", "mass_production"}, GateYear: 1956, GateMonth: 4,
		Description: "Standard containers make shipping cheap.",
		Effects:     TechModifiers{Infrastructure: 0.06, Productivity: 0.03}},
	{ID: "satellites", Name: "Satellites", Branch: "science", Cost: 8000, Prereqs: []string{"ballistic_missiles", "transistor"}, GateYear: 1957, GateMonth: 10,
		Description: "Space-based communication and reconnaissance.",
		Effects:     TechModifiers{Research: 0.05, Military: 0.05, Stability: 2}},
	{ID: "green_revolution", Name: "Green Revolution", Branch: "agriculture", Cost: 4000, Prereqs: []string{"fertilisers", "mechanised_farming"}, GateYear: 1960, GateMonth: 1,
		Description: "High-yield varieties and modern agronomy.",
		Effects:     TechModifiers{Productivity: 0.05}},
	{ID: "microelectronics", Name: "Microelectronics", Branch: "industry", Cost: 9000, Prereqs: []string{"transistor", "computers"}, GateYear: 1961, GateMonth: 1,
		Description: "Integrated circuits.",
		Effects:     TechModifiers{Productivity: 0.06, Research: 0.1}},
	{ID: "automation", Name: "Industrial Automation", Branch: "industry", Cost: 10000, Prereqs: []string{"microelectronics", "mass_production"}, GateYear: 1968, GateMonth: 1,
		Description: "Robots and numerically controlled machines.",
		Effects:     TechModifiers{Productivity: 0.06, Industry: 0.05}},
	{ID: "precision_weapons", Name: "Precision-Guided Weapons", Branch: "military", Cost: 12000, Prereqs: []string{"microelectronics", "ballistic_missiles"}, GateYear: 1972, GateMonth: 1,
		Description: "Laser and satellite guidance.",
		Effects:     TechModifiers{Military: 0.2}},
	{ID: "internet", Name: "Internet", Branch: "science", Cost: 15000, Prereqs: []string{"microelectronics", "satellites"}, GateYear: 1989, GateMonth: 3,
		Description: "A global network of computers.",
		Effects:     TechModifiers{Productivity: 0.08, Research: 0.15, Education: 0.05}},
}

var techByID = func() map[string]*Tech {
	m := map[string]*Tech{}
	for i := range Techs {
		m[Techs[i].ID] = &Techs[i]
	}
	return m
}()

// techModifiers sums the effects of all researched technologies.
func (c *Campaign) techModifiers() TechModifiers {
	var m TechModifiers
	for id := range c.Tech.Researched {
		if t := techByID[id]; t != nil {
			m.add(t.Effects)
		}
	}
	return m
}

// TechStatus explains whether a tech can be researched now.
func (c *Campaign) TechStatus(t *Tech) (available bool, reason string) {
	if c.Tech.Researched[t.ID] {
		return false, "researched"
	}
	for _, p := range t.Prereqs {
		if !c.Tech.Researched[p] {
			return false, "requires " + techByID[p].Name
		}
	}
	if t.GateYear > 0 && c.Date.Before(t.GateYear, t.GateMonth) && !c.Free {
		return false, "not yet known to science (" + Date{t.GateYear, t.GateMonth}.String() + ")"
	}
	if strings.HasPrefix(t.Requires, "trade:") {
		partner := strings.TrimPrefix(t.Requires, "trade:")
		if !c.hasActiveTrade(partner) {
			return false, "requires a trade treaty with " + c.Nations[partner].Name
		}
	}
	return true, ""
}

// SetResearch selects the technology to research.
func (c *Campaign) SetResearch(id string) error {
	t := techByID[id]
	if t == nil {
		return ErrUnknownTech
	}
	if ok, why := c.TechStatus(t); !ok {
		return &ActionError{t.Name + ": " + why}
	}
	c.Tech.Current = id
	return nil
}

func (c *Campaign) researchTick() {
	ts := &c.Tech
	points := ts.LastPoints + ts.Pool
	ts.Pool = 0
	t := techByID[ts.Current]
	if t == nil {
		ts.Pool = points
		return
	}
	if ok, _ := c.TechStatus(t); !ok {
		ts.Pool = points
		return
	}
	ts.Progress[t.ID] += points
	if ts.Progress[t.ID] >= t.Cost {
		ts.Pool = ts.Progress[t.ID] - t.Cost
		delete(ts.Progress, t.ID)
		ts.Researched[t.ID] = true
		ts.Current = ""
		c.logf("research", "Research completed: %s.", t.Name)
		if t.ID == "nuclear_weapon" {
			c.firstBomb()
		}
		if t.Unlocks != "" {
			c.logf("research", "New capability: %s.", t.Unlocks)
		}
	}
}
