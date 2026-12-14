package campaign

import "math"

// Japan played (see fareast.go for Japan run by the computer). The empire
// of 1921 is the home islands, Korea and Formosa; the decisions that the
// computer takes for an AI Japan — Manchuria, the war with China, the Axis,
// Indochina, Pearl Harbor — are the player's, while America answers what
// Japan does: an embargo on oil once Japan is at war in China or holds
// Indochina, and in 1945 the bomb.

var japanPack = &nationPack{
	CapitalCity: "Tokyo",
	ID:          "JPN", Name: "Japan", Adjective: "Japanese", Capital: "Japan",
	Intro: "January 1921. Japan sat among the victors at Versailles and holds Germany's old concessions in Shantung and its islands in the Pacific. " +
		"Hara Takashi heads the first true party cabinet; the navy wants its eight-eight fleet, and America and Britain are calling a conference in Washington " +
		"to stop the race at sea.",
	HumanCapital: 0.9, Infrastructure: 0.85, Integration: 0.8, Utilization: 0.85,
	Drift:     0.003,
	Inflation: 0.05, Treasury: 300, Stability: 55,
	Budget: Budget{TaxRate: 0.12, SpendingRatio: 1.25, Shares: BudgetShares{
		Military: 0.42, Industry: 0.10, Infrastructure: 0.12, Education: 0.12, Science: 0.03, Administration: 0.21}},
	IndustryLevel: 0.85, Literacy: 0.9, ProvinceInfra: 0.85,
	Regime: RegimeDemocracy,
	PartyNames: map[string][2]string{
		"endecja":    {"Seiyūkai", "The party of the landlords and Mitsui: a firm hand in China, money for the provinces."},
		"chadecja":   {"Kenseikai", "Mitsubishi's liberals: cooperation with Britain and America, a balanced budget, wider suffrage."},
		"peasant":    {"Tenant farmers' unions", "The poor countryside: rents, land and the sons who fill the army's ranks."},
		"pps":        {"Proletarian parties", "Labour and the socialists: unions, a minimum wage, no adventures abroad."},
		"minorities": {"Korean and Taiwanese movements", "The colonies: autonomy, the end of military rule, independence."},
		"sanacja":    {"The army and the navy", "The military and its patriotic societies: the Emperor above parties, an empire in Asia."},
		"communists": {"Communist Party", "Founded in secret in 1922; the Emperor's enemies, in the police's eyes."},
	},
	Support: map[string]float64{
		"endecja": 0.38, "chadecja": 0.28, "peasant": 0.08, "pps": 0.05,
		"minorities": 0.04, "sanacja": 0.14, "communists": 0.03,
	},
	Government:   []string{"endecja"},
	NextElection: Date{1924, 5},
	Relations: map[string]float64{
		"POL": 10, "GER": 0, "SOV": -40, "FRA": 10, "GBR": 30, "USA": 0, "ITA": 10, "SWE": 5,
		"CZE": 0, "ROU": 0, "LTU": 0, "LVA": 0, "HUN": 5, "CHN": -30,
	},
	Interest: map[string]float64{"USA": -0.3, "GBR": 0.2, "CHN": -0.5},
	Profiles: map[string]powerProfile{
		"SOV": {Claims: 10, Reliability: 0.4, Neighbour: true, Great: true},
		"CHN": {Claims: 10, Reliability: 0.2, Neighbour: true},
		"USA": {Reliability: 0.2, Great: true},
		"GBR": {Reliability: 0.4, Great: true},
		"GER": {Reliability: 0.3, Great: true},
	},
	Threats: []string{"SOV"},
	Claims:  map[string][]string{"SOV": {"Korea"}},
	Provinces: map[string]provinceSeed{
		"Japan":         {"Tokyo", 35.0, 0.6, "", nil, []string{"timber", "fish"}},
		"Western Japan": {"Fukuoka", 16.0, 0.22, "", nil, []string{"coal", "fish"}},
		"Hokkaido":      {"Sapporo", 5.0, 0.06, "", nil, []string{"coal", "timber", "fish"}},
		"Korea":         {"Keijō", 17.3, 0.08, "", map[string]float64{"korean": 0.97}, []string{"coal", "iron"}},
		"Formosa":       {"Taihoku", 3.7, 0.04, "", map[string]float64{"taiwanese": 0.95}, []string{"timber", "salt"}},
	},
	Armies: []armySeed{
		{"Home Army", "Japan", share(0.55, "infantry", "cavalry", "artillery", "fighter", "bomber")},
		{"Korea Army", "Korea", share(0.35, "infantry", "cavalry", "artillery", "fighter")},
		{"Taiwan Army", "Formosa", share(0.1, "infantry", "artillery")},
	},
	Units: map[string]float64{"infantry": 21, "cavalry": 4, "artillery": 6, "fighter": 6, "bomber": 2, "destroyer": 40, "submarine": 10},
}

