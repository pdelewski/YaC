package campaign

import (
	"civilization/internal/worldmap"
	"fmt"
	"math"
	"sort"
	"strings"
)

// Partition is the empire that ruled a province before 1918.
const (
	PartitionPrussian = "prussian"
	PartitionAustrian = "austrian"
	PartitionRussian  = "russian"
)

// Province is a Polish voivodeship.
type Province struct {
	Region         int                `json:"region"` // map region index
	Name           string             `json:"name"`
	Capital        string             `json:"capital"`
	Population     float64            `json:"population"` // millions
	Industry       float64            `json:"industry"`   // share of national industry, sums to 1
	Partition      string             `json:"partition"`
	Minorities     map[string]float64 `json:"minorities"` // share of population
	Resources      []string           `json:"resources"`
	Infrastructure float64            `json:"infrastructure"` // railway & road density index
	Literacy       float64            `json:"literacy"`
	Fortification  int                `json:"fortification"` // 0..5
	Port           bool               `json:"port"`
	Ceded          bool               `json:"ceded,omitempty"` // handed to another nation by treaty
	Coastal        bool               `json:"coastal"`
	Loyalty        float64            `json:"loyalty"` // 0..100, see politics
	Plants         map[string]int     `json:"plants"`  // plant type -> level
}

// Project is a province investment under construction.
type Project struct {
	ID        string  `json:"id"`
	Type      string  `json:"type"`
	Province  int     `json:"province"` // region index
	Cost      float64 `json:"cost"`
	Months    int     `json:"months"`
	Progress  int     `json:"progress"` // months completed
	StartDate string  `json:"start_date"`
}

// ProjectType describes an investment that can be built in a province.
type ProjectType struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Cost        float64 `json:"cost"`
	Months      int     `json:"months"`
	CoastalOnly bool    `json:"coastal_only,omitempty"`
	Plant       bool    `json:"plant,omitempty"` // builds a level of an industrial plant
	Resource    string  `json:"resource,omitempty"`
	Tech        string  `json:"tech,omitempty"`
}

// ProjectTypes lists the available province investments.
var ProjectTypes = []ProjectType{
	{"railway", "Railway lines", "New lines and unified gauge: province infrastructure +0.3, national infrastructure, integration.", 120, 24, false, false, "", ""},
	{"industry", "Industrial plant", "Manufacturing: capital +450 mln zł, jobs. Uses steel 0.5 and power 1.", 200, 30, false, true, "", ""},
	{"power", "Power plant", "Electricity (3) from coal (1); capital +250, infrastructure.", 150, 24, false, true, "", ""},
	{"coal_mine", "Coal mine", "Coal 3. Needs a coal field.", 120, 24, false, true, "coal", ""},
	{"iron_mine", "Iron ore mine", "Iron ore 2. Needs iron ore deposits.", 100, 24, false, true, "iron", ""},
	{"oil_wells", "Oil wells", "Crude oil 2. Needs an oil field.", 120, 24, false, true, "oil", ""},
	{"steelworks", "Steelworks", "Steel 2 from coal 2, iron ore 2 and power 1.", 250, 30, false, true, "", ""},
	{"refinery", "Oil refinery", "Fuel 2 from crude oil 2 and power 0.5.", 150, 24, false, true, "", ""},
	{"synthetic_fuel", "Synthetic fuel plant", "Fuel 2 from coal 4 and power 1 — independence from oil imports.", 300, 36, false, true, "", "synthetic_fuel"},
	{"arms_works", "Armament works", "Infantry, artillery and missile production +6 mln zł/month. Uses steel 1, power 0.5.", 200, 24, false, true, "", ""},
	{"vehicle_works", "Vehicle & tank works", "Armour and motorised production +6 mln zł/month. Uses steel 1.5, power 0.5.", 250, 30, false, true, "", ""},
	{"aircraft_works", "Aircraft works", "Aircraft production +6 mln zł/month. Uses steel 0.5, power 1.", 220, 24, false, true, "", ""},
	{"shipyard", "Shipyard", "Warship production +6 mln zł/month. Uses steel 1.5, power 0.5.", 250, 36, true, true, "", ""},
	{"school", "School network", "Primary and technical schools: literacy, national human capital.", 80, 18, false, false, "", ""},
	{"land_reform", "Land reform", "Parcel large estates among peasants: stability, agriculture, loyalty of the province.", 60, 24, false, false, "", ""},
	{"fort", "Fortifications", "Bunkers and anti-tank lines: fortification level +1 (max 5). Each level adds 20% to the defence of the province and makes the front harder to break. Level 5 is a Maginot Line.", 200, 24, false, false, "", ""},
	{"port", "Sea port", "A deep-water port: trade +1.5%, a Baltic outlet independent of Danzig.", 150, 36, true, false, "", ""},
}

