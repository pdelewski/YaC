package campaign

import (
	"fmt"
	"math"
	"strings"
)

// Flags set by events and agreements.
const (
	FlagCustomsWar       = "customs_war_germany"
	FlagCurrencyReform   = "currency_reform"
	FlagDanzigConcession = "danzig_concession"
	FlagSovietInfluence  = "soviet_influence"
	FlagGdynia           = "gdynia_port"
	FlagSanation         = "sanation"
	FlagGermanPact       = "german_nonaggression_pact"
	FlagSovietPact       = "soviet_nonaggression_pact"
	FlagGermanAligned    = "german_alignment"
	FlagBritishGuarantee = "british_guarantee"
	FlagCOP              = "central_industrial_region"
	FlagZaolzie          = "zaolzie_annexed"
)

// EventChoice is an option the player can pick in an event.
type EventChoice struct {
	Label  string `json:"label"`
	Effect string `json:"effect"`
	apply  func(c *Campaign)
}

// Event is a historical (or alternative-historical) event.
type Event struct {
	ID      string
	Title   string
	Text    string
	textFn  func(c *Campaign) string
	Year    int
	Month   int
	Cond    func(c *Campaign) bool
	OnFire  func(c *Campaign) // applied when the event fires, before any choice
	Choices []EventChoice
	// Watch: from its date on, the condition is checked every month and the
	// event fires the first time it holds (instead of only at its date).
	Watch bool
	// Who lives through it: Poland's events by default; World events
	// happen to every nation played (except the NotFor actors, who decide
	// for themselves); Only: one nation's own event. A world event played
	// by someone else uses AIText and AICond when given, and its choices
	// only if AnyChoice.
	World     bool
	NotFor    []string
	Only      string
	AnyChoice bool
	AIText    string
	AICond    func(c *Campaign) bool
}

// PendingEvent is an event waiting for the player's decision.
type PendingEvent struct {
	ID      string        `json:"id"`
	Title   string        `json:"title"`
	Text    string        `json:"text"`
	Date    string        `json:"date"`
	Choices []EventChoice `json:"choices"`
}

var infoOnly = []EventChoice{{Label: "Understood", Effect: ""}}