func init() {
	nationPacks["JPN"] = japanPack
	PlayableNations = append(PlayableNations, "JPN")
	currencyOf["JPN"] = "gold yen"
	for k, v := range map[string][]string{
		"Manchuria": {"coal", "iron"}, "Northern Manchuria": {"timber"}, "North China": {"coal"},
		"Shandong": {"coal", "salt"}, "Shanxi": {"coal", "iron"}, "Yangtze": {"iron"}, "Hunan": {"zinc"},
		"Dutch East Indies": {"timber"}, "Sumatra": {"oil"}, "Borneo": {"oil", "timber"},
		"Malaya": {"zinc", "timber"}, "Burma": {"oil", "timber"}, "Hawaii": {"fish"},
	} {
		regionResources[k] = v
	}
	// Whichever init runs last, the index covers every event.
	events = append(events, japaneseEvents...)
	eventByID = map[string]*Event{}
	for i := range events {
		eventByID[events[i].ID] = &events[i]
	}
}

// linkNarrowSeas: an island empire moves its divisions by sea; the
// crossings to Korea, Formosa and beyond join the provinces like borders.
func (c *Campaign) linkNarrowSeas() {
	for _, l := range seaLinks {
		a, b := c.regionByName(l[0]), c.regionByName(l[1])
		if a <= 0 || b <= 0 {
			continue
		}
		if !containsInt(c.Regions[a].Neighbours, b) {
			c.Regions[a].Neighbours = append(c.Regions[a].Neighbours, b)
		}
		if !containsInt(c.Regions[b].Neighbours, a) {
			c.Regions[b].Neighbours = append(c.Regions[b].Neighbours, a)
		}
	}
}

// japaneseResearch: the empire's priorities — aircraft, and aircraft at sea.
var japaneseResearch = []string{"electrification", "infantry_weapons", "aviation", "naval_aviation", "radio", "steel",
	"chemistry", "rail_unification", "modern_administration", "automotive", "university_reform", "land_consolidation",
	"radar", "anti_tank", "tanks", "motorisation", "synthetic_fuel", "anti_aircraft", "mass_production"}

// japanPlayed: Japan is the player's nation.
func (c *Campaign) japanPlayed() bool { return c.me() == "JPN" }