var projectTypeByID = func() map[string]*ProjectType {
	m := map[string]*ProjectType{}
	for i := range ProjectTypes {
		m[ProjectTypes[i].ID] = &ProjectTypes[i]
	}
	return m
}()

// maxProjects limits concurrent construction.
const maxProjects = 8

type provinceSeed struct {
	capital    string
	pop        float64
	industry   float64
	partition  string
	minorities map[string]float64
	resources  []string
}

// provinceData1921 holds 1921 census-based data by voivodeship name
// (region names from the world map).
var provinceData1921 = map[string]provinceSeed{
	"Warsaw Voivodeship":      {"Warsaw", 3.04, 0.14, PartitionRussian, map[string]float64{"jewish": 0.14, "german": 0.02}, nil},
	"Łódź Voivodeship":        {"Łódź", 2.25, 0.16, PartitionRussian, map[string]float64{"jewish": 0.14, "german": 0.07}, nil},
	"Kielce Voivodeship":      {"Kielce", 2.53, 0.07, PartitionRussian, map[string]float64{"jewish": 0.10}, []string{"coal", "iron"}},
	"Lublin Voivodeship":      {"Lublin", 2.09, 0.02, PartitionRussian, map[string]float64{"jewish": 0.11, "ukrainian": 0.10}, nil},
	"Białystok Voivodeship":   {"Białystok", 1.30, 0.03, PartitionRussian, map[string]float64{"jewish": 0.12, "belarusian": 0.15}, nil},
	"Wilno Land":              {"Wilno", 1.00, 0.01, PartitionRussian, map[string]float64{"belarusian": 0.25, "jewish": 0.10, "lithuanian": 0.10}, []string{"timber"}},
	"Nowogródek Voivodeship":  {"Nowogródek", 0.82, 0.005, PartitionRussian, map[string]float64{"belarusian": 0.40, "jewish": 0.08}, []string{"timber"}},
	"Polesie Voivodeship":     {"Brześć", 0.88, 0.005, PartitionRussian, map[string]float64{"belarusian": 0.35, "ukrainian": 0.10, "jewish": 0.10}, []string{"timber"}},
	"Wołyń Voivodeship":       {"Łuck", 1.44, 0.01, PartitionRussian, map[string]float64{"ukrainian": 0.68, "jewish": 0.10, "german": 0.02}, nil},
	"Lwów Voivodeship":        {"Lwów", 2.79, 0.05, PartitionAustrian, map[string]float64{"ukrainian": 0.34, "jewish": 0.12}, []string{"oil", "salt"}},
	"Stanisławów Voivodeship": {"Stanisławów", 1.34, 0.02, PartitionAustrian, map[string]float64{"ukrainian": 0.69, "jewish": 0.09}, []string{"oil", "potash"}},
	"Tarnopol Voivodeship":    {"Tarnopol", 1.43, 0.01, PartitionAustrian, map[string]float64{"ukrainian": 0.45, "jewish": 0.07}, nil},
	"Kraków Voivodeship":      {"Kraków", 1.99, 0.06, PartitionAustrian, map[string]float64{"jewish": 0.08}, []string{"salt", "zinc"}},
	"Silesian Voivodeship":    {"Katowice", 1.13, 0.22, PartitionPrussian, map[string]float64{"german": 0.07}, []string{"coal", "zinc", "iron"}},
	"Poznań Voivodeship":      {"Poznań", 1.97, 0.05, PartitionPrussian, map[string]float64{"german": 0.10}, nil},
	"Pomeranian Voivodeship":  {"Toruń", 0.94, 0.03, PartitionPrussian, map[string]float64{"german": 0.14}, []string{"fish"}},
}

// initProvinces creates Poland's provinces from the world map.
func (c *Campaign) initProvinces(m *worldmap.Map) {
	if m == nil {
		return
	}
	if !c.polish() {
		c.initRegions(m)
		c.initNationProvinces(c.Regions)
		c.initArmies()
		c.initNationIndustry()
		return
	}
	for i, r := range m.Regions {
		if r.Owner != c.me() {
			continue
		}
		d, ok := provinceData1921[r.Name]
		if !ok {
			continue
		}
		infra, lit := 0.7, 0.55
		switch d.partition {
		case PartitionPrussian:
			infra, lit = 1.4, 0.9
		case PartitionAustrian:
			infra, lit = 0.9, 0.7
		}
		if d.minorities["belarusian"] > 0.2 || d.minorities["ukrainian"] > 0.4 {
			infra, lit = 0.4, 0.35
		}
		polish := 1.0
		for _, v := range d.minorities {
			polish -= v
		}
		c.Provinces = append(c.Provinces, &Province{
			Region: i, Name: r.Name, Capital: d.capital, Population: d.pop, Industry: d.industry,
			Partition: d.partition, Minorities: d.minorities, Resources: d.resources,
			Infrastructure: infra, Literacy: lit, Coastal: r.Coastal,
			Loyalty: 40 + 50*polish,
		})
	}
	sort.Slice(c.Provinces, func(i, j int) bool { return c.Provinces[i].Name < c.Provinces[j].Name })
	c.normaliseIndustry()
	c.initRegions(m)
	c.initArmies()
	c.initIndustry()
}