var events = []Event{
	{ID: "riga", Title: "Peace of Riga", Year: 1921, Month: 3,
		Text: "The treaty with Soviet Russia fixes the eastern border. The army of almost a million men is a heavy burden on a ruined treasury.",
		Choices: []EventChoice{
			{Label: "Demobilise quickly", Effect: "Military stock −25%, military budget share 25%, stability +5",
				apply: func(c *Campaign) {
					p := c.Player()
					p.MilitaryStock *= 0.75
					p.Budget.Shares.Military = 0.25
					p.Budget.Shares = p.Budget.Shares.normalised()
					p.Stability += 5
				}},
			{Label: "Keep a large standing army", Effect: "Soviet Russia −5, stability −3",
				apply: func(c *Campaign) { c.changeRelations("SOV", -5, -2); c.Player().Stability -= 3 }},
		}},
	{ID: "silesia", Title: "Upper Silesia divided", Year: 1922, Month: 6,
		Text: "After the plebiscite and the Silesian uprisings, the League of Nations gives Poland the industrial east of Upper Silesia: mines, steelworks, zinc smelters.",
		OnFire: func(c *Campaign) {
			p := c.Player()
			p.Capital *= 1.06
			p.Integration -= 0.02
			c.changeRelations("GER", -10, -5)
		},
		Choices: []EventChoice{{Label: "Welcome Silesia home", Effect: "Capital +6%, Germany −10"}}},
	{ID: "gdynia", Title: "A Polish port?", Year: 1922, Month: 9,
		Text: "Danzig's dockers blocked arms deliveries in 1920. Engineers propose building a new port at the fishing village of Gdynia.",
		Choices: []EventChoice{
			{Label: "Build the port of Gdynia (150 mln zł)", Effect: "Treasury −150, trade +2%, infrastructure +",
				apply: func(c *Campaign) {
					p := c.Player()
					p.Treasury -= 150
					p.Infrastructure += 0.03
					c.Flags[FlagGdynia] = true
					for _, pr := range c.Provinces {
						if pr.Name == "Pomeranian Voivodeship" {
							pr.Port = true
						}
					}
				}},
			{Label: "Keep relying on Danzig", Effect: "No cost; dependence on a German-dominated city"},
		}},
	{ID: "grabski", Title: "Grabski's programme", Year: 1923, Month: 12,
		Cond: func(c *Campaign) bool { return !c.Player().CurrencyReformed },
		Text: "Hyperinflation is destroying savings. Władysław Grabski offers a property levy and a balanced budget, preparing a new currency.",
		Choices: []EventChoice{
			{Label: "Enact the programme", Effect: "Tax rate +2 pts, budget balanced, stability −5. Then reform the currency (Decisions).",
				apply: func(c *Campaign) {
					p := c.Player()
					p.Budget.TaxRate = math.Min(0.25, p.Budget.TaxRate+0.02)
					p.Budget.SpendingRatio = math.Min(p.Budget.SpendingRatio, 1.0)
					p.Stability -= 5
				}},
			{Label: "Postpone", Effect: "Nothing changes"},
		}},
	{ID: "customs_war", Title: "Customs war with Germany", Year: 1925, Month: 6,
		Cond: func(c *Campaign) bool { return !c.hasActiveTrade("GER") },
		Text: "The Geneva convention on Upper Silesian coal has expired. Germany bans Polish coal and imposes punitive tariffs to force border revision.",
		OnFire: func(c *Campaign) {
			c.Flags[FlagCustomsWar] = true
			c.changeRelations("GER", -15, -5)
		},
		Choices: []EventChoice{{Label: "Look for new markets", Effect: "Trade −4% until a trade treaty with Germany is signed"}}},
	{ID: "customs_peace", Title: "Trade with Germany continues", Year: 1925, Month: 6,
		Cond:    func(c *Campaign) bool { return c.hasActiveTrade("GER") },
		Text:    "Thanks to the trade treaty, the expiry of the Geneva convention does not lead to a customs war.",
		Choices: infoOnly},
	{ID: "locarno", Title: "Locarno", Year: 1925, Month: 10,
		Text:   "Germany guarantees its western border with France and Belgium — but not its eastern border with Poland. France accepts.",
		OnFire: func(c *Campaign) { c.changeRelations("FRA", -5, -5); c.Player().Stability -= 2 },
		Choices: []EventChoice{
			{Label: "Press France for a bilateral guarantee", Effect: "France +5",
				apply: func(c *Campaign) { c.changeRelations("FRA", 5, 3) }},
			{Label: "Court Britain instead", Effect: "United Kingdom +5",
				apply: func(c *Campaign) { c.changeRelations("GBR", 5, 3) }},
		}},
	{ID: "may_coup", Title: "May Coup", Year: 1926, Month: 5,
		Cond: func(c *Campaign) bool { return c.Player().Stability < 45 },
		Text: "Governments fall every few months. Marshal Piłsudski marches on Warsaw with loyal regiments.",
		Choices: []EventChoice{
			{Label: "Piłsudski takes power (Sanation)", Effect: "Stability +15, France −5",
				apply: func(c *Campaign) {
					c.Player().Stability += 15
					c.Flags[FlagSanation] = true
					c.Politics.Regime = RegimeAuthoritarian
					c.Politics.Government = []string{"sanacja"}
					c.Politics.Patience = 6
					c.Politics.ArmyLoyalty = math.Max(c.Politics.ArmyLoyalty, 75)
					c.changeRelations("FRA", -5, -2)
				}},
			{Label: "The government resists", Effect: "Stability −10",
				apply: func(c *Campaign) { c.Player().Stability -= 10 }},
		}},
	{ID: "no_coup", Title: "The Republic holds", Year: 1926, Month: 5,
		Cond:    func(c *Campaign) bool { return c.Player().Stability >= 45 },
		Text:    "With the economy recovering, the political crisis passes without bloodshed.",
		OnFire:  func(c *Campaign) { c.Player().Stability += 3 },
		Choices: infoOnly},
	{ID: "stabilisation_loan", Title: "American bankers offer a loan", Year: 1927, Month: 6,
		Cond: func(c *Campaign) bool { return c.Nations["USA"].Relations > 0 && c.Player().DefaultMonths == 0 },
		Text: "A US-led banking consortium offers a stabilisation loan — on condition that an American adviser sits on the board of the central bank.",
		OnFire: func(c *Campaign) {
			terms := Terms{Amount: 500, DurationMonths: 240, GraceMonths: 24, Conditions: []string{CondAdviser}}
			terms.InterestRate = math.Max(0.07, roundUpQuarter(c.RequiredRate(c.Nations["USA"], AgreementLoan, terms)))
			c.addOffer("USA", AgreementLoan, terms, fmt.Sprintf("Stabilisation Loan: 500 mln zł at %.2f%% for 20 years, with a US financial adviser.", terms.InterestRate*100), 6)
		},
		Choices: []EventChoice{{Label: "Consider the offer", Effect: "See the Agreements panel"}}},
	{ID: "crash", Title: "Black Thursday", Year: 1929, Month: 10,
		Text: "The New York stock market crashes. Credit dries up, grain prices collapse. Countries with large foreign debts will suffer most.",
		Choices: []EventChoice{
			{Label: "Defend the złoty (deflation)", Effect: "Spending ≤ 95% of revenue, stability −5, credit rating protected",
				apply: func(c *Campaign) {
					p := c.Player()
					p.Budget.SpendingRatio = math.Min(p.Budget.SpendingRatio, 0.95)
					p.Stability -= 5
				}},
			{Label: "Devalue and spend", Effect: "Inflation +10 pts, stability +2, lenders −5",
				apply: func(c *Campaign) {
					p := c.Player()
					p.Inflation += 0.10
					p.Stability += 2
					for _, id := range []string{"USA", "FRA", "GBR", "SWE"} {
						c.changeRelations(id, -5, -2)
					}
				}},
		}},
	{ID: "swedish_match", Title: "Swedish Match", Year: 1930, Month: 4,
		Cond: func(c *Campaign) bool { return c.Nations["SWE"].Relations > -10 },
		Text: "Ivar Kreuger's Swedish Match offers cash to the treasury in exchange for a 30-year match monopoly.",
		OnFire: func(c *Campaign) {
			c.addOffer("SWE", AgreementConcession,
				Terms{Amount: 290, InterestRate: 0.08, DurationMonths: 360, Sector: "matches"},
				"Match monopoly for 30 years: 290 mln zł now, 8% of it per year in lost monopoly revenue.", 6)
		},
		Choices: []EventChoice{{Label: "Consider the offer", Effect: "See the Agreements panel"}}},
	{ID: "rapallo", Title: "Treaty of Rapallo", Year: 1922, Month: 4,
		Text: "Germany and Soviet Russia, the two outcasts of Versailles, restore relations and begin secret military cooperation. Both want Poland's borders revised.",
		OnFire: func(c *Campaign) {
			c.addTreaty(TreatyNAP, "GER", "SOV", "Treaty of Rapallo", "")
			c.Player().Stability -= 1
		},
		Choices: infoOnly},
	{ID: "axis", Title: "The Rome–Berlin Axis", Year: 1936, Month: 10,
		Cond:    func(c *Campaign) bool { return c.Flags[FlagNazi] },
		Text:    "Mussolini announces an 'axis' between Rome and Berlin around which Europe will revolve.",
		OnFire:  func(c *Campaign) { c.addTreaty(TreatyAlliance, "GER", "ITA", "Rome–Berlin Axis", "") },
		Choices: infoOnly},
	{ID: "soviet_pact", Title: "Soviet non-aggression pact", Year: 1932, Month: 7,
		Text: "Moscow, busy with its five-year plan, proposes a non-aggression pact.",
		Choices: []EventChoice{
			{Label: "Sign the pact", Effect: "Soviet Union +15",
				apply: func(c *Campaign) {
					c.changeRelations("SOV", 15, 10)
					c.Flags[FlagSovietPact] = true
					c.addTreaty(TreatyNAP, c.me(), "SOV", "Polish-Soviet Non-Aggression Pact", "")
				}},
			{Label: "Refuse", Effect: "Soviet Union −10",
				apply: func(c *Campaign) { c.changeRelations("SOV", -10, -5) }},
		}},
	{ID: "hitler", Title: "Hitler becomes Chancellor", Year: 1933, Month: 1,
		Text:   "Adolf Hitler is Chancellor of Germany. Rearmament and border revision are his stated aims.",
		OnFire: func(c *Campaign) { c.changeRelations("GER", -10, -15); c.Flags[FlagNazi] = true },
		Choices: []EventChoice{
			{Label: "Sound out France on a preventive war", Effect: "France hesitates: France −5, Germany −20",
				apply: func(c *Campaign) { c.changeRelations("FRA", -5, -2); c.changeRelations("GER", -20, -10) }},
			{Label: "Seek a non-aggression pact with Germany", Effect: "Germany +25, France −10",
				apply: func(c *Campaign) {
					c.changeRelations("GER", 25, 20)
					c.changeRelations("FRA", -10, -5)
					c.Flags[FlagGermanPact] = true
					c.addTreaty(TreatyNAP, c.me(), "GER", "Polish-German Non-Aggression Declaration", "")
				}},
			{Label: "Wait and watch", Effect: "Nothing changes"},
		}},
	{ID: "cop", Title: "Central Industrial Region", Year: 1936, Month: 9,
		Text: "Deputy Prime Minister Kwiatkowski proposes a crash programme: heavy and arms industry in the safe interior, between the Vistula and the San.",
		Choices: []EventChoice{
			{Label: "Launch the COP (400 mln zł)", Effect: "Treasury −400, capital +800, stability +3; steelworks at Stalowa Wola, aircraft works at Mielec, arms works at Starachowice",
				apply: func(c *Campaign) {
					p := c.Player()
					p.Treasury -= 400
					p.Capital += 800
					p.Stability += 3
					c.Flags[FlagCOP] = true
					for _, pr := range c.Provinces {
						if c.regionController(pr.Region) != c.me() {
							continue
						}
						for t, n := range cop1936[pr.Name] {
							for i := 0; i < n; i++ {
								c.addPlant(pr, t, false)
							}
						}
					}
				}},
			{Label: "Too expensive", Effect: "Nothing changes"},
		}},
	{ID: "rambouillet", Title: "French arms credit", Year: 1936, Month: 9,
		Cond: func(c *Campaign) bool { return c.Nations["FRA"].Relations >= 20 && c.Player().DefaultMonths == 0 },
		Text: "Alarmed by German rearmament, France offers a credit for the Polish army.",
		OnFire: func(c *Campaign) {
			c.addOffer("FRA", AgreementLoan,
				Terms{Amount: 700, InterestRate: 0.04, DurationMonths: 240, GraceMonths: 24, Conditions: []string{CondArmsPurchase}},
				"Rambouillet credit: 700 mln zł at 4% for 20 years, partly spent on French arms.", 6)
		},
		Choices: []EventChoice{{Label: "Consider the offer", Effect: "See the Agreements panel"}}},
	{ID: "munich", Title: "Munich", Year: 1938, Month: 9,
		Text: "Britain and France hand the Sudetenland to Germany. Czechoslovakia is defenceless; Cieszyn Silesia (Zaolzie) is within reach.",
		Choices: []EventChoice{
			{Label: "Demand Zaolzie", Effect: "Czechoslovakia −40, UK −10, France −10, Germany +5, capital +1%, stability +5",
				apply: func(c *Campaign) {
					c.changeRelations("CZE", -40, -30)
					c.changeRelations("GBR", -10, -5)
					c.changeRelations("FRA", -10, -5)
					c.changeRelations("GER", 5, 0)
					c.Player().Capital *= 1.01
					c.Player().Stability += 5
					c.Flags[FlagZaolzie] = true
				}},
			{Label: "Offer Czechoslovakia support", Effect: "Germany −30, Czechoslovakia +40, France +10, stability −3",
				apply: func(c *Campaign) {
					c.changeRelations("GER", -30, -20)
					c.changeRelations("CZE", 40, 30)
					c.changeRelations("FRA", 10, 5)
					c.Player().Stability -= 3
				}},
			{Label: "Stay neutral", Effect: "Nothing changes"},
		}},
	{ID: "danzig_demands", Title: "Germany proposes a 'global settlement'", Year: 1938, Month: 10,
		Cond: func(c *Campaign) bool { return !c.Flags[FlagGermanAligned] },
		Text: "Ribbentrop demands Danzig and an extraterritorial road across Pomerania, and invites Poland to join the Anti-Comintern Pact against the USSR.",
		Choices: []EventChoice{
			{Label: "Accept: align with Germany", Effect: "Germany +40, France −25, UK −20, Soviet Union −20, stability −15",
				apply: func(c *Campaign) {
					c.changeRelations("GER", 40, 40)
					c.changeRelations("FRA", -25, -15)
					c.changeRelations("GBR", -20, -10)
					c.changeRelations("SOV", -20, -15)
					c.Player().Stability -= 15
					c.Flags[FlagGermanAligned] = true
					if t := c.treaty(c.me(), "FRA", TreatyAlliance); t != nil {
						c.removeTreaty(t)
						c.logf("diplomacy", "France denounces the Franco-Polish Alliance.")
					}
					c.Control["DAN"] = "GER"
					c.addTreaty(TreatyAlliance, c.me(), "GER", "Anti-Comintern Pact", "")
				}},
			{Label: "Refuse", Effect: "Germany −30, UK +20 (a British guarantee follows)",
				apply: func(c *Campaign) {
					c.changeRelations("GER", -30, -30)
					c.changeRelations("GBR", 20, 15)
					c.Flags[FlagBritishGuarantee] = true
					c.addTreaty(TreatyGuarantee, "GBR", c.me(), "British guarantee of Poland", "GER")
				}},
		}},
	{ID: "anschluss", Title: "Anschluss", Year: 1938, Month: 3,
		Cond: func(c *Campaign) bool { return c.Flags[FlagNazi] },
		Text: "German troops march into Austria. The Reich gains seven million people, gold reserves and a border with Hungary and Yugoslavia.",
		OnFire: func(c *Campaign) {
			c.annex("AUT", "GER", 1)
			g := c.Nations["GER"]
			g.BaseGDP *= 1.08
			g.Population += 6.7
			g.MilitaryStock *= 1.04
		},
		Choices: infoOnly},
	{ID: "prague", Title: "Germany occupies Prague", Year: 1939, Month: 3,
		Cond: func(c *Campaign) bool {
			return c.Flags[FlagNazi] && !c.allied(c.me(), "CZE") && c.Hostility("GER") > 0
		},
		Text: "Hitler tears up the Munich agreement: Bohemia and Moravia become a German protectorate, Slovakia a German satellite. Poland is now flanked from the south. The Škoda works arm the Wehrmacht.",
		OnFire: func(c *Campaign) {
			c.annex("CZE", "GER", 0.75)
			for i, r := range c.Regions {
				if r.Name == "Subcarpathian Ruthenia" {
					c.setRegionController(i, "HUN") // occupied by Hungary
				}
			}
			c.Nations["GER"].MilitaryStock += 2500 // Czechoslovak army equipment
		},
		Choices: infoOnly},
	{ID: "molotov_ribbentrop", Title: "The Molotov–Ribbentrop Pact", Year: 1939, Month: 8,
		Cond: func(c *Campaign) bool {
			return c.Flags[FlagNazi] && !c.allied(c.me(), "GER") && !c.allied(c.me(), "SOV") && c.Hostility("GER") >= 30
		},
		Text: "Germany and the Soviet Union sign a non-aggression pact. Rumours speak of a secret protocol dividing Eastern Europe into spheres of influence — with a line drawn through Poland.",
		OnFire: func(c *Campaign) {
			c.Flags[FlagPartitionPact] = true
			c.addTreaty(TreatyNAP, "GER", "SOV", "Molotov–Ribbentrop Pact", "").Secret = true
			c.changeRelations("SOV", -20, -20)
		},
		Choices: infoOnly},
	{ID: "operation_east", Title: "Germany proposes a joint campaign in the East", Year: 1939, Month: 9,
		Cond: func(c *Campaign) bool { return c.allied(c.me(), "GER") && !c.AtWar("SOV") },
		Text: "Berlin proposes that the Wehrmacht and the Polish Army strike the Soviet Union together. Poland would take Belarus and Ukraine as far as the Dnieper; Germany the Baltic and the rest.",
		Choices: []EventChoice{
			{Label: "March on Kiev and Minsk", Effect: "War with the Soviet Union, Germany fights alongside",
				apply: func(c *Campaign) {
					if err := c.DeclareWar("SOV"); err != nil {
						c.logf("warning", "%v", err)
					}
					// The Wehrmacht strikes on its own front.
					c.startAIWar("German-Soviet War", []string{"GER"}, []string{"SOV"})
				}},
			{Label: "Decline", Effect: "Germany −20",
				apply: func(c *Campaign) { c.changeRelations("GER", -20, -10) }},
		}},
	{ID: "france_attacked", Title: "Germany attacks France", Year: 1939, Month: 9, Watch: true,
		Cond: func(c *Campaign) bool {
			return c.aiWarBetween("GER", "FRA") != nil && c.allied(c.me(), "FRA") && !c.AtWar("GER") && !c.allied(c.me(), "GER")
		},
		Text: "The Wehrmacht has turned west and pours into the Low Countries and France. The Franco-Polish alliance obliges Poland to strike from the east — now, while most of the German army faces the Maginot Line. Stay out, and Poland may face Germany alone later.",
		Choices: []EventChoice{
			{Label: "Honour the alliance — attack Germany", Effect: "War with Germany, fighting alongside France and Britain",
				apply: func(c *Campaign) { c.joinWestAgainstGermany() }},
			{Label: "Stay out of the war", Effect: "The French alliance ends; France and Britain −40",
				apply: func(c *Campaign) {
					if t := c.treaty(c.me(), "FRA", TreatyAlliance); t != nil {
						c.removeTreaty(t)
					}
					c.changeRelations("FRA", -40, -30)
					c.changeRelations("GBR", -40, -20)
					c.changeRelations("GER", 10, 5)
					c.logf("diplomacy", "Poland stays out of the war; France calls it betrayal and the alliance is dead.")
				}},
		}},
	{ID: "potsdam", Title: "The peace conference", Year: 1940, Month: 1, Watch: true,
		Cond: func(c *Campaign) bool { return c.Flags[FlagGermanyDefeated] && c.Flags[FlagFoughtGermany] },
		Text: "Germany is defeated. The victors redraw the map of Central Europe, and Poland, which fought from the first day, presents its claims.",
		Choices: []EventChoice{
			{Label: "Claim East Prussia, Danzig, Pomerania and Silesia", Effect: "Large gains; Germany −50; minorities to resettle",
				apply: func(c *Campaign) {
					c.annexByName("East Prussia", "Danzig", "Pomerania", "Silesia")
					c.changeRelations("GER", -50, -40)
					c.Player().Stability -= 3
				}},
			{Label: "Claim East Prussia and Danzig only", Effect: "Moderate gains; Germany −20",
				apply: func(c *Campaign) {
					c.annexByName("East Prussia", "Danzig")
					c.changeRelations("GER", -20, -10)
				}},
		}},
	{ID: "reckoning", Title: "Judgement of the victors", Year: 1940, Month: 1, Watch: true,
		Cond: func(c *Campaign) bool {
			return c.Flags[FlagGermanyDefeated] && c.Flags[FlagGermanAligned] && !c.Flags[FlagFoughtGermany]
		},
		Text: "Germany is defeated — and Poland stood at its side. The victors meet to decide what becomes of Hitler's ally. Moscow wants back every acre Poland took from it; London and Washington will let Poland survive, disarmed and chastened.",
		OnFire: func(c *Campaign) {
			c.Flags[FlagGermanAligned] = false
			c.Player().Stability -= 10
		},
		Choices: []EventChoice{
			{Label: "Accept the victors' terms", Effect: "Land taken from the USSR returned; army cut by a third; reparations",
				apply: func(c *Campaign) { c.acceptReckoning() }},
			{Label: "Refuse — Poland keeps what it won", Effect: "The USSR attacks; the Western powers turn away",
				apply: func(c *Campaign) {
					for _, id := range []string{"FRA", "GBR", "USA"} {
						c.changeRelations(id, -40, -30)
					}
					if c.controller("SOV") == "SOV" && !c.Flags[FlagSovietDefeated] {
						c.startWar("SOV", false)
						c.logf("war", "WAR: Soviet Russia invades Poland to enforce the victors' verdict.")
					}
				}},
		}},
	{ID: "trinity", Title: "The atomic bomb", Year: 1945, Month: 7,
		Cond:    func(c *Campaign) bool { return !c.Tech.Researched["nuclear_weapon"] },
		Text:    "In the New Mexico desert the United States detonates the first atomic bomb. The balance of power will never be the same.",
		OnFire:  func(c *Campaign) { c.Flags[FlagUSBomb] = true },
		Choices: infoOnly},
	{ID: "trinity_second", Title: "The American bomb", Year: 1945, Month: 7,
		Cond:    func(c *Campaign) bool { return c.Tech.Researched["nuclear_weapon"] },
		Text:    "In the New Mexico desert the United States detonates its own atomic bomb. Poland is no longer the only nuclear power.",
		OnFire:  func(c *Campaign) { c.Flags[FlagUSBomb] = true },
		Choices: infoOnly},
	{ID: "united_nations", Title: "The United Nations", Year: 1945, Month: 10,
		Text:    "Fifty nations found the United Nations to keep the peace that the League could not.",
		OnFire:  func(c *Campaign) { c.Player().Stability += 2 },
		Choices: infoOnly},
	{ID: "iron_curtain", Title: "An iron curtain", Year: 1946, Month: 3,
		Cond: func(c *Campaign) bool {
			return c.controller("SOV") == "SOV" && !c.Flags[FlagSovietDefeated] && !c.allied(c.me(), "SOV")
		},
		Text: "'From Stettin in the Baltic to Trieste in the Adriatic, an iron curtain has descended across the Continent.' The wartime alliance is over; Moscow presses on its neighbours.",
		OnFire: func(c *Campaign) {
			c.Flags[FlagColdWar] = true
			c.changeRelations("SOV", -20, -15)
		},
		Choices: infoOnly},
	{ID: "marshall_plan", Title: "The Marshall Plan", Year: 1947, Month: 6,
		Cond: func(c *Campaign) bool { return !c.allied(c.me(), "SOV") && c.Nations["USA"].Relations > -20 },
		Text: "The United States offers grants to rebuild Europe — to every country that will open its books and its markets. Moscow forbids its clients to accept.",
		Choices: []EventChoice{
			{Label: "Accept American aid", Effect: "Treasury and capital grow; USA +15, Soviet Union −20",
				apply: func(c *Campaign) {
					p := c.Player()
					p.Treasury += 0.04 * p.GDP
					p.Capital += 0.06 * p.GDP
					c.Flags[FlagMarshall] = true
					c.changeRelations("USA", 15, 10)
					c.changeRelations("SOV", -20, -10)
				}},
			{Label: "Refuse", Effect: "Soviet Union +10",
				apply: func(c *Campaign) { c.changeRelations("SOV", 10, 5) }},
		}},
	{ID: "nato", Title: "The North Atlantic Treaty", Year: 1949, Month: 4,
		Cond: func(c *Campaign) bool { return c.Flags[FlagColdWar] && !c.allied(c.me(), "SOV") },
		Text: "The United States, Britain, France and their partners sign a mutual-defence treaty: an attack on one is an attack on all. Poland is invited.",
		Choices: []EventChoice{
			{Label: "Join NATO", Effect: "Alliances with the USA, Britain and France; Soviet Union −30",
				apply: func(c *Campaign) {
					for _, id := range []string{"USA", "GBR", "FRA"} {
						if old := c.treaty(c.me(), id, TreatyAlliance); old != nil {
							c.removeTreaty(old)
						}
						c.addTreaty(TreatyAlliance, c.me(), id, "North Atlantic Treaty", "")
					}
					c.Flags[FlagNATO] = true
					c.changeRelations("SOV", -30, -20)
				}},
			{Label: "Stay neutral", Effect: "Soviet Union +10",
				apply: func(c *Campaign) { c.changeRelations("SOV", 10, 5) }},
		}},
	{ID: "soviet_bomb", Title: "The Soviet bomb", Year: 1949, Month: 8,
		Cond:    func(c *Campaign) bool { return c.controller("SOV") == "SOV" && !c.Flags[FlagSovietDefeated] },
		Text:    "The Soviet Union tests its first atomic bomb, years earlier than the West expected.",
		OnFire:  func(c *Campaign) { c.Flags[FlagSovietBomb] = true },
		Choices: infoOnly},
	{ID: "stalin_dies", Title: "Stalin is dead", Year: 1953, Month: 3,
		Cond:    func(c *Campaign) bool { return c.controller("SOV") == "SOV" && !c.Flags[FlagSovietDefeated] },
		Text:    "The dictator dies. His successors speak of 'peaceful coexistence'.",
		OnFire:  func(c *Campaign) { c.changeRelations("SOV", 10, 10) },
		Choices: infoOnly},
	{ID: "common_market", Title: "The Common Market", Year: 1957, Month: 3,
		Cond: func(c *Campaign) bool {
			return !c.allied(c.me(), "SOV") && c.Politics.Regime != RegimeDictatorship
		},
		Text: "France, Italy, Germany and the Benelux sign the Treaty of Rome. Poland may apply to join the common market.",
		Choices: []EventChoice{
			{Label: "Join the European Community", Effect: "Trade +6%; France, Italy, Germany +10; Soviet Union −10",
				apply: func(c *Campaign) {
					c.Flags[FlagEEC] = true
					for _, id := range []string{"FRA", "ITA", "GER"} {
						c.changeRelations(id, 10, 5)
					}
					c.changeRelations("SOV", -10, -5)
				}},
			{Label: "Stay out", Effect: "Nothing changes"},
		}},
	{ID: "sputnik", Title: "Sputnik", Year: 1957, Month: 10,
		Text:    "An artificial moon circles the Earth, beeping. The space age has begun.",
		Choices: infoOnly},
	{ID: "year_of_africa", Title: "The Year of Africa", Year: 1960, Month: 1,
		Text: "Seventeen African states win independence. The colonial empires are ending.",
		OnFire: func(c *Campaign) {
			c.Nations["GBR"].BaseGDP *= 0.97
			c.Nations["FRA"].BaseGDP *= 0.97
		},
		Choices: infoOnly},
	{ID: "cuban_crisis", Title: "Thirteen days", Year: 1962, Month: 10,
		Cond:    func(c *Campaign) bool { return c.Flags[FlagColdWar] && c.Flags[FlagSovietBomb] },
		Text:    "Soviet missiles in Cuba bring the world to the edge of nuclear war. Then Moscow backs down.",
		OnFire:  func(c *Campaign) { c.Player().Stability -= 2 },
		Choices: infoOnly},
	{ID: "oil_crisis", Title: "The oil shock", Year: 1973, Month: 10,
		Text:    "Arab producers cut oil exports. Prices quadruple; the post-war boom is over.",
		Choices: infoOnly},
	{ID: "strikes_1980", Title: "Strikes on the coast", Year: 1980, Month: 8,
		Cond: func(c *Campaign) bool {
			return c.Politics.Regime == RegimeDictatorship || c.allied(c.me(), "SOV")
		},
		Text: "Shipyard workers in Gdańsk strike and demand free trade unions. Millions join them.",
		Choices: []EventChoice{
			{Label: "Negotiate and legalise the union", Effect: "Stability +5, legitimacy +15, Soviet Union −15",
				apply: func(c *Campaign) {
					c.Player().Stability += 5
					c.Politics.Legitimacy += 15
					c.changeRelations("SOV", -15, -10)
				}},
			{Label: "Martial law", Effect: "Stability −8, legitimacy −20, USA −15",
				apply: func(c *Campaign) {
					c.Player().Stability -= 8
					c.Politics.Legitimacy -= 20
					c.changeRelations("USA", -15, -10)
				}},
		}},
	{ID: "soviet_collapse", Title: "The Soviet Union collapses", Year: 1989, Month: 11,
		Cond: func(c *Campaign) bool { return c.controller("SOV") == "SOV" && !c.Flags[FlagSovietDefeated] },
		Text: "The Berlin Wall falls; within two years the Soviet Union itself breaks apart. Its army withdraws, its economy is in free fall.",
		OnFire: func(c *Campaign) {
			c.Flags[FlagSovietCollapse] = true
			s := c.Nations["SOV"]
			s.BaseGDP *= 0.75
			s.MilitaryStock *= 0.5
			c.RelationsReset("SOV", 0)
			c.Tension["SOV"] = 0
			if t := c.treaty(c.me(), "SOV", TreatyAlliance); t != nil {
				c.removeTreaty(t)
			}
			for i, r := range c.Regions {
				if c.RegionControl[i] == "SOV" && r.Owner == "GER" {
					delete(c.RegionControl, i) // German reunification
				}
			}
		},
		Choices: infoOnly},
	{ID: "european_union", Title: "Enlargement of the European Union", Year: 2004, Month: 5,
		Cond: func(c *Campaign) bool { return !c.Flags[FlagEEC] && c.Politics.Regime == RegimeDemocracy },
		Text: "The European Union opens its doors to Central Europe.",
		Choices: []EventChoice{
			{Label: "Join the European Union", Effect: "Trade +6%, structural funds",
				apply: func(c *Campaign) {
					c.Flags[FlagEEC] = true
					c.Player().Capital += 0.05 * c.Player().GDP
				}},
			{Label: "Stay out", Effect: "Nothing changes"},
		}},
	{ID: "pandemic", Title: "Pandemic", Year: 2020, Month: 3,
		Text:    "A new coronavirus spreads around the world. Borders close and economies stall.",
		OnFire:  func(c *Campaign) { c.Player().Stability -= 3 },
		Choices: infoOnly},
	{ID: "fission", Title: "Fission!", Year: 1938, Month: 12,
		Text:    "In Berlin, Hahn and Strassmann split the uranium nucleus. Physicists everywhere understand what it could mean.",
		Choices: infoOnly},
	{ID: "readiness_1939", Title: "Summer 1939", Year: 1939, Month: 8,
		textFn: func(c *Campaign) string {
			p := c.Player()
			ger, sov := c.Nations["GER"], c.Nations["SOV"]
			return fmt.Sprintf("Europe is on the brink of war. Military strength: Poland %.0f, Germany %.0f (%.1f×), "+
				"Soviet Union %.0f (%.1f×). GDP per capita: %.0f zł (historical ≈ 1000 zł in 1938 prices). "+
				"Watch the Diplomacy tab: a hostile power at full war readiness sends an ultimatum.",
				p.MilitaryStock, ger.MilitaryStock, ger.MilitaryStock/p.MilitaryStock,
				sov.MilitaryStock, sov.MilitaryStock/p.MilitaryStock, p.GDP/p.Population)
		},
		Choices: infoOnly},
}