// The empire's events. The first choice is what Japan's governments did.
var japaneseEvents = []Event{
	{ID: "jpn_washington", Only: "JPN", Title: "The Washington Conference", Year: 1921, Month: 11,
		Text: "America proposes to stop the race at sea: a ten-year holiday in battleship building and capital ships in the ratio 5:5:3 — Japan third, " +
			"behind America and Britain. The Anglo-Japanese alliance would end in a Four-Power Treaty. Admiral Katō says Japan cannot win a building race with America; " +
			"the Naval General Staff says three is a humiliation.",
		Choices: []EventChoice{
			{Label: "Accept the 5:5:3 ratio", Effect: "America and Britain +15, the budget breathes (treasury +300); the navy's hardliners resent it (army loyalty −5)",
				apply: func(c *Campaign) {
					c.changeRelations("USA", 15, 10)
					c.changeRelations("GBR", 10, 5)
					c.Player().Treasury += 300
					c.Politics.ArmyLoyalty -= 5
					c.Flags["jpn_washington"] = true
				}},
			{Label: "Refuse: build the eight-eight fleet", Effect: "America and Britain −20; destroyers +10, treasury −400; the navy is delighted",
				apply: func(c *Campaign) {
					c.changeRelations("USA", -20, -10)
					c.changeRelations("GBR", -20, -10)
					c.Military.Units["destroyer"] += 10
					c.Player().Treasury -= 400
					c.Politics.ArmyLoyalty += 10
				}},
		}},
	{ID: "jpn_earthquake", Only: "JPN", Title: "The Great Kantō earthquake", Year: 1923, Month: 9,
		Text: "At noon on 1 September an earthquake destroys Yokohama and half of Tokyo; the fires burn for two days. More than a hundred thousand are dead. " +
			"In the chaos vigilantes and police murder thousands of Koreans accused of poisoning wells.",
		OnFire: func(c *Campaign) {
			p := c.Player()
			p.Population -= 0.14
			p.Capital *= 0.95
		},
		Choices: []EventChoice{
			{Label: "Rebuild Tokyo with reconstruction bonds", Effect: "Treasury −500; stability +5; a modern capital",
				apply: func(c *Campaign) {
					c.Player().Treasury -= 500
					c.Player().Stability += 5
					c.Player().Infrastructure += 0.02
				}},
			{Label: "Leave it to the city and the banks", Effect: "Stability −8; the earthquake bills weigh on the banks",
				apply: func(c *Campaign) {
					c.Player().Stability -= 8
					c.Flags["jpn_quake_bills"] = true
				}},
		}},
	{ID: "jpn_suffrage", Only: "JPN", Title: "Universal suffrage", Year: 1925, Month: 5,
		Text: "Katō Takaaki's cabinet gives the vote to every man over twenty-five — and, in the same session, passes the Peace Preservation Law: " +
			"ten years in prison for anyone who seeks to change the national polity or abolish private property.",
		Choices: []EventChoice{
			{Label: "Both: the vote and the Peace Preservation Law", Effect: "Proletarian parties +4%, communists crushed; stability +5",
				apply: func(c *Campaign) {
					c.Politics.Support["pps"] += 0.04
					c.Politics.Support["communists"] *= 0.3
					c.Player().Stability += 5
				}},
			{Label: "The vote without the repression", Effect: "Proletarian parties +6%, communists +2%; the army frowns (−5)",
				apply: func(c *Campaign) {
					c.Politics.Support["pps"] += 0.06
					c.Politics.Support["communists"] += 0.02
					c.Politics.ArmyLoyalty -= 5
				}},
			{Label: "Neither", Effect: "Stability −10; the military's camp +3%",
				apply: func(c *Campaign) {
					c.Player().Stability -= 10
					c.Politics.Support["sanacja"] += 0.03
				}},
		}},
	{ID: "jpn_bank_panic", Only: "JPN", Title: "The Shōwa bank panic", Year: 1927, Month: 3,
		Text: "A slip by the finance minister in the Diet starts a run on the banks; the Bank of Taiwan, heavy with the bad debts of the trading house Suzuki, closes its doors.",
		textFn: func(c *Campaign) string {
			s := "A slip by the finance minister in the Diet starts a run on the banks; the Bank of Taiwan, heavy with the bad debts of the trading house Suzuki, closes its doors."
			if c.Flags["jpn_quake_bills"] {
				s += " The unpaid earthquake bills make it worse."
			}
			return s
		},
		Choices: []EventChoice{
			{Label: "A moratorium and Bank of Japan loans", Effect: "Treasury −300, inflation +2%; the big zaibatsu banks come out stronger",
				apply: func(c *Campaign) {
					c.Player().Treasury -= 300
					c.Player().Inflation += 0.02
				}},
			{Label: "Let the weak banks fail", Effect: "Capital −5%, stability −8",
				apply: func(c *Campaign) {
					c.Player().Capital *= 0.95
					c.Player().Stability -= 8
				}},
		}},
	{ID: "jpn_zhang", Only: "JPN", Title: "A bomb under Zhang Zuolin's train", Year: 1928, Month: 6,
		Text: "Officers of the Kwantung Army blow up the train of Zhang Zuolin, the warlord of Manchuria, hoping for chaos that would let them take the province. " +
			"The Emperor wants the culprits punished; the army closes ranks.",
		Choices: []EventChoice{
			{Label: "Cover it up", Effect: "Army loyalty +10, legitimacy −5; the military's camp +3%; China −10",
				apply: func(c *Campaign) {
					c.Politics.ArmyLoyalty += 10
					c.Politics.Legitimacy -= 5
					c.Politics.Support["sanacja"] += 0.03
					c.changeRelations("CHN", -10, -5)
				}},
			{Label: "Court-martial the officers", Effect: "Army loyalty −15, stability −5; the military's camp −3%",
				apply: func(c *Campaign) {
					c.Politics.ArmyLoyalty -= 15
					c.Player().Stability -= 5
					c.Politics.Support["sanacja"] -= 0.03
				}},
		}},
	{ID: "jpn_london", Only: "JPN", Title: "The London Naval Treaty", Year: 1930, Month: 4,
		Text: "The Washington limits are extended to cruisers and submarines. Prime Minister Hamaguchi wants to sign; the Naval General Staff calls it a violation " +
			"of the Emperor's supreme command, and the patriotic societies call Hamaguchi a traitor.",
		Choices: []EventChoice{
			{Label: "Sign", Effect: "America and Britain +10, treasury +200; army loyalty −10, the military's camp +3%",
				apply: func(c *Campaign) {
					c.changeRelations("USA", 10, 5)
					c.changeRelations("GBR", 10, 5)
					c.Player().Treasury += 200
					c.Politics.ArmyLoyalty -= 10
					c.Politics.Support["sanacja"] += 0.03
				}},
			{Label: "Refuse", Effect: "America and Britain −15; submarines +5, treasury −200",
				apply: func(c *Campaign) {
					c.changeRelations("USA", -15, -5)
					c.changeRelations("GBR", -15, -5)
					c.Military.Units["submarine"] += 5
					c.Player().Treasury -= 200
				}},
		}},
	{ID: "jpn_mukden", Only: "JPN", Title: "The Mukden incident", Year: 1931, Month: 9,
		Cond: func(c *Campaign) bool { return c.controller("CHN") == "CHN" && !c.controlsRegion("Manchuria") },
		Text: "A charge of dynamite on the South Manchuria Railway near Mukden — laid by Japanese officers — gives the Kwantung Army its pretext. " +
			"Without orders from Tokyo it attacks the Chinese garrisons; within days it holds the cities of southern Manchuria and asks for reinforcements from Korea.",
		Choices: []EventChoice{
			{Label: "Back the Kwantung Army: Manchukuo", Effect: "Manchuria becomes Japan's puppet state (coal, iron, land); the army rules policy from now on. China −40, America −15, Britain −10",
				apply: func(c *Campaign) {
					c.japanTakesManchuria()
				}},
			{Label: "Order the army back to its barracks", Effect: "America and Britain +10; army loyalty −20, stability −5 — the officers will not forgive it",
				apply: func(c *Campaign) {
					c.changeRelations("USA", 10, 5)
					c.changeRelations("GBR", 10, 5)
					c.Politics.ArmyLoyalty -= 20
					c.Player().Stability -= 5
					c.Politics.Support["sanacja"] += 0.04
				}},
		}},
	{ID: "jpn_may15", Only: "JPN", Title: "The May 15 incident", Year: 1932, Month: 5,
		Text: "Young naval officers shoot Prime Minister Inukai in his residence. At their trial the nation sends petitions for mercy — and severed fingers in jars. " +
			"The elder statesmen consider whether party cabinets can go on.",
		Choices: []EventChoice{
			{Label: "Leniency, and a cabinet of national unity under an admiral", Effect: "Party cabinets end: the military's camp governs (authoritarian); army loyalty +15",
				apply: func(c *Campaign) {
					c.Politics.Regime = RegimeAuthoritarian
					c.Politics.Government = []string{"sanacja", "endecja"}
					c.Politics.ArmyLoyalty += 15
					c.Politics.Support["sanacja"] += 0.05
				}},
			{Label: "Punish the assassins; keep party government", Effect: "Army loyalty −15, stability −5; legitimacy +5",
				apply: func(c *Campaign) {
					c.Politics.ArmyLoyalty -= 15
					c.Player().Stability -= 5
					c.Politics.Legitimacy += 5
				}},
		}},
	{ID: "jpn_league", Only: "JPN", Title: "The Lytton report", Year: 1933, Month: 2,
		Cond: func(c *Campaign) bool { return c.controlsRegion("Manchuria") },
		Text: "The League of Nations adopts the Lytton report by 42 votes to 1: Manchuria is Chinese, Manchukuo a Japanese creation. Matsuoka Yōsuke waits for his instructions.",
		Choices: []EventChoice{
			{Label: "Walk out of the League", Effect: "France, Britain, America −10; army loyalty +5",
				apply: func(c *Campaign) {
					for _, id := range []string{"FRA", "GBR", "USA"} {
						c.changeRelations(id, -10, -5)
					}
					c.Politics.ArmyLoyalty += 5
				}},
			{Label: "Accept: Manchuria autonomous under Chinese sovereignty", Effect: "Manchuria is given up; the West +15, China +20; army loyalty −25",
				apply: func(c *Campaign) {
					if r := c.regionByName("Manchuria"); r > 0 {
						delete(c.RegionControl, r)
					}
					for _, id := range []string{"FRA", "GBR", "USA"} {
						c.changeRelations(id, 15, 10)
					}
					c.changeRelations("CHN", 20, 10)
					c.Politics.ArmyLoyalty -= 25
				}},
		}},
	{ID: "jpn_feb26", Only: "JPN", Title: "The February 26 incident", Year: 1936, Month: 2,
		Text: "Fourteen hundred soldiers of the Imperial Way faction seize the centre of Tokyo in the snow and murder the finance minister Takahashi and the Lord Keeper of the Privy Seal. " +
			"They demand a 'Shōwa Restoration' — the Emperor ruling through the army. The Emperor is furious.",
		Choices: []EventChoice{
			{Label: "Crush the rebels; the Control faction takes over", Effect: "Stability +5; the military's camp governs with the bureaucrats; military budget share +",
				apply: func(c *Campaign) {
					c.Player().Stability += 5
					c.Politics.Government = []string{"sanacja"}
					c.Politics.Regime = RegimeAuthoritarian
					sh := &c.Player().Budget.Shares
					sh.Military = math.Min(0.6, sh.Military+0.08)
				}},
			{Label: "Negotiate with the young officers", Effect: "Stability −10, army loyalty +10; the radicals' camp +8%",
				apply: func(c *Campaign) {
					c.Player().Stability -= 10
					c.Politics.ArmyLoyalty += 10
					c.Politics.Support["sanacja"] += 0.08
				}},
		}},
	{ID: "jpn_marco_polo", Only: "JPN", Title: "Shots at the Marco Polo Bridge", Year: 1937, Month: 7,
		Cond: func(c *Campaign) bool { return c.controller("CHN") == "CHN" && !c.AtWar("CHN") },
		Text: "A Japanese company on night manoeuvres near Peking exchanges fire with Chinese troops; a soldier is missing. Chiang Kai-shek, now allied with the communists, " +
			"will not give way again. The army promises that China will be finished in three months.",
		Choices: []EventChoice{
			{Label: "Send the divisions: war with China", Effect: "War with China. America and Britain −15",
				apply: func(c *Campaign) {
					c.Flags[FlagJapanMilitarist] = true
					c.changeRelations("USA", -15, -10)
					c.changeRelations("GBR", -15, -10)
					c.startWar("CHN", true)
				}},
			{Label: "Settle it locally", Effect: "China +10; army loyalty −10",
				apply: func(c *Campaign) {
					c.changeRelations("CHN", 10, 5)
					c.Politics.ArmyLoyalty -= 10
				}},
		}},
	{ID: "jpn_axis", Only: "JPN", Title: "The Tripartite Pact", Year: 1940, Month: 9, Watch: true,
		Cond: func(c *Campaign) bool {
			return c.Flags[FlagNazi] && c.controller("GER") == "GER" && !c.allied("JPN", "GER") &&
				(c.aiAtWar("GER") || c.controller("FRA") == "GER")
		},
		Text: "Berlin offers an alliance: Germany, Italy and Japan recognise each other's new order in Europe and in Asia, and promise to help one another " +
			"if attacked by a power not yet at war — that is, America. Matsuoka thinks it will keep America out; the navy fears it will bring America in.",
		Choices: []EventChoice{
			{Label: "Sign the Tripartite Pact", Effect: "Alliance with Germany (and Italy); America −20",
				apply: func(c *Campaign) {
					c.addTreaty(TreatyAlliance, "JPN", "GER", "Tripartite Pact", "")
					if c.allied("GER", "ITA") {
						c.addTreaty(TreatyAlliance, "JPN", "ITA", "Tripartite Pact", "")
					}
					c.changeRelations("USA", -20, -10)
					c.changeRelations("GER", 20, 10)
					c.Flags["fe_axis"] = true
				}},
			{Label: "Stay out", Effect: "America +5; Germany −10",
				apply: func(c *Campaign) {
					c.changeRelations("USA", 5, 0)
					c.changeRelations("GER", -10, -5)
				}},
		}},
	{ID: "jpn_indochina", Only: "JPN", Title: "French Indochina", Year: 1940, Month: 9, Watch: true,
		Cond: func(c *Campaign) bool {
			r := c.regionByName("Indochina (Annam & Tonkin)")
			return c.controller("FRA") != "FRA" && r > 0 && c.regionController(r) == "FRA"
		},
		Text: "France has fallen. Its governor in Hanoi has no army and no orders; the road through Indochina feeds Chiang Kai-shek, and beyond it lie the oil of the Indies " +
			"and the rubber and tin of Malaya.",
		Choices: []EventChoice{
			{Label: "Move into Indochina", Effect: "Indochina, Laos and Cambodia under Japanese control; America will answer",
				apply: func(c *Campaign) {
					for _, name := range []string{"Indochina (Annam & Tonkin)", "Laos", "Cambodia"} {
						if r := c.regionByName(name); r > 0 && c.Regions[r].Owner == "FRA" {
							c.RegionControl[r] = c.me()
						}
					}
					c.Flags["fe_indochina"] = true
					c.changeRelations("USA", -15, -10)
					c.changeRelations("GBR", -10, -5)
				}},
			{Label: "Leave it alone", Effect: "America +5",
				apply: func(c *Campaign) { c.changeRelations("USA", 5, 0) }},
		}},
	{ID: "jpn_embargo", Only: "JPN", Title: "The oil embargo", Year: 1941, Month: 7, Watch: true,
		Cond: func(c *Campaign) bool {
			return c.controller("USA") == "USA" && !c.AtWar("USA") && (c.AtWar("CHN") || c.Flags["fe_indochina"])
		},
		OnFire: func(c *Campaign) {
			c.Flags[FlagEmbargo] = true
			c.changeRelations("USA", -20, -10)
		},
		Text: "Washington freezes Japanese assets; Britain and the Dutch government in exile follow. Four-fifths of Japan's oil came from America. " +
			"The navy has eighteen months of fuel. Either the army leaves China and Indochina, or the oil of the Indies must be taken.",
		Choices: []EventChoice{{Label: "Understood", Effect: "Oil and fuel imports cut to a fifth until the embargo ends or Japan holds the oil fields of Sumatra or Borneo"}}},
	{ID: "jpn_hull_note", Only: "JPN", Title: "The Hull note", Year: 1941, Month: 11, Watch: true,
		Cond: func(c *Campaign) bool {
			return c.Flags[FlagEmbargo] && !c.Flags[FlagPearlHarbor] && !c.AtWar("USA") && c.controller("USA") == "USA"
		},
		Text: "The talks in Washington end with a note from Secretary Hull: Japan must withdraw all its forces from China and Indochina and recognise Chiang's government. " +
			"In Hitokappu Bay the carriers of the Kidō Butai are ready to sail for Hawaii: a fleet with carriers ordered to strike the Hawaiian Waters (Navy, Strike) — before this choice, or in the first month of the war — catches the American battle line at anchor.",
		Choices: []EventChoice{
			{Label: "War: the south, and Pearl Harbor", Effect: "War with America, Britain and the Netherlands; the Dutch East Indies and their oil are seized in the first months. Pearl Harbor is the carriers' work: strike in the first month, or the American fleet is on alert",
				apply: func(c *Campaign) { c.japanStrikesSouth() }},
			{Label: "Accept: leave China and Indochina", Effect: "Peace with China, Indochina given back, the embargo is lifted; army loyalty −30, stability −10",
				apply: func(c *Campaign) { c.japanAcceptsHullNote() }},
		}},
}

