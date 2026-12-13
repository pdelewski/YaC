package campaign

import (
	"math"
	"sort"
	"strings"
)

// Playable nations. The game was built around Poland; every other power is
// played through a nation pack: who it is in 1921 (economy, government,
// parties), its provinces (from the world map), its army, who threatens it
// and how its neighbours see it. Poland's pack is the original scenario,
// unchanged; the others start the same world from a different seat.

// nationPack describes a playable nation.
type nationPack struct {
	ID, Name, Adjective string
	Capital             string // map region of the capital
	CapitalCity         string
	Intro               string // the first line of the log

	// The player's economy in January 1921.
	HumanCapital, Infrastructure, Integration, Utilization float64
	Inflation, Treasury, Stability                         float64
	Budget                                                 Budget
	IndustryLevel                                          float64 // plants per unit of GDP, Poland = 1
	Literacy, ProvinceInfra                                float64 // province averages
	// Drift: the yearly change of productivity the model itself does not
	// explain — economies at the frontier (Britain, America, France) grow
	// more slowly than ones catching up, and the game's economy, calibrated
	// on Poland's, would otherwise make every one of them grow as fast.
	Drift float64

	// Government: names for the seven party slots (the game's rules treat
	// them as right, centre, agrarian, socialist, minorities, the ruling
	// camp and the communists), with their support and the first cabinet.
	Regime       string
	PartyNames   map[string][2]string // slot -> name, description
	Support      map[string]float64
	Government   []string
	NextElection Date

	// The world around it.
	Relations map[string]float64      // AI relations towards this player
	Interest  map[string]float64      // AI interest in a strong player
	Profiles  map[string]powerProfile // threats and allies, as seen from here
	Threats   []string                // powers that may prepare a war against it
	Claims    map[string][]string     // provinces each threat demands

	// Data for its provinces by region name; regions without data are
	// generated from the map.
	Provinces map[string]provinceSeed
	Armies    []armySeed
	Units     map[string]float64 // composition of the 1921 forces (scaled)
	Active    float64            // share of the 1921 strength in standing units (default 0.75; the rest reserves)
}

type armySeed struct {
	name, at string
	units    map[string]float64
}

// currencyOf: the stable money each nation can introduce.
var currencyOf = map[string]string{"POL": "złoty", "SOV": "chervonets", "GER": "Rentenmark", "FRA": "Poincaré franc",
	"GBR": "gold standard", "USA": "gold dollar", "ITA": "quota novanta lira", "JPN": "gold yen"}

// PlayableNations lists the nations that can be played, in menu order.
var PlayableNations = []string{"POL", "SOV", "GER", "FRA", "GBR", "USA", "ITA"}

// me is the player's nation.
func (c *Campaign) me() string {
	if c.PlayerID == "" {
		return PlayerNation
	}
	return c.PlayerID
}

// polish reports whether the player plays Poland (the original scenario
// with its events, goals and walkthroughs).
func (c *Campaign) polish() bool { return c.me() == PlayerNation }

func (c *Campaign) pack() *nationPack {
	if p := nationPacks[c.me()]; p != nil {
		return p
	}
	return nationPacks[PlayerNation]
}

// profile: how a power behaves towards the player.
func (c *Campaign) profile(id string) powerProfile {
	if c.polish() {
		return powerProfiles[id]
	}
	if p, ok := c.pack().Profiles[id]; ok {
		return p
	}
	p := powerProfile{Reliability: 0.3}
	if b := powerProfiles[id]; b.Great {
		p.Great, p.Reliability = true, b.Reliability
	}
	p.Neighbour = c.bordersPlayer(id)
	return p
}

// bordersPlayer: does id's land touch the player's on the map?
func (c *Campaign) bordersPlayer(id string) bool {
	for _, reg := range c.Regions {
		if reg.Owner != c.me() {
			continue
		}
		for _, nb := range reg.Neighbours {
			if c.Regions[nb].Owner == id {
				return true
			}
		}
	}
	return false
}

// localise rewrites a message written for Poland for the nation played:
// "Poland" and "Polish" become its name and adjective, Warsaw its capital.
// Names passed as arguments (Poland as an AI power) are left alone.
func (c *Campaign) localise(s string) string {
	if c == nil || c.polish() {
		return s
	}
	pk := c.pack()
	return strings.NewReplacer("Poland", pk.Name, "Polish", pk.Adjective, "Warsaw", pk.CapitalCity, "Poles", pk.Adjective+"s").Replace(s)
}

// playerName and playerAdj: "Poland", "Polish".
func (c *Campaign) playerName() string { return c.pack().Name }
func (c *Campaign) playerAdj() string  { return c.pack().Adjective }

// parties: the party slots with this nation's names.
func (c *Campaign) parties() []Party {
	out := make([]Party, len(Parties))
	copy(out, Parties)
	if c.polish() {
		return out
	}
	for i := range out {
		if nd, ok := c.pack().PartyNames[out[i].ID]; ok {
			out[i].Name, out[i].Description = nd[0], nd[1]
		}
	}
	return out
}

func (c *Campaign) partyName(id string) string {
	for _, p := range c.parties() {
		if p.ID == id {
			return p.Name
		}
	}
	return id
}

// supportTarget is where popular support drifts in normal times.
func (c *Campaign) supportTarget() map[string]float64 {
	t := map[string]float64{
		"endecja": 0.26, "chadecja": 0.08, "peasant": 0.24, "pps": 0.12,
		"minorities": 0.16, "sanacja": 0.10, "communists": 0.04,
	}
	if !c.polish() {
		for k, v := range c.pack().Support {
			t[k] = v
		}
	}
	return t
}