var eventByID = func() map[string]*Event {
	m := map[string]*Event{}
	for i := range events {
		m[events[i].ID] = &events[i]
	}
	return m
}()

// checkEvents fires events whose date has come. Each event is evaluated
// once, at its date: if its condition does not hold then, it never fires.
func (c *Campaign) checkEvents() {
	for i := range events {
		ev := &events[i]
		if c.FiredEvents[ev.ID] || c.Date.Before(ev.Year, ev.Month) {
			continue
		}
		if !c.eventFor(ev) {
			c.FiredEvents[ev.ID] = true
			continue
		}
		cond := ev.Cond
		if !c.polish() && ev.AICond != nil {
			cond = ev.AICond
		}
		if cond != nil && !cond(c) {
			if !ev.Watch {
				c.FiredEvents[ev.ID] = true
			}
			continue
		}
		c.FiredEvents[ev.ID] = true
		if ev.OnFire != nil {
			ev.OnFire(c)
		}
		text := ev.Text
		if ev.textFn != nil {
			text = ev.textFn(c)
		}
		if ev.Only == "" {
			text = c.localise(text) // a nation's own events speak of Poland as Poland
		}
		if !c.polish() && ev.AIText != "" {
			text = ev.AIText
		}
		choices := c.eventChoices(ev)
		if !c.polish() && ev.Only == "" {
			local := make([]EventChoice, len(choices))
			for i, ch := range choices {
				local[i] = ch
				local[i].Label, local[i].Effect = c.localise(ch.Label), c.localise(ch.Effect)
				// "Defend the złoty": each nation defends its own money
				// (the złoty stays the game's unit of account, "mln zł").
				if cur := currencyOf[c.me()]; cur != "" {
					local[i].Label = strings.ReplaceAll(local[i].Label, "the złoty", "the "+cur)
				}
			}
			choices = local
		}
		c.PendingEvents = append(c.PendingEvents, PendingEvent{
			ID: ev.ID, Title: ev.Title, Text: text, Date: c.Date.String(), Choices: choices,
		})
		c.logf("event", "%s", ev.Title)
	}
	p := c.Player()
	p.Stability = clamp(p.Stability, 0, 100)
}