// japanTakesManchuria: Manchukuo, Japan's in all but name — its coal,
// iron and railways add to the empire's capital, its thirty million people
// are not Japan's.
func (c *Campaign) japanTakesManchuria() {
	if r := c.regionByName("Manchuria"); r > 0 && c.regionController(r) == "CHN" {
		c.RegionControl[r] = c.me()
		c.markAnnexed(r)
		pl := c.Player()
		pl.Capital *= 1.08
		pl.Population += 1 // settlers and the Kwantung Leased Territory
		if ch := c.Nations["CHN"]; ch != nil {
			ch.BaseGDP *= 0.88
			ch.GDP *= 0.88
		}
	}
	c.Flags[FlagJapanMilitarist] = true
	c.Flags["fe_manchuria"] = true
	c.changeRelations("CHN", -40, -20)
	c.changeRelations("USA", -15, -10)
	c.changeRelations("GBR", -10, -5)
	c.Politics.ArmyLoyalty += 10
	c.Politics.Support["sanacja"] += 0.05
}

// japanStrikesSouth: Pearl Harbor. The Indies fall with Malaya's flank.
func (c *Campaign) japanStrikesSouth() {
	c.Flags[FlagPearlHarbor] = true
	c.logf("war", "Japan goes to war with America, Britain and the Netherlands: troops land in Malaya and the Philippines.")
	for _, id := range []string{"USA", "GBR"} {
		if c.controller(id) == id && !c.AtWar(id) && !c.allied(c.me(), id) {
			c.startWar(id, true)
		}
	}
	fell := false
	for _, name := range []string{"Dutch East Indies", "Sumatra", "Borneo", "Celebes"} {
		if r := c.regionByName(name); r > 0 && c.regionController(r) == "NLD" {
			c.RegionControl[r] = c.me()
			fell = true
		}
	}
	if fell {
		c.logf("war", "The Dutch East Indies fall: the oil fields of Borneo and Sumatra are Japan's, some of them burnt by the Dutch.")
	}
}