func (c *Campaign) normaliseIndustry() {
	total := 0.0
	for _, p := range c.Provinces {
		total += p.Industry
	}
	if total <= 0 {
		return
	}
	for _, p := range c.Provinces {
		p.Industry /= total
	}
}

// Province returns the province for a map region.
func (c *Campaign) Province(region int) *Province {
	for _, p := range c.Provinces {
		if p.Region == region {
			return p
		}
	}
	return nil
}

func (c *Campaign) totalPopulation() float64 {
	t := 0.0
	for _, p := range c.Provinces {
		if p.Ceded {
			continue
		}
		t += p.Population
	}
	return t
}

// StartProject begins a province investment.
func (c *Campaign) StartProject(region int, typ string) error {
	p := c.Province(region)
	if p == nil || c.regionController(region) != c.me() {
		return &ActionError{"Not a Polish province."}
	}
	pt := projectTypeByID[typ]
	if pt == nil {
		return &ActionError{"Unknown project type."}
	}
	if len(c.Projects) >= maxProjects {
		return &ActionError{fmt.Sprintf("At most %d projects can be under construction at once.", maxProjects)}
	}
	for _, pr := range c.Projects {
		if pr.Province == region && pr.Type == typ {
			return &ActionError{"This project is already under construction in " + p.Name + "."}
		}
	}
	switch {
	case pt.CoastalOnly && !p.Coastal:
		return &ActionError{p.Name + " has no coast."}
	case typ == "port" && p.Port:
		return &ActionError{p.Name + " already has a port."}
	case typ == "fort" && p.Fortification >= 5:
		return &ActionError{p.Name + " is already fully fortified."}
	}
	if pt.Plant {
		if why := c.plantAllowed(p, typ); why != "" {
			return &ActionError{fmt.Sprintf("Cannot build a %s in %s: %s.", strings.ToLower(pt.Name), p.Name, why)}
		}
	}
	c.Projects = append(c.Projects, &Project{
		ID: c.newID("J"), Type: typ, Province: region, Cost: pt.Cost, Months: pt.Months, StartDate: c.Date.String(),
	})
	c.logf("economy", "Construction started: %s in %s (%.0f mln zł over %d months).", pt.Name, p.Name, pt.Cost, pt.Months)
	return nil
}

// CancelProject stops a project; money already spent is lost.
func (c *Campaign) CancelProject(id string) error {
	for i, pr := range c.Projects {
		if pr.ID == id {
			c.Projects = append(c.Projects[:i], c.Projects[i+1:]...)
			c.logf("economy", "Construction cancelled: %s.", projectTypeByID[pr.Type].Name)
			return nil
		}
	}
	return &ActionError{"Unknown project."}
}

// projectSpending is this month's cost of all projects.
func (c *Campaign) projectSpending() float64 {
	t := 0.0
	for _, pr := range c.Projects {
		t += pr.Cost / float64(pr.Months)
	}
	return t
}

// advanceProjects progresses construction and applies finished projects.
func (c *Campaign) advanceProjects() {
	n := c.Player()
	kept := c.Projects[:0]
	for _, pr := range c.Projects {
		pr.Progress++
		if pr.Progress < pr.Months {
			kept = append(kept, pr)
			continue
		}
		p := c.Province(pr.Province)
		if p == nil {
			continue // province lost
		}
		share := p.Population / math.Max(c.totalPopulation(), 1)
		switch pr.Type {
		case "railway":
			p.Infrastructure += 0.3
			n.Infrastructure += 0.015
			n.Integration = math.Min(1, n.Integration+0.01)
		case "industry":
			c.addPlant(p, pr.Type, true)
			n.Stability += 1
		case "power":
			c.addPlant(p, pr.Type, true)
			n.Infrastructure += 0.01
			p.Infrastructure += 0.1
		case "school":
			p.Literacy = math.Min(1, p.Literacy+0.08)
			n.HumanCapital += 0.2 * share
		case "land_reform":
			n.Capital += 100
			n.Stability += 2
			p.Loyalty = math.Min(100, p.Loyalty+8)
		case "fort":
			p.Fortification++
		case "port":
			p.Port = true
			c.Flags[FlagGdynia] = true
		default:
			if plantTypeByID[pr.Type] != nil {
				c.addPlant(p, pr.Type, true)
			}
		}
		n.Stability = clamp(n.Stability, 0, 100)
		c.logf("economy", "Completed: %s in %s.", projectTypeByID[pr.Type].Name, p.Name)
	}
	c.Projects = kept
}