// The 1921 starting row of every nation in the game. The player's row is
// turned into a full economy; the others run as AI powers.
type aiRow struct {
	id, name         string
	onMap            bool
	pop, gdp, growth float64
	sens             float64
	rel              float64
	canLend          bool
	lendShare, rate  float64
	interest         float64
	cond             string
	condAbove        float64
	tradeWeight      float64
	mil              float64
	agenda           string
}

var polandRow = aiRow{"POL", "Poland", true, 27.2, 16000, 0.025, 1.0, -20, false, 0, 0, 0.0, "", 0, 0.05, 2600,
	"Hold the borders of Riga and Versailles between Germany and Russia."}

var aiRows = []aiRow{
	{"GER", "Germany", true, 61.0, 55000, 0.030, 1.4, -30, true, 0.002, 0.065, -0.5, CondPoliticalDanzig, 100, 0.40, 3000,
		"Revise the eastern border: Danzig, the corridor, Upper Silesia."},
	{"SOV", "Soviet Russia", true, 136.0, 50000, 0.020, 0.0, -40, true, 0.001, 0.040, -0.5, CondPoliticalEastern, 50, 0.05, 9000,
		"Export the revolution; recover the lands lost at Riga."},
	{"FRA", "France", false, 39.0, 60000, 0.025, 0.8, 50, true, 0.005, 0.060, 0.6, CondArmsPurchase, 150, 0.10, 20000,
		"Contain Germany with allies in the east."},
	{"GBR", "United Kingdom", false, 44.0, 80000, 0.020, 0.7, 10, true, 0.004, 0.050, 0.1, CondCollateral, 200, 0.15, 18000,
		"Balance of power; no continental commitments."},
	{"USA", "United States", false, 108.0, 260000, 0.035, 1.5, 20, true, 0.004, 0.055, 0.0, CondAdviser, 300, 0.05, 8000,
		"Business, not alliances."},
	{"SWE", "Sweden", false, 6.0, 10000, 0.030, 0.8, 10, true, 0.030, 0.060, 0.0, "", 0, 0.05, 800,
		"Neutral trade; Swedish Match seeks monopolies abroad."},
	{"ITA", "Italy", false, 38.0, 40000, 0.025, 0.9, 10, true, 0.002, 0.065, 0.0, "", 0, 0.05, 7000,
		"Prestige and influence in Central Europe."},
	{"CZE", "Czechoslovakia", true, 13.6, 14000, 0.030, 1.0, -10, true, 0.002, 0.060, 0.1, "", 0, 0.08, 1500,
		"Keep Cieszyn Silesia; rely on France."},
	{"ROU", "Romania", true, 17.0, 10000, 0.025, 1.0, 40, false, 0, 0, 0.4, "", 0, 0.03, 1200,
		"Ally against Soviet Russia (treaty of 1921)."},
	{"LTU", "Lithuania", true, 2.1, 1200, 0.025, 0.8, -60, false, 0, 0, 0.0, "", 0, 0.01, 150,
		"Recover Vilnius; no relations while it is Polish."},
	{"LVA", "Latvia", true, 1.6, 1500, 0.025, 0.8, 20, false, 0, 0, 0.1, "", 0, 0.02, 150,
		"Stay independent between the great powers."},
	{"HUN", "Hungary", true, 8.0, 6000, 0.020, 1.0, 40, false, 0, 0, 0.1, "", 0, 0.02, 400,
		"Revise Trianon; traditional friend of Poland."},
	// The Far East (see fareast.go): last, so that the order of the others
	// is unchanged.
	{"JPN", "Japan", false, 77.0, 38000, 0.025, 0.9, 15, false, 0, 0, 0.0, "", 0, 0.02, 6000,
		"A great power in Asia: a navy equal to the Anglo-Saxons', China's markets, the riches of Manchuria."},
	{"CHN", "China", false, 470.0, 70000, 0.015, 0.3, 5, false, 0, 0, 0.0, "", 0, 0.01, 4000,
		"Unite the country after the warlord years; recover what the powers took."},
}

// Agendas of the powers when someone else holds the seat they would have
// as the player's main neighbour.
var agendaFor = map[string]map[string]string{
	"SOV": {
		"GER": "Break Versailles; trade and secret military cooperation with Moscow (Rapallo).",
		"FRA": "A cordon sanitaire against Bolshevism; no recognition before the debts are paid.",
		"GBR": "Trade with Moscow if it stops its propaganda in India.",
		"POL": "Hold the Riga border; Piłsudski's Promethean hopes for the peoples of the USSR.",
		"ROU": "Keep Bessarabia, which Moscow never recognised.",
	},
}

// rowFor finds a nation's starting row.
func rowFor(id string) aiRow {
	if id == "POL" {
		return polandRow
	}
	for _, r := range aiRows {
		if r.id == id {
			return r
		}
	}
	return aiRow{}
}

// playerNation builds the player's full economy from its row and pack.
func (c *Campaign) playerNation(row aiRow, pk *nationPack) *Nation {
	n := &Nation{
		ID: row.id, Name: row.name, OnMap: true, IsPlayer: true,
		Population: row.pop, PopGrowth: 0.012,
		GDP:            row.gdp,
		HumanCapital:   pk.HumanCapital,
		Infrastructure: pk.Infrastructure,
		Integration:    pk.Integration,
		Utilization:    pk.Utilization,
		Inflation:      pk.Inflation,
		Treasury:       pk.Treasury,
		PrintingAvg:    pk.Treasury / 3,
		Stability:      pk.Stability,
		Budget:         pk.Budget,
		MilitaryStock:  row.mil,
		Agenda:         row.agenda,
	}
	n.Capital = 2.0 * n.GDP
	n.BaseGDP = n.GDP
	n.TFP = 1
	n.TFP = n.GDP / (c.potentialGDP(n) * c.outputFactor(n))
	return n
}