// japanAcceptsHullNote: the army comes home.
func (c *Campaign) japanAcceptsHullNote() {
	if w := c.war("CHN"); w != nil {
		c.makePeace(w, "white")
	}
	for r, o := range c.RegionControl {
		if o == c.me() && c.Regions[r].Owner == "FRA" {
			delete(c.RegionControl, r)
		}
	}
	c.Flags[FlagEmbargo] = false
	c.Flags["fe_indochina"] = false
	c.Flags["jpn_hull_accepted"] = true
	c.changeRelations("USA", 30, 20)
	c.changeRelations("CHN", 20, 10)
	c.Politics.ArmyLoyalty -= 30
	c.Player().Stability -= 10
	c.logf("diplomacy", "Japan accepts the American terms: the army leaves China and Indochina, and the oil flows again.")
}

// embargoed: American oil is cut off and the Indies are not Japan's.
func (c *Campaign) embargoed() bool {
	if !c.japanPlayed() || !c.Flags[FlagEmbargo] {
		return false
	}
	return c.indiesOil() < 0.3
}

// indiesOil: the share of the Indies' oil fields Japan holds (Sumatra's
// Palembang, Borneo's Balikpapan and Tarakan; on an older map, the Indies).
func (c *Campaign) indiesOil() float64 {
	share, found := 0.0, false
	for name, w := range map[string]float64{"Sumatra": 0.6, "Borneo": 0.4} {
		if r := c.regionByName(name); r > 0 {
			found = true
			if c.regionController(r) == c.me() {
				share += w
			}
		}
	}
	if !found {
		if r := c.regionByName("Dutch East Indies"); r > 0 && c.regionController(r) == c.me() {
			return 1
		}
	}
	return share
}