// ResolveEvent applies the player's choice for a pending event.
func (c *Campaign) ResolveEvent(id string, choice int) error {
	switch {
	case id == "coalition":
		return c.resolveCoalition(choice)
	case strings.HasPrefix(id, "peace:"):
		return c.resolvePeaceEvent(id, choice)
	case strings.HasPrefix(id, "ultimatum:"):
		return c.resolveUltimatum(id, choice)
	case strings.HasPrefix(id, "join:"), strings.HasPrefix(id, "partition:"):
		return c.resolveWarOffer(id, choice)
	case strings.HasPrefix(id, "fareast:"):
		return c.resolveFarEast(id, choice)
	}
	for i, pe := range c.PendingEvents {
		if pe.ID != id {
			continue
		}
		ev := eventByID[id]
		if ev == nil {
			return ErrUnknownEvent
		}
		choices := c.eventChoices(ev)
		if choice < 0 || choice >= len(choices) {
			return ErrUnknownEvent
		}
		if fn := choices[choice].apply; fn != nil {
			fn(c)
		}
		p := c.Player()
		p.Stability = clamp(p.Stability, 0, 100)
		p.Integration = clamp(p.Integration, 0, 1)
		label := choices[choice].Label
		if choice < len(pe.Choices) {
			label = pe.Choices[choice].Label // as the player saw it (localised)
		}
		c.PendingEvents = append(c.PendingEvents[:i], c.PendingEvents[i+1:]...)
		c.logf("event", "%s: %s", ev.Title, label)
		c.updateRating(p)
		return nil
	}
	return ErrUnknownEvent
}