// newMilitaryFor: the 1921 forces of the player, scaled from Poland's.
func (c *Campaign) newMilitaryFor(row aiRow, pk *nationPack) Military {
	m := newMilitary()
	if c.polish() {
		return m
	}
	if pk.Units != nil {
		m.Units = map[string]float64{}
		for k, v := range pk.Units {
			m.Units[k] = v
		}
	}
	// Scale the composition to the nation's 1921 strength.
	c.Military = m
	p := c.militaryPower() - m.Reserves*900
	active := pk.Active
	if active == 0 {
		active = 0.75
	}
	want := row.mil * active
	if p > 0 {
		for k := range m.Units {
			m.Units[k] *= want / p
		}
	}
	m.Reserves = row.mil * (1 - active) / 900
	return m
}

// ---------------------------------------------------------------------------
// Provinces of any nation, from the map.

// initNationProvinces creates the provinces of a non-Polish player: every
// region it owns, with population and industry from its pack or, failing
// that, from the region's economic weight.
func (c *Campaign) initNationProvinces(regs []RegionInfo) {
	pk := c.pack()
	n := c.Player()
	type cand struct {
		r    int
		seed provinceSeed
		ok   bool
	}
	var list []cand
	totalW := 0.0
	for i, r := range regs {
		if i == 0 || r.Owner != c.me() {
			continue
		}
		d, ok := pk.Provinces[r.Name]
		list = append(list, cand{i, d, ok})
		if !ok {
			totalW += r.Value
		}
	}
	// Population and industry not given by the pack follow economic weight.
	givenPop, givenInd := 0.0, 0.0
	for _, cd := range list {
		if cd.ok {
			givenPop += cd.seed.pop
			givenInd += cd.seed.industry
		}
	}
	restPop := math.Max(0, n.Population-givenPop)
	restInd := math.Max(0, 1-givenInd)
	if givenInd == 0 {
		restInd = 1
	}
	for _, cd := range list {
		r := regs[cd.r]
		d := cd.seed
		if !cd.ok {
			share := 0.0
			if totalW > 0 {
				share = r.Value / totalW
			}
			d = provinceSeed{capital: r.Name, pop: restPop * share, industry: restInd * math.Pow(share, 1.2)}
			d.resources = regionResources[r.Name]
		}
		if d.pop < 0.02 {
			d.pop = 0.02
		}
		minority := 0.0
		for _, v := range d.minorities {
			minority += v
		}
		infra, lit := pk.ProvinceInfra, pk.Literacy
		if minority > 0.4 {
			infra *= 0.6
			lit *= 0.7
		}
		c.Provinces = append(c.Provinces, &Province{
			Region: cd.r, Name: r.Name, Capital: d.capital, Population: d.pop, Industry: d.industry,
			Minorities: d.minorities, Resources: d.resources,
			Infrastructure: infra, Literacy: lit, Coastal: len(r.Zones) > 0,
			Loyalty: 40 + 50*(1-minority),
		})
	}
	sort.Slice(c.Provinces, func(i, j int) bool { return c.Provinces[i].Name < c.Provinces[j].Name })
	c.normaliseIndustry()
}

// regionResources: deposits of the main regions outside Poland.
var regionResources = map[string][]string{
	"Westphalia": {"coal", "iron"}, "Rhineland": {"coal"}, "Silesia": {"coal", "zinc"}, "Saxony": {"coal"},
	"Nord": {"coal"}, "Alsace-Lorraine": {"iron", "potash"},
	"England": {"coal", "iron"}, "Wales": {"coal"}, "Scotland": {"coal", "fish"},
	"Northeast": {"coal", "iron"}, "Midwest": {"coal", "iron"}, "Texas": {"oil"}, "Pacific Coast": {"oil", "timber"},
	"South": {"coal", "oil", "timber"}, "Mountain West": {"iron", "zinc"}, "Great Plains": {"oil"},
	"Northern Italy": {"zinc"}, "Sardinia": {"coal", "zinc"}, "Sicily": {"salt"},
	"Bohemia": {"coal", "iron"}, "Moravia & Silesia": {"coal", "iron"}, "Transylvania": {"iron"}, "Wallachia": {"oil"},
	"Sweden": {"iron", "timber"},
}

// initNationIndustry places the player's plants: Poland's 1921 mix scaled
// to the economy, mines where the deposits are, works where the industry is.
func (c *Campaign) initNationIndustry() {
	pk := c.pack()
	scale := c.Player().GDP / 16000 * pk.IndustryLevel
	mix := map[string]float64{}
	for _, m := range plants1921 {
		for t, n := range m {
			mix[t] += float64(n)
		}
	}
	mix["aircraft_works"] += 0.5
	for _, p := range c.Provinces {
		p.Plants = map[string]int{}
	}
	types := make([]string, 0, len(mix))
	for t := range mix {
		types = append(types, t)
	}
	sort.Strings(types)
	for _, t := range types {
		want := int(math.Round(mix[t] * scale))
		pt := plantTypeByID[t]
		weight := map[*Province]float64{}
		total := 0.0
		for _, p := range c.Provinces {
			w := p.Industry + 0.02*p.Population/math.Max(c.totalPopulation(), 1)
			if pt.Resource != "" {
				if !contains(p.Resources, pt.Resource) {
					continue
				}
				w += 0.05
			}
			weight[p] = w
			total += w
		}
		if total == 0 {
			continue
		}
		// Largest remainder.
		type rem struct {
			p *Province
			f float64
		}
		var rems []rem
		placed := 0
		for _, p := range c.Provinces {
			w, ok := weight[p]
			if !ok {
				continue
			}
			x := float64(want) * w / total
			k := int(x)
			if k > 0 {
				p.Plants[t] += k
				placed += k
			}
			rems = append(rems, rem{p, x - float64(k)})
		}
		sort.SliceStable(rems, func(i, j int) bool { return rems[i].f > rems[j].f })
		for i := 0; placed < want && i < len(rems); i++ {
			rems[i].p.Plants[t]++
			placed++
		}
	}
	for _, p := range c.Provinces {
		for t, n := range p.Plants {
			if n == 0 {
				delete(p.Plants, t)
			}
		}
	}
	c.Industry = IndustryState{Initialised: true, FuelFactor: 1, ImportAccess: 1}
	c.industryTick()
	c.Industry.Baseline = c.Industry.Trade
}