// goodAccess: the share of a shortage of g that can be imported.
func (c *Campaign) goodAccess(g string, access float64) float64 {
	if (g == GoodOil || g == GoodFuel) && c.japanPlayed() {
		if c.embargoed() {
			return access * 0.2
		}
		// The oil of the Indies comes home in tankers, until the American
		// submarines sink them.
		if oil := c.indiesOil(); oil > 0 {
			// The tankers sail through the South China Sea and the Java
			// Sea: where the enemy holds them, few arrive.
			convoy := 0.75
			if o := c.SeaControl["s_china"]; o != "" && o != c.me() {
				convoy *= 0.4
			}
			if o := c.SeaControl["java"]; o != "" && o != c.me() {
				convoy *= 0.6
			}
			return math.Max(access, convoy*oil)
		}
	}
	return access
}

// bomberReach: the home islands lie beyond the reach of American bombers
// until the Marianas are taken (mid-1944, or when the war at sea is lost).
func (c *Campaign) bomberReach(enemy string) float64 {
	if !c.japanPlayed() || (enemy != "USA" && enemy != "GBR") {
		return 1
	}
	if w := c.war("USA"); w != nil && (!c.Date.Before(1944, 11) || c.warScore(w) < -40) {
		return 0.6
	}
	return 0.03
}