// initNationArmies: the pack's armies, or one at the capital and one on
// each of the longest borders.
func (c *Campaign) initNationArmies() {
	pk := c.pack()
	c.Armies = nil
	seeds := pk.Armies
	if len(seeds) == 0 {
		seeds = []armySeed{{"1st Army", pk.Capital, nil}}
	}
	total := 0.0
	for range seeds {
		total++
	}
	for _, s := range seeds {
		loc := c.regionByName(s.at)
		if loc == 0 || c.regionController(loc) != c.me() {
			loc = c.capitalRegion()
		}
		units := map[string]float64{}
		if s.units != nil {
			for k, v := range s.units {
				units[k] = v * c.Military.Units[k]
			}
		} else {
			for k, v := range c.Military.Units {
				if unitTypeByID[k] != nil && unitTypeByID[k].Branch != "navy" {
					units[k] = v / total
				}
			}
		}
		c.Armies = append(c.Armies, &Army{ID: c.newID("a"), Name: s.name, Location: loc, Units: units, Order: OrderHold, Auto: true, Supplied: true})
	}
	c.normaliseArmies()
}

// share builds a seed's units as shares of the national totals.
func share(f float64, kinds ...string) map[string]float64 {
	m := map[string]float64{}
	for _, k := range kinds {
		m[k] = f
	}
	return m
}

// ---------------------------------------------------------------------------
// The packs.