// moneySymbol: the short unit of each nation's money (the page uses the same).
var moneySymbol = map[string]string{"SOV": "rub.", "GER": "RM", "FRA": "F", "GBR": "£", "USA": "$", "ITA": "L.", "JPN": "¥"}

// mlnUnit: millions of the player's currency.
func (c *Campaign) mlnUnit() string {
	if s, ok := moneySymbol[c.me()]; ok {
		return "mln " + s
	}
	return "mln zł"
}

// chinaDepth: China's distances, rivers and armies that fall back rather
// than die slow every advance into it.
func (c *Campaign) chinaDepth(t int) float64 {
	if c.Regions[t].Owner != "CHN" || !c.japanPlayed() {
		return 1
	}
	switch c.Regions[t].Name {
	case "Sichuan", "Yunnan", "Tibet", "Xinjiang":
		return 0.22 // behind the Yangtze gorges and the mountains: Chungking held to the end
	}
	return 0.45
}

// chinaLost: the share of China that matters (people and riches) held by the player.
func (c *Campaign) chinaLost() float64 {
	asia := &AIWar{Theatre: TheatreAsia}
	held, total := 0.0, 0.0
	for r, reg := range c.Regions {
		if r == 0 || reg.Owner != "CHN" {
			continue
		}
		v := c.aiValue(asia, r)
		total += v
		if c.regionController(r) == c.me() {
			held += v
		}
	}
	if total == 0 {
		return 0
	}
	return held / total
}

// japanImports: an island empire with the largest navy in Asia trades by
// sea unless it fights a naval power; then it lives on the convoys its
// fleet can protect.
func (c *Campaign) japanImports() float64 {
	for _, w := range c.Wars {
		if navalShare(w.Enemy) >= 0.12 || w.Enemy == "SOV" && c.Date.Before(1945, 1) == false {
			return math.Max(0.15, c.seaLane())
		}
	}
	return 0.9
}

// marketZone: the sea through which the nation's trade reaches the world.
func (c *Campaign) marketZone() string {
	if c.japanPlayed() {
		return "s_china" // the oil, rubber and tin of the south
	}
	return "north_sea"
}

// japanPlayerTick: the Far East around a Japan the player governs.
func (c *Campaign) japanPlayerTick() {
	once := func(flag string, y, m int, cond bool) bool {
		if c.Flags[flag] || c.Date.Before(y, m) || !cond {
			return false
		}
		c.Flags[flag] = true
		return true
	}
	sov := c.controller("SOV") == "SOV" && !c.Flags[FlagSovietDefeated]
	// Khalkhin Gol: the Kwantung Army meets the Red Army, if Japan holds Manchuria.
	if once("fe_nomonhan", 1939, 8, sov && c.controlsRegion("Manchuria") && !c.AtWar("SOV")) {
		red := c.Nations["SOV"].MilitaryStock * 0.12 * c.fightingQuality("SOV")
		kwantung := c.militaryPower() * 0.12
		if red >= kwantung*0.8 {
			c.Flags[FlagJapanBeaten] = true
			for k, v := range c.Military.Units {
				if ut := unitTypeByID[k]; ut != nil && ut.Branch == "armour" || k == "infantry" {
					c.Military.Units[k] = v * 0.98
				}
			}
			c.logf("war", "Khalkhin Gol: Zhukov's tanks encircle the 23rd Division on the Mongolian border. The north is closed to Japan.")
		} else {
			c.Flags[FlagJapanNorthOpen] = true
			c.logf("war", "Khalkhin Gol: the Kwantung Army holds the Red Army on the Mongolian border.")
		}
	}
	// August 1945: with Germany beaten, the Soviet Union turns east.
	if once("fe_august_storm", 1945, 8, sov && c.Flags[FlagGermanyDefeated] && c.AtWar("USA") && !c.AtWar("SOV")) {
		c.logf("war", "The Soviet Union declares war on Japan; a million and a half men cross into Manchuria.")
		c.startWar("SOV", false)
	}
	// The bomb.
	if c.AtWar("USA") && c.Flags[FlagUSBomb] && !c.Date.Before(1945, 8) && !c.hasPendingFarEast("fareast:bomb") && c.Turn%2 == 0 {
		c.PendingEvents = append(c.PendingEvents, PendingEvent{
			ID: "fareast:bomb", Title: "A new and most cruel bomb", Date: c.Date.String(),
			Text: "A single American aircraft has destroyed a city: a flash, a fire storm, tens of thousands dead at once and more dying of a sickness no doctor knows. " +
				"Washington promises a rain of ruin from the air. The Supreme Council for the Direction of the War is split three to three; the Emperor is asked to decide.",
			Choices: []EventChoice{
				{Label: "Endure the unendurable: surrender", Effect: "The war ends; Japan is occupied and loses its empire"},
				{Label: "Fight on", Effect: "Another city is destroyed: population, industry and stability fall"},
			},
		})
	}
}