var nationPacks = map[string]*nationPack{
	"POL": {
		CapitalCity: "Warsaw",
		ID:          "POL", Name: "Poland", Adjective: "Polish", Capital: "Warsaw Voivodeship",
		Threats: []string{"GER", "SOV", "LTU", "CZE"},
		Claims:  claims,
	},

	"SOV": {
		CapitalCity: "Moscow",
		Active:      0.45,
		ID:          "SOV", Name: "Soviet Russia", Adjective: "Soviet", Capital: "Moscow",
		Intro: "January 1921. The Civil War is won, but the country lies in ruins: industry produces a fifth of its pre-war output, " +
			"the rouble is worthless, the sailors of Kronstadt and the peasants of Tambov are in revolt and famine is coming to the Volga. " +
			"The war with Poland is over; the peace is being negotiated at Riga.",
		HumanCapital: 0.75, Infrastructure: 0.6, Integration: 0.6, Utilization: 0.55,
		Drift:     -0.032,
		Inflation: 6.0, Treasury: 150, Stability: 35,
		Budget: Budget{TaxRate: 0.10, SpendingRatio: 1.4, Shares: BudgetShares{
			Military: 0.40, Industry: 0.12, Infrastructure: 0.10, Education: 0.10, Science: 0.03, Administration: 0.25}},
		IndustryLevel: 0.7, Literacy: 0.45, ProvinceInfra: 0.55,
		Regime: RegimeDictatorship,
		PartyNames: map[string][2]string{
			"sanacja":    {"Communist Party (Bolsheviks)", "The ruling party: Lenin's Politburo, the Cheka, the Red Army's commissars."},
			"communists": {"Left Opposition", "Trotsky's followers: permanent revolution, industrialisation now, party democracy."},
			"endecja":    {"Whites and monarchists", "The defeated White movement, underground and in exile."},
			"chadecja":   {"The Orthodox Church", "Persecuted, but the faith of most of the peasantry."},
			"peasant":    {"Socialist Revolutionaries", "The peasants' party: land, grain trade and an end to requisitions."},
			"pps":        {"Mensheviks", "Social democrats: legal workers' unions and a mixed economy."},
			"minorities": {"National movements", "Ukrainians, Georgians, the Muslim peoples: autonomy or independence."},
		},
		Support: map[string]float64{
			"sanacja": 0.34, "communists": 0.08, "endecja": 0.08, "chadecja": 0.14,
			"peasant": 0.18, "pps": 0.06, "minorities": 0.12,
		},
		Government:   []string{"sanacja"},
		NextElection: Date{2100, 1},
		Relations: map[string]float64{
			"POL": -40, "GER": -10, "FRA": -50, "GBR": -40, "USA": -40, "ITA": -10, "SWE": 0,
			"CZE": -10, "ROU": -50, "LTU": 10, "LVA": -10, "HUN": -30,
		},
		Interest: map[string]float64{"GER": 0.3, "FRA": -0.8, "GBR": -0.5, "USA": -0.2, "POL": -0.6},
		Profiles: map[string]powerProfile{
			"GER": {Claims: 15, Reliability: 0.5, Great: true},
			"POL": {Claims: 15, Reliability: 0.4, Neighbour: true},
			"ROU": {Claims: 5, Reliability: 0.4, Neighbour: true},
			"FRA": {Claims: 5, Reliability: 0.3, Great: true},
			"GBR": {Claims: 5, Reliability: 0.3, Great: true},
			"USA": {Reliability: 0.2, Great: true},
			"ITA": {Reliability: 0.2, Great: true},
			"LTU": {Reliability: 0.6, Neighbour: true},
			"LVA": {Reliability: 0.5, Neighbour: true},
		},
		Threats: []string{"GER", "POL", "ROU"},
		Claims: map[string][]string{
			"GER": {"Kiev", "Minsk", "Odessa", "Kharkov"},
			"POL": {"Minsk", "Kiev"},
			"ROU": {"Odessa"},
		},
		Provinces: map[string]provinceSeed{
			"Moscow":               {"Moscow", 14.0, 0.30, "", nil, []string{"coal"}},
			"Petrograd":            {"Petrograd", 4.0, 0.17, "", map[string]float64{"finnish": 0.03}, []string{"timber"}},
			"Kharkov":              {"Kharkov", 9.0, 0.15, "", map[string]float64{"ukrainian": 0.65}, []string{"coal", "iron"}},
			"Kiev":                 {"Kiev", 12.0, 0.05, "", map[string]float64{"ukrainian": 0.78, "jewish": 0.07}, nil},
			"Odessa":               {"Odessa", 5.0, 0.03, "", map[string]float64{"ukrainian": 0.55, "jewish": 0.10, "moldavian": 0.05}, []string{"salt"}},
			"Minsk":                {"Minsk", 5.0, 0.02, "", map[string]float64{"belarusian": 0.75, "jewish": 0.08}, []string{"timber"}},
			"Smolensk":             {"Smolensk", 4.5, 0.02, "", map[string]float64{"belarusian": 0.05}, []string{"timber"}},
			"Voronezh":             {"Voronezh", 8.0, 0.02, "", map[string]float64{"ukrainian": 0.10}, nil},
			"Volga":                {"Samara", 7.0, 0.03, "", map[string]float64{"german": 0.05, "tatar": 0.05}, nil},
			"Kazan":                {"Kazan", 4.5, 0.02, "", map[string]float64{"tatar": 0.30, "chuvash": 0.10}, nil},
			"Urals":                {"Sverdlovsk", 6.8, 0.08, "", map[string]float64{"bashkir": 0.08}, []string{"iron", "coal", "potash"}},
			"Don":                  {"Rostov", 5.0, 0.03, "", map[string]float64{"ukrainian": 0.20}, []string{"coal"}},
			"Tsaritsyn":            {"Tsaritsyn", 2.5, 0.02, "", map[string]float64{"kalmyk": 0.05}, []string{"salt"}},
			"Transcaucasia":        {"Tiflis", 5.8, 0.04, "", map[string]float64{"georgian": 0.30, "armenian": 0.25, "azeri": 0.30}, []string{"oil"}},
			"Turkestan":            {"Tashkent", 7.5, 0.01, "", map[string]float64{"uzbek": 0.50, "turkmen": 0.10, "tajik": 0.10, "kirghiz": 0.10}, nil},
			"Kazakh Steppe":        {"Orenburg", 6.5, 0.01, "", map[string]float64{"kazakh": 0.60}, []string{"coal"}},
			"Western Siberia":      {"Novosibirsk", 5.0, 0.02, "", nil, []string{"coal"}},
			"Central Siberia":      {"Krasnoyarsk", 1.5, 0.005, "", nil, []string{"timber"}},
			"Irkutsk":              {"Irkutsk", 1.5, 0.005, "", map[string]float64{"buryat": 0.15}, []string{"timber"}},
			"Far East":             {"Khabarovsk", 1.5, 0.01, "", nil, []string{"timber", "fish"}},
			"Arkhangelsk":          {"Arkhangelsk", 1.0, 0.005, "", nil, []string{"timber"}},
			"Murmansk & Karelia":   {"Petrozavodsk", 0.6, 0.002, "", map[string]float64{"karelian": 0.35}, []string{"timber", "fish"}},
			"Yakutia":              {"Yakutsk", 0.3, 0.001, "", map[string]float64{"yakut": 0.80}, nil},
			"Kamchatka & Chukotka": {"Petropavlovsk", 0.05, 0.001, "", map[string]float64{"chukchi": 0.5}, []string{"fish"}},
		},
		Armies: []armySeed{
			{"Western Front", "Smolensk", share(0.3, "infantry", "cavalry", "artillery", "fighter", "armour")},
			{"South-Western Front", "Kiev", share(0.3, "infantry", "cavalry", "artillery", "fighter", "armour")},
			{"Moscow Military District", "Moscow", share(0.2, "infantry", "cavalry", "artillery", "fighter", "armour")},
			{"Caucasus Army", "Transcaucasia", share(0.1, "infantry", "cavalry", "artillery")},
			{"Siberian Army", "Western Siberia", share(0.1, "infantry", "cavalry", "artillery")},
		},
		Units: map[string]float64{"infantry": 30, "cavalry": 14, "armour": 0.5, "artillery": 4, "fighter": 12, "destroyer": 3, "submarine": 2},
	},

	"GER": {
		CapitalCity: "Berlin",
		ID:          "GER", Name: "Germany", Adjective: "German", Capital: "Brandenburg & Berlin",
		Intro: "January 1921. The Weimar Republic has survived the revolution and the Kapp Putsch. The Allies demand 132 billion gold marks " +
			"in reparations, the army is limited to 100,000 men, Upper Silesia awaits its plebiscite and the mark is sliding.",
		HumanCapital: 1.4, Infrastructure: 1.5, Integration: 0.95, Utilization: 0.82,
		Drift:     -0.004,
		Inflation: 1.0, Treasury: 400, Stability: 45,
		Budget: Budget{TaxRate: 0.12, SpendingRatio: 1.3, Shares: BudgetShares{
			Military: 0.10, Industry: 0.10, Infrastructure: 0.12, Education: 0.15, Science: 0.05, Administration: 0.48}},
		IndustryLevel: 1.6, Literacy: 0.97, ProvinceInfra: 1.5,
		Regime: RegimeDemocracy,
		PartyNames: map[string][2]string{
			"endecja":    {"German National People's Party", "Monarchist nationalists: tear up Versailles, restore the army."},
			"chadecja":   {"Centre Party", "The Catholic party of the Weimar coalition."},
			"peasant":    {"Liberals (DDP and DVP)", "Business, the professions and the Protestant middle class."},
			"pps":        {"Social Democrats", "The largest party: the Republic, unions and social insurance."},
			"minorities": {"Regional and minority parties", "Bavarian particularists, Poles, Danes and Sorbs."},
			"sanacja":    {"National Socialists", "Hitler's movement: revenge, dictatorship and race. Small — for now."},
			"communists": {"Communist Party", "Revolution on the Soviet model."},
		},
		Support: map[string]float64{
			"endecja": 0.15, "chadecja": 0.16, "peasant": 0.16, "pps": 0.28,
			"minorities": 0.05, "sanacja": 0.05, "communists": 0.15,
		},
		Government:   []string{"pps", "chadecja", "peasant"},
		NextElection: Date{1924, 5},
		Relations: map[string]float64{
			"POL": -40, "SOV": 10, "FRA": -50, "GBR": -10, "USA": 10, "ITA": 0, "SWE": 20,
			"CZE": -20, "ROU": 0, "LTU": 10, "LVA": 10, "HUN": 20,
		},
		Interest: map[string]float64{"FRA": -0.8, "GBR": 0.1, "USA": 0.3, "SOV": 0.3, "POL": -0.6},
		Profiles: map[string]powerProfile{
			"FRA": {Claims: 25, Reliability: 0.3, Neighbour: true, Great: true},
			"POL": {Claims: 15, Reliability: 0.4, Neighbour: true},
			"CZE": {Claims: 5, Reliability: 0.4, Neighbour: true},
			"GBR": {Claims: 10, Reliability: 0.2, Great: true},
			"SOV": {Claims: 10, Reliability: 0.5, Great: true},
			"USA": {Reliability: 0.1, Great: true},
			"ITA": {Reliability: 0.4, Great: true},
			"HUN": {Reliability: 0.6},
		},
		Threats: []string{"FRA", "POL", "SOV", "CZE"},
		Claims: map[string][]string{
			"FRA": {"Rhineland", "Westphalia"},
			"POL": {"East Prussia", "Silesia"},
			"SOV": {"East Prussia"},
			"CZE": {"Silesia"},
		},
		Armies: []armySeed{
			{"Wehrkreis I (East Prussia)", "East Prussia", share(0.2, "infantry", "cavalry", "artillery", "fighter")},
			{"Reichswehr Group 1 (Berlin)", "Brandenburg & Berlin", share(0.4, "infantry", "cavalry", "artillery", "fighter", "armour")},
			{"Reichswehr Group 2 (Kassel)", "Hesse & Thuringia", share(0.4, "infantry", "cavalry", "artillery", "fighter", "armour")},
		},
		Units: map[string]float64{"infantry": 30, "cavalry": 10, "armour": 1, "artillery": 6, "fighter": 10, "destroyer": 4, "submarine": 2},
	},

	"FRA": {
		CapitalCity: "Paris",
		Active:      0.5,
		ID:          "FRA", Name: "France", Adjective: "French", Capital: "Île-de-France",
		Intro: "January 1921. France has won the war at the price of 1.4 million dead and a devastated north. " +
			"Germany must pay; the Rhineland is occupied; new allies in Warsaw and Prague are to hold Germany from the east.",
		HumanCapital: 1.3, Infrastructure: 1.4, Integration: 0.95, Utilization: 0.85,
		Drift:     -0.014,
		Inflation: 0.15, Treasury: 500, Stability: 58,
		Budget: Budget{TaxRate: 0.13, SpendingRatio: 1.25, Shares: BudgetShares{
			Military: 0.25, Industry: 0.10, Infrastructure: 0.15, Education: 0.12, Science: 0.04, Administration: 0.34}},
		IndustryLevel: 1.2, Literacy: 0.92, ProvinceInfra: 1.3,
		Regime: RegimeDemocracy,
		PartyNames: map[string][2]string{
			"endecja":    {"Bloc national", "The victorious right: make Germany pay, defend the Church and property."},
			"chadecja":   {"Radical Party", "The Republic's centre: secular, small-town, careful with money."},
			"peasant":    {"Democratic Alliance", "Moderate liberals of business and the provinces."},
			"pps":        {"Socialists (SFIO)", "Léon Blum's party: the workers, the forty-hour week."},
			"minorities": {"Regionalists", "Alsatian, Breton and colonial voices."},
			"sanacja":    {"The leagues", "Croix-de-Feu and Action française: order, the army, an end to 'the regime of parties'."},
			"communists": {"Communist Party", "Founded at Tours in 1920; loyal to Moscow."},
		},
		Support: map[string]float64{
			"endecja": 0.32, "chadecja": 0.20, "peasant": 0.14, "pps": 0.17,
			"minorities": 0.04, "sanacja": 0.05, "communists": 0.08,
		},
		Government:   []string{"endecja", "peasant"},
		NextElection: Date{1924, 5},
		Relations: map[string]float64{
			"POL": 50, "GER": -50, "SOV": -50, "GBR": 30, "USA": 20, "ITA": 10, "SWE": 10,
			"CZE": 50, "ROU": 40, "LTU": 0, "LVA": 10, "HUN": -10,
		},
		Interest: map[string]float64{"GER": -0.8, "GBR": 0.3, "USA": 0.2, "POL": 0.6, "CZE": 0.6},
		Profiles: map[string]powerProfile{
			"GER": {Claims: 25, Reliability: 0.3, Neighbour: true, Great: true},
			"ITA": {Claims: 10, Reliability: 0.3, Neighbour: true, Great: true},
			"GBR": {Reliability: 0.5, Great: true},
			"USA": {Reliability: 0.2, Great: true},
			"SOV": {Reliability: 0.3, Great: true},
			"POL": {Reliability: 0.7},
			"CZE": {Reliability: 0.7},
			"ROU": {Reliability: 0.5},
		},
		Threats: []string{"GER", "ITA"},
		Claims: map[string][]string{
			"GER": {"Alsace-Lorraine"},
			"ITA": {"Provence", "Tunisia"},
		},
		Armies: []armySeed{
			{"Army of the Rhine", "Alsace-Lorraine", share(0.4, "infantry", "cavalry", "artillery", "fighter", "armour")},
			{"Army of the North", "Nord", share(0.3, "infantry", "cavalry", "artillery", "fighter", "armour")},
			{"Army of the Alps", "Provence", share(0.1, "infantry", "artillery")},
			{"Army of Africa", "Algeria", share(0.2, "infantry", "cavalry", "artillery")},
		},
		Units: map[string]float64{"infantry": 30, "cavalry": 8, "armour": 3, "artillery": 8, "fighter": 15, "bomber": 3, "destroyer": 10, "submarine": 5},
	},

	"GBR": {
		CapitalCity: "London",
		Active:      0.55,
		ID:          "GBR", Name: "United Kingdom", Adjective: "British", Capital: "England",
		Intro: "January 1921. The Empire is larger than ever and deeply in debt. Ireland is at war, India stirs, " +
			"the Navy is the world's largest — for now — and the City wants the gold standard back.",
		HumanCapital: 1.4, Infrastructure: 1.6, Integration: 0.9, Utilization: 0.9,
		Drift:     -0.003,
		Inflation: 0.10, Treasury: 600, Stability: 60,
		Budget: Budget{TaxRate: 0.15, SpendingRatio: 1.1, Shares: BudgetShares{
			Military: 0.20, Industry: 0.08, Infrastructure: 0.12, Education: 0.12, Science: 0.05, Administration: 0.43}},
		IndustryLevel: 1.5, Literacy: 0.95, ProvinceInfra: 1.4,
		Regime: RegimeDemocracy,
		PartyNames: map[string][2]string{
			"endecja":    {"Conservatives", "The Empire, the Crown, sound money."},
			"chadecja":   {"Liberals", "Free trade and reform; split between Asquith and Lloyd George."},
			"peasant":    {"Ulster Unionists", "The Union with Ireland — or at least with Ulster."},
			"pps":        {"Labour", "The rising party of the unions."},
			"minorities": {"Irish and Scottish nationalists", "Home rule or independence."},
			"sanacja":    {"British Fascists", "Uniforms and order; Mosley's movement later."},
			"communists": {"Communist Party", "Small, well-organised, loyal to Moscow."},
		},
		Support: map[string]float64{
			"endecja": 0.38, "chadecja": 0.18, "peasant": 0.03, "pps": 0.28,
			"minorities": 0.08, "sanacja": 0.02, "communists": 0.03,
		},
		Government:   []string{"endecja", "chadecja"},
		NextElection: Date{1922, 11},
		Relations: map[string]float64{
			"POL": 10, "GER": -10, "SOV": -40, "FRA": 30, "USA": 30, "ITA": 10, "SWE": 20,
			"CZE": 10, "ROU": 10, "LTU": 0, "LVA": 10, "HUN": 0,
		},
		Interest: map[string]float64{"FRA": 0.3, "USA": 0.2, "GER": -0.2, "SOV": -0.5},
		Profiles: map[string]powerProfile{
			"GER": {Claims: 10, Reliability: 0.3, Great: true},
			"ITA": {Claims: 10, Reliability: 0.3, Great: true},
			"SOV": {Claims: 5, Reliability: 0.3, Great: true},
			"FRA": {Reliability: 0.5, Great: true},
			"USA": {Reliability: 0.4, Great: true},
		},
		Threats: []string{"GER", "ITA"},
		Claims: map[string][]string{
			"GER": {"Kenya"},
			"ITA": {"Egypt", "British Somaliland"},
		},
		Armies: []armySeed{
			{"Home Forces", "England", share(0.4, "infantry", "cavalry", "artillery", "fighter", "bomber", "armour")},
			{"Army of the Nile", "Egypt", share(0.25, "infantry", "cavalry", "artillery", "fighter", "armour")},
			{"Army of India", "British India", share(0.35, "infantry", "cavalry", "artillery")},
		},
		Units: map[string]float64{"infantry": 20, "cavalry": 6, "armour": 3, "artillery": 6, "fighter": 15, "bomber": 6, "destroyer": 40, "submarine": 10},
	},

	"USA": {
		CapitalCity: "Washington",
		ID:          "USA", Name: "United States", Adjective: "American", Capital: "Northeast",
		Intro: "January 1921. The United States is the world's creditor and its largest economy. The Senate has rejected the League of Nations; " +
			"a post-war slump grips the country, and President-elect Harding promises a 'return to normalcy'.",
		HumanCapital: 1.4, Infrastructure: 1.5, Integration: 1, Utilization: 0.86,
		Drift:     -0.010,
		Inflation: 0.0, Treasury: 2000, Stability: 65,
		Budget: Budget{TaxRate: 0.07, SpendingRatio: 0.95, Shares: BudgetShares{
			Military: 0.20, Industry: 0.05, Infrastructure: 0.20, Education: 0.10, Science: 0.05, Administration: 0.40}},
		IndustryLevel: 1.5, Literacy: 0.94, ProvinceInfra: 1.4,
		Regime: RegimeDemocracy,
		PartyNames: map[string][2]string{
			"endecja":    {"Republicans", "Business, tariffs, low taxes; the party of Harding and Coolidge."},
			"chadecja":   {"Democrats", "The party of Wilson, the cities and the solid South."},
			"peasant":    {"Progressives and Farmer-Labor", "The farm belt against Wall Street."},
			"pps":        {"Socialist Party", "Eugene Debs, in prison, won a million votes in 1920."},
			"minorities": {"Civil rights movement", "The NAACP and the struggle against segregation."},
			"sanacja":    {"America First nativists", "The Klan and the isolationists: closed borders, no foreign wars."},
			"communists": {"Communist Party", "Underground after the Red Scare."},
		},
		Support: map[string]float64{
			"endecja": 0.48, "chadecja": 0.32, "peasant": 0.06, "pps": 0.04,
			"minorities": 0.04, "sanacja": 0.05, "communists": 0.01,
		},
		Government:   []string{"endecja"},
		NextElection: Date{1922, 11},
		Relations: map[string]float64{
			"POL": 20, "GER": 0, "SOV": -40, "FRA": 20, "GBR": 30, "ITA": 10, "SWE": 20,
			"CZE": 20, "ROU": 10, "LTU": 10, "LVA": 10, "HUN": 0,
		},
		Interest: map[string]float64{"GBR": 0.2, "FRA": 0.1},
		Profiles: map[string]powerProfile{
			"GER": {Reliability: 0.2, Great: true},
			"SOV": {Claims: 5, Reliability: 0.2, Great: true},
			"GBR": {Reliability: 0.5, Great: true},
			"FRA": {Reliability: 0.3, Great: true},
			"ITA": {Reliability: 0.2, Great: true},
		},
		Threats: nil,
		Armies: []armySeed{
			{"First Army", "Northeast", share(0.5, "infantry", "cavalry", "artillery", "fighter", "bomber", "armour")},
			{"Third Army", "Texas", share(0.3, "infantry", "cavalry", "artillery", "fighter")},
			{"Philippine Department", "Philippines", share(0.2, "infantry", "artillery")},
		},
		Units: map[string]float64{"infantry": 20, "cavalry": 6, "armour": 2, "artillery": 6, "fighter": 15, "bomber": 5, "destroyer": 40, "submarine": 12},
	},

	"ITA": {
		CapitalCity: "Rome",
		ID:          "ITA", Name: "Italy", Adjective: "Italian", Capital: "Central Italy",
		Intro: "January 1921. Italy won the war but not the peace — a 'mutilated victory'. Factories are occupied, D'Annunzio has just been driven out of Fiume, " +
			"and Mussolini's squads are burning socialist halls in the Po valley.",
		HumanCapital: 0.95, Infrastructure: 1.0, Integration: 0.85, Utilization: 0.8,
		Drift:     -0.016,
		Inflation: 0.3, Treasury: 200, Stability: 40,
		Budget: Budget{TaxRate: 0.12, SpendingRatio: 1.35, Shares: BudgetShares{
			Military: 0.25, Industry: 0.08, Infrastructure: 0.12, Education: 0.12, Science: 0.03, Administration: 0.40}},
		IndustryLevel: 0.9, Literacy: 0.7, ProvinceInfra: 1.0,
		Regime: RegimeDemocracy,
		PartyNames: map[string][2]string{
			"endecja":    {"Nationalists", "Fiume, Dalmatia, an empire in Africa."},
			"chadecja":   {"Italian People's Party", "Don Sturzo's Catholic party."},
			"peasant":    {"Liberals", "Giolitti's old governing class."},
			"pps":        {"Socialist Party", "The largest party, divided between reformists and maximalists."},
			"minorities": {"Slovene and German lists", "The new minorities of Trieste and South Tyrol."},
			"sanacja":    {"Fascists", "Mussolini's movement: the squads, the nation, the state above all."},
			"communists": {"Communist Party", "Founded at Livorno this very month."},
		},
		Support: map[string]float64{
			"endecja": 0.08, "chadecja": 0.20, "peasant": 0.25, "pps": 0.25,
			"minorities": 0.03, "sanacja": 0.12, "communists": 0.07,
		},
		Government:   []string{"peasant", "chadecja"},
		NextElection: Date{1921, 5},
		Relations: map[string]float64{
			"POL": 10, "GER": 0, "SOV": -20, "FRA": 0, "GBR": 10, "USA": 10, "SWE": 10,
			"CZE": 0, "ROU": 10, "LTU": 0, "LVA": 0, "HUN": 30,
		},
		Profiles: map[string]powerProfile{
			"FRA": {Claims: 5, Reliability: 0.3, Neighbour: true, Great: true},
			"GER": {Claims: 10, Reliability: 0.4, Great: true},
			"GBR": {Reliability: 0.3, Great: true},
			"HUN": {Reliability: 0.5},
		},
		Threats: []string{"GER", "FRA"},
		Claims: map[string][]string{
			"GER": {"Northern Italy"},
			"FRA": {"Northern Italy"},
		},
		Armies: []armySeed{
			{"Army of the Isonzo", "Julian March", share(0.4, "infantry", "artillery", "fighter")},
			{"Army of the Po", "Northern Italy", share(0.4, "infantry", "cavalry", "artillery", "fighter", "armour")},
			{"Libyan Command", "Libya", share(0.2, "infantry", "cavalry")},
		},
		Units: map[string]float64{"infantry": 30, "cavalry": 6, "armour": 1, "artillery": 6, "fighter": 12, "bomber": 3, "destroyer": 12, "submarine": 8},
	},
}