func (c *Campaign) hasPendingFarEast(id string) bool {
	for _, pe := range c.PendingEvents {
		if pe.ID == id {
			return true
		}
	}
	return false
}

// japanAtomBomb: a Japanese city destroyed.
func (c *Campaign) japanAtomBomb() {
	p := c.Player()
	p.Population -= 0.15
	p.Capital *= 0.96
	p.Stability -= 12
	c.logf("war", "Another Japanese city is destroyed by an atomic bomb.")
}

// japanSurrenders: the end of the empire. Japan goes on, occupied and disarmed.
func (c *Campaign) japanSurrenders() {
	for _, w := range append([]*War(nil), c.Wars...) {
		c.removeWar(w)
	}
	for r, o := range c.RegionControl {
		if o == c.me() {
			delete(c.RegionControl, r)
		}
	}
	for _, name := range []string{"Korea", "Formosa"} {
		if r := c.regionByName(name); r > 0 && c.Regions[r].Owner == c.me() {
			to := "USA"
			if name == "Formosa" {
				to = "CHN"
			}
			c.cedeProvince(r, to)
		}
	}
	for k := range c.Military.Units {
		c.Military.Units[k] *= 0.03
	}
	c.Military.Queue = nil
	for _, a := range append([]*Army(nil), c.Armies...) {
		c.destroyArmy(a)
	}
	c.Flags[FlagJapanDefeated] = true
	c.Politics.Regime = RegimeDemocracy
	c.Politics.Government = []string{"endecja"}
	c.Politics.Support["sanacja"] = 0.02
	c.Player().Stability = math.Max(30, c.Player().Stability)
	c.addTreaty(TreatyAlliance, "JPN", "USA", "Security Treaty", "")
	c.logf("war", "Japan surrenders. On the battleship Missouri in Tokyo Bay the empire ends; American troops land, and a new constitution renounces war.")
}

// resolveJapanBomb: the Emperor's decision.
func (c *Campaign) resolveJapanBomb(choice int) {
	if choice == 0 {
		c.japanSurrenders()
		return
	}
	c.japanAtomBomb()
}

// japaneseGoals: the empire's ambitions, and its survival.
var japaneseGoals = []Goal{
	{ID: "jpn_fleet", Name: "A fleet second to none", Description: "Have 60 warships (destroyers and submarines) before 1937.",
		DeadlineYear: 1937, DeadlineMonth: 1,
		check: func(c *Campaign) bool { return c.Military.Units["destroyer"]+c.Military.Units["submarine"] >= 60 }},
	{ID: "jpn_manchuria", Name: "Manchuria", Description: "Hold Manchuria and its coal and iron.",
		check: func(c *Campaign) bool { return c.controlsRegion("Manchuria") }},
	{ID: "jpn_oil", Name: "The oil of the Indies", Description: "Hold the oil fields of Sumatra and Borneo.",
		check: func(c *Campaign) bool { return c.indiesOil() >= 0.99 }},
	{ID: "jpn_britain", Name: "Overtake Britain", Description: "Have a larger economy than the United Kingdom.",
		check: func(c *Campaign) bool { return c.Player().GDP > c.Nations["GBR"].GDP }},
	{ID: "jpn_survive", Name: "The empire endures", Description: "Be undefeated and unoccupied on 1 January 1946.",
		DeadlineYear: 1946, DeadlineMonth: 1, AtDate: true,
		check: func(c *Campaign) bool { return !c.GameOver && !c.Flags[FlagJapanDefeated] }},
}
