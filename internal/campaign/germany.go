package campaign

import (
	"fmt"
	"strings"
)

// Germany played: Weimar's crises, and every step from Hitler's
// chancellorship to Barbarossa as the player's own decision. Without the
// player's say-so none of Germany's wars start.

// Flags of the German path.
const (
	FlagGerRuhr       = "ger_passive_resistance"
	FlagGerRevision   = "ger_revision" // an authoritarian Germany rearms without Hitler
	FlagGerRhineland  = "ger_rhineland"
	FlagGerSudeten    = "ger_sudetenland"
	FlagGerBarbarossa = "barbarossa"
)

// germanyRearms: a government that tears up Versailles.
func germanyRearms(c *Campaign) bool { return c.Flags[FlagNazi] || c.Flags[FlagGerRevision] }

var germanEvents = []Event{
	{ID: "ger_ruhr", Only: "GER", Title: "The French occupy the Ruhr", Year: 1923, Month: 1,
		Text: "Germany is behind with its coal deliveries. Poincaré sends French and Belgian troops into the Ruhr to take the reparations at the pit-head. " +
			"Berlin can call the miners and railwaymen out on strike and pay their wages — with the printing press.",
		Choices: []EventChoice{
			{Label: "Passive resistance", Effect: "Stability +5 for now; the Reichsbank prints the strike pay — inflation explodes, France −15",
				apply: func(c *Campaign) {
					p := c.Player()
					p.PrintingAvg = p.GDP / 12 * 0.45 // the strike pay is printed
					p.Inflation = 3
					p.Stability += 5
					p.GDP *= 0.92
					c.changeRelations("FRA", -15, -10)
					c.Flags[FlagGerRuhr] = true
				}},
			{Label: "Comply and deliver", Effect: "Stability −10, the nationalists grow; France +10, the mark holds",
				apply: func(c *Campaign) {
					c.Player().Stability -= 10
					c.Politics.Support["endecja"] += 0.03
					c.Politics.Support["sanacja"] += 0.02
					c.changeRelations("FRA", 10, 5)
				}},
		}},
	{ID: "ger_rentenmark", Only: "GER", Title: "The Rentenmark and the Dawes Plan", Year: 1923, Month: 11,
		Cond: func(c *Campaign) bool { return !c.Player().CurrencyReformed },
		Text: "Hjalmar Schacht proposes a new currency backed by a mortgage on German land and industry: one Rentenmark for a trillion paper marks. " +
			"An American committee under Charles Dawes offers to scale reparations to what Germany can pay — and a loan to restart the economy.",
		Choices: []EventChoice{
			{Label: "The Rentenmark and the Dawes loan", Effect: "Inflation is broken; an American loan of 800 is offered; stability +10",
				apply: func(c *Campaign) {
					p := c.Player()
					p.CurrencyReformed = true
					p.Inflation, p.PrintingAvg = 0.03, 0
					p.Stability += 10
					c.Flags[FlagCurrencyReform] = true
					c.changeRelations("USA", 10, 5)
					c.changeRelations("FRA", 10, 5)
					c.addOffer("USA", AgreementLoan, Terms{Amount: 800, InterestRate: 0.07, DurationMonths: 300, GraceMonths: 24},
						"The Dawes loan: 800 at 7% for 25 years, to restart German industry.", 6)
					c.logf("economy", "The Rentenmark replaces the paper mark: a trillion to one. Inflation is broken.")
				}},
			{Label: "A new currency without foreign help", Effect: "Inflation is broken; no loan, the treasury pays for the reserve (−300)",
				apply: func(c *Campaign) {
					p := c.Player()
					p.CurrencyReformed = true
					p.Inflation, p.PrintingAvg = 0.05, 0
					p.Treasury -= 300
					c.Flags[FlagCurrencyReform] = true
				}},
		}},
	{ID: "ger_locarno", Only: "GER", Title: "Locarno", Year: 1925, Month: 10,
		Text: "Stresemann can guarantee Germany's western border with France and Belgium — and leave the eastern border with Poland and Czechoslovakia open. " +
			"In return: the evacuation of the Rhineland and a seat in the League of Nations.",
		Choices: []EventChoice{
			{Label: "Sign at Locarno", Effect: "France +20, Britain +15, stability +5; the east stays open",
				apply: func(c *Campaign) {
					c.changeRelations("FRA", 20, 10)
					c.changeRelations("GBR", 15, 10)
					c.changeRelations("POL", -5, -5)
					c.Player().Stability += 5
					c.Flags["locarno"] = true
				}},
			{Label: "No guarantees", Effect: "France −10; the nationalists approve",
				apply: func(c *Campaign) {
					c.changeRelations("FRA", -10, -5)
					c.Politics.Support["endecja"] += 0.02
				}},
		}},
	{ID: "ger_hitler", Only: "GER", Title: "Hindenburg's choice", Year: 1933, Month: 1,
		Text: "Six million unemployed. The National Socialists are the largest party in the Reichstag, the Communists the third. " +
			"Papen and the President's circle believe they can 'hire' Hitler as Chancellor and keep him in check; General Schleicher " +
			"offers a cabinet of the army and the unions instead. Or the Republic can be defended as it is.",
		Choices: []EventChoice{
			{Label: "Appoint Hitler Chancellor", Effect: "Dictatorship within months: rearmament, revision of every border, war when you choose. France, Poland and the USSR −20",
				apply: func(c *Campaign) {
					c.Flags[FlagNazi] = true
					pol := &c.Politics
					pol.Regime = RegimeDictatorship
					pol.Government = []string{"sanacja"}
					pol.Policies["press"] = "censored"
					pol.Policies["minorities"] = "assimilation"
					pol.ArmyLoyalty += 10
					pol.Legitimacy += 5
					c.Player().Stability += 8
					for _, id := range []string{"FRA", "POL", "SOV", "CZE"} {
						c.changeRelations(id, -20, -15)
					}
					c.changeRelations("ITA", 10, 5)
					c.logf("politics", "The Reichstag burns; the Enabling Act gives the Chancellor the power to make laws. The Republic is over.")
				}},
			{Label: "Schleicher: a cabinet of the generals", Effect: "Authoritarian rule; rearmament and revision without Hitler; France −10",
				apply: func(c *Campaign) {
					c.Flags[FlagGerRevision] = true
					pol := &c.Politics
					pol.Regime = RegimeAuthoritarian
					pol.Government = []string{"endecja", "chadecja"}
					pol.ArmyLoyalty += 10
					c.Politics.Support["sanacja"] *= 0.6
					c.changeRelations("FRA", -10, -5)
				}},
			{Label: "Defend the Republic", Effect: "The Republic survives; stability −10, the street fights go on",
				apply: func(c *Campaign) {
					c.Player().Stability -= 10
					c.Politics.Support["sanacja"] *= 0.7
					c.changeRelations("FRA", 10, 5)
					c.changeRelations("GBR", 10, 5)
				}},
		}},
	{ID: "ger_rearm", Only: "GER", Title: "Conscription", Year: 1935, Month: 3,
		Cond: germanyRearms,
		Text: "The Treaty of Versailles limits the army to 100,000 men. The general staff has the plans ready for 36 divisions and an air force that officially does not exist.",
		Choices: []EventChoice{
			{Label: "Announce conscription and the Luftwaffe", Effect: "Infantry +12, the secret air force comes into the open (fighters +40, bombers +20), stability +5; France and Britain −10, Poland −10",
				apply: func(c *Campaign) {
					c.Military.Units["infantry"] += 12
					c.Military.Units["fighter"] += 40
					c.Military.Units["bomber"] += 20
					c.Player().Stability += 5
					for _, id := range []string{"FRA", "GBR", "POL"} {
						c.changeRelations(id, -10, -5)
					}
					c.logf("war", "Germany reintroduces conscription and unveils the Luftwaffe. Versailles is dead.")
				}},
			{Label: "Rearm in secret", Effect: "Infantry +4; nobody protests",
				apply: func(c *Campaign) { c.Military.Units["infantry"] += 4 }},
		}},
	{ID: "ger_rhineland", Only: "GER", Title: "The Rhineland", Year: 1936, Month: 3,
		Cond: germanyRearms,
		Text: "The Rhineland is German but demilitarised. Three battalions could march into Cologne tomorrow; the generals have orders to retreat if the French army moves.",
		Choices: []EventChoice{
			{Label: "March in", Effect: "Stability +5, Westphalia and the Rhine can be fortified; France −15, Britain −5",
				apply: func(c *Campaign) {
					c.Flags[FlagGerRhineland] = true
					c.Player().Stability += 5
					c.changeRelations("FRA", -15, -10)
					c.changeRelations("GBR", -5, -3)
					c.Politics.Legitimacy += 5
				}},
			{Label: "Not yet", Effect: "Nothing changes"},
		}},
	{ID: "ger_axis", Only: "GER", Title: "Mussolini's offer", Year: 1936, Month: 10,
		Cond: func(c *Campaign) bool { return c.Flags[FlagNazi] && c.controller("ITA") == "ITA" },
		Text: "Italy, condemned by the League for its war in Abyssinia, turns to Berlin. Mussolini proposes an 'axis' around which Europe will revolve.",
		Choices: []EventChoice{
			{Label: "The Rome–Berlin Axis", Effect: "A pact of friendship with Italy (Mussolini promises nothing more); Britain and France −5",
				apply: func(c *Campaign) {
					c.addTreaty(TreatyNAP, "GER", "ITA", "Rome–Berlin Axis", "")
					c.changeRelations("ITA", 20, 10)
					c.changeRelations("GBR", -5, -3)
					c.changeRelations("FRA", -5, -3)
				}},
			{Label: "Keep a free hand", Effect: "Italy −10",
				apply: func(c *Campaign) { c.changeRelations("ITA", -10, -5) }},
		}},
	{ID: "ger_anschluss", Only: "GER", Title: "Austria", Year: 1938, Month: 3,
		Cond: func(c *Campaign) bool { return germanyRearms(c) && c.controller("AUT") == "AUT" },
		Text: "Chancellor Schuschnigg calls a plebiscite on Austrian independence. The Austrian Nazis wait for a signal; the army can be in Vienna in two days. Mussolini, once Austria's protector, will not move.",
		Choices: []EventChoice{
			{Label: "The Anschluss", Effect: "Austria joins the Reich: GDP +8%, 6.7 million people, a border with Hungary and Yugoslavia; France and Britain −10",
				apply: func(c *Campaign) {
					c.annex("AUT", "GER", 1)
					c.Player().Stability += 5
					c.Military.Units["infantry"] += 4
					c.changeRelations("FRA", -10, -5)
					c.changeRelations("GBR", -10, -5)
					c.changeRelations("CZE", -15, -10)
					c.logf("world", "German troops march into Austria. Vienna cheers; Austria is a province of the Reich.")
				}},
			{Label: "Leave Austria alone", Effect: "Nothing changes"},
		}},
	{ID: "ger_sudeten", Only: "GER", Title: "The Sudetenland", Year: 1938, Month: 9,
		Cond: func(c *Campaign) bool { return c.Flags[FlagNazi] && c.controller("CZE") == "CZE" && !c.AtWar("CZE") },
		textFn: func(c *Campaign) string {
			s := "Three million Germans live in the Czechoslovak borderlands, behind the Czech fortifications. Henlein's party demands union with the Reich. "
			if c.allied("FRA", "CZE") {
				s += "France is bound to Czechoslovakia by alliance — but Chamberlain and Daladier will fly to Munich rather than fight."
			}
			return s
		},
		Choices: []EventChoice{
			{Label: "Demand it at Munich", Effect: "Britain and France give way: the Sudetenland and the Czech fortifications are German; Czechoslovakia is defenceless",
				apply: func(c *Campaign) {
					c.Flags[FlagGerSudeten] = true
					g, cz := c.Player(), c.Nations["CZE"]
					g.BaseGDP *= 1.03
					g.GDP *= 1.03
					g.Population += 3.5
					cz.BaseGDP *= 0.75
					cz.GDP *= 0.75
					cz.Population -= 3.5
					cz.MilitaryStock *= 0.4
					if t := c.treaty("FRA", "CZE", TreatyAlliance); t != nil {
						c.removeTreaty(t)
					}
					c.changeRelations("CZE", -40, -30)
					c.Player().Stability += 5
					c.logf("world", "Munich: Britain and France hand the Sudetenland to Germany. Czechoslovakia loses its fortifications and its allies.")
				}},
			{Label: "Invade Czechoslovakia now", Effect: "War with Czechoslovakia — and with France, if it keeps its word",
				apply: func(c *Campaign) {
					if err := c.DeclareWar("CZE"); err != nil {
						c.logf("warning", "%v", err)
					}
				}},
			{Label: "Let it rest", Effect: "Nothing changes"},
		}},
	{ID: "ger_prague", Only: "GER", Title: "Prague", Year: 1939, Month: 3,
		Cond: func(c *Campaign) bool {
			return c.Flags[FlagGerSudeten] && c.controller("CZE") == "CZE" && !c.AtWar("CZE")
		},
		Text: "What is left of Czechoslovakia is falling apart: Slovakia wants independence, Hungary wants Ruthenia. President Hácha can be summoned to Berlin and made to sign. " +
			"The Škoda works and the arms of forty Czech divisions are the prize — but London will understand that no agreement with Germany means anything.",
		Choices: []EventChoice{
			{Label: "Take Prague", Effect: "Bohemia and Moravia become a protectorate: Czech arms for ten divisions; Britain guarantees Poland",
				apply: func(c *Campaign) {
					c.annex("CZE", "GER", 0.75)
					for i, r := range c.Regions {
						if r.Name == "Subcarpathian Ruthenia" {
							c.setRegionController(i, "HUN")
						}
					}
					c.Military.Units["armour"] += 4
					c.Military.Units["artillery"] += 8
					c.Military.Units["infantry"] += 6
					c.Military.Units["fighter"] += 6
					c.changeRelations("GBR", -25, -15)
					c.changeRelations("FRA", -15, -10)
					c.changeRelations("POL", -20, -15)
					if c.controller("POL") == "POL" && c.controller("GBR") == "GBR" {
						c.addTreaty(TreatyGuarantee, "GBR", "POL", "British guarantee of Poland", "GER")
						c.logf("diplomacy", "Chamberlain tells the Commons: Britain and France will defend %s's independence.", nationLabel(c, "POL"))
					}
				}},
			{Label: "Respect Munich", Effect: "Britain +10; Czechoslovakia survives",
				apply: func(c *Campaign) { c.changeRelations("GBR", 10, 5) }},
		}},
	{ID: "ger_steel", Only: "GER", Title: "The Pact of Steel", Year: 1939, Month: 5,
		Cond: func(c *Campaign) bool {
			return c.treaty("GER", "ITA", TreatyNAP) != nil && !c.allied("GER", "ITA") && c.controller("ITA") == "ITA"
		},
		Text: "Ciano comes to Berlin. Mussolini wants the Axis turned into a military alliance — though he warns that Italy will not be ready for a great war before 1943.",
		Choices: []EventChoice{
			{Label: "Sign the Pact of Steel", Effect: "An alliance with Italy: it will join our war when it sees victory — the Mediterranean and Africa open to us; Britain and France −5",
				apply: func(c *Campaign) {
					c.addTreaty(TreatyAlliance, "GER", "ITA", "Pact of Steel", "")
					c.changeRelations("ITA", 10, 5)
					c.changeRelations("GBR", -5, -3)
					c.changeRelations("FRA", -5, -3)
				}},
			{Label: "Keep Italy at arm's length", Effect: "No alliance: Italy stays out of our wars"},
		}},
	{ID: "ger_pact", Only: "GER", Title: "Ribbentrop to Moscow", Year: 1939, Month: 8,
		Cond: func(c *Campaign) bool {
			return c.Flags[FlagNazi] && c.controller("SOV") == "SOV" && !c.AtWar("SOV") && c.controller("POL") == "POL"
		},
		Text: "The British and French missions in Moscow are getting nowhere: Poland will not let the Red Army in. Stalin is open to a better offer. " +
			"A pact of non-aggression would spare Germany a war on two fronts — the price is a secret protocol: eastern Poland, the Baltic states and Bessarabia to the Soviet sphere.",
		Choices: []EventChoice{
			{Label: "Sign the pact and the protocol", Effect: "No eastern front; the USSR takes its share of Poland; Soviet raw materials for Germany",
				apply: func(c *Campaign) {
					c.Flags[FlagPartitionPact] = true
					c.addTreaty(TreatyNAP, "GER", "SOV", "Molotov–Ribbentrop Pact", "").Secret = true
					c.changeRelations("SOV", 40, 30)
					c.changeRelations("POL", -10, -10)
					c.logf("diplomacy", "Ribbentrop and Molotov sign a non-aggression pact in Moscow. The secret protocol divides Eastern Europe.")
				}},
			{Label: "No deals with Bolsheviks", Effect: "The USSR stays hostile; a war with Poland may bring the Red Army in",
				apply: func(c *Campaign) { c.changeRelations("SOV", -10, -5) }},
		}},
	{ID: "ger_weiss", Only: "GER", Title: "Case White", Year: 1939, Month: 9, Watch: true,
		Cond: func(c *Campaign) bool {
			return c.Flags[FlagNazi] && c.controller("POL") == "POL" && !c.AtWar("POL") && !c.allied("GER", "POL")
		},
		textFn: func(c *Campaign) string {
			s := "Poland has refused to give up Danzig and a road across the corridor. The army stands on three sides of Poland: Pomerania, Silesia, " +
				"East Prussia" + map[bool]string{true: " and Slovakia", false: ""}[c.controller("CZE") == "GER"] + ". "
			if c.Flags[FlagPartitionPact] {
				s += "The pact with Moscow means the Red Army will march in from the east. "
			}
			if c.treaty("GBR", "POL", TreatyGuarantee) != nil || c.allied("FRA", "POL") {
				s += "Britain and France have promised to fight for Poland. Hitler bets they will not."
			}
			return s
		},
		Choices: []EventChoice{
			{Label: "Invade Poland", Effect: "War with Poland and its allies",
				apply: func(c *Campaign) {
					if err := c.DeclareWar("POL"); err != nil {
						c.logf("warning", "%v", err)
						return
					}
					if c.Flags[FlagPartitionPact] && c.controller("SOV") == "SOV" {
						c.startAIWar("Soviet invasion of Poland", []string{"SOV"}, []string{"POL"})
						if w := c.war("POL"); w != nil && !contains(w.Allies, "SOV") {
							w.Allies = append(w.Allies, "SOV")
						}
					}
				}},
			{Label: "Wait", Effect: "Nothing happens; the question will come back"},
		}},
	{ID: "ger_gelb", Only: "GER", Title: "Case Yellow", Year: 1940, Month: 5, Watch: true,
		Cond: func(c *Campaign) bool { return c.Flags[FlagNazi] && c.controller("FRA") == "FRA" },
		textFn: func(c *Campaign) string {
			s := "The Wehrmacht stands on the western border. The old plan is a march through Belgium, as in 1914 — exactly what the Allies expect, " +
				"with their best armies waiting on the Belgian border. Manstein proposes the opposite: the panzers through the Ardennes, " +
				"which the French think impassable, to the Channel behind the Allied armies."
			if !c.AtWar("FRA") {
				s = "France has not gone to war. " + s
			}
			return s
		},
		Choices: []EventChoice{
			{Label: "Sickle cut: through the Ardennes", Effect: "Offensive in the West; the Allied armies in Belgium are cut off (France −35%)",
				apply: func(c *Campaign) { c.westOffensive(true) }},
			{Label: "The Schlieffen way: through Belgium", Effect: "Offensive in the West, head-on",
				apply: func(c *Campaign) { c.westOffensive(false) }},
			{Label: "Stay on the defensive", Effect: "The 'phoney war' goes on"},
		}},
	{ID: "ger_barbarossa", Only: "GER", Title: "Operation Barbarossa", Year: 1941, Month: 6, Watch: true,
		Cond: func(c *Campaign) bool {
			return c.Flags[FlagNazi] && c.controller("SOV") == "SOV" && !c.AtWar("SOV") && !c.Flags[FlagGerBarbarossa]
		},
		textFn: func(c *Campaign) string {
			s := fmt.Sprintf("Directive 21: crush Soviet Russia in a rapid campaign. Three army groups — North to Leningrad, Centre to Moscow, South to Kiev. "+
				"Our army is %s; the Red Army %s, %s. ", fmtNum(c.warPowerNow()), fmtNum(c.Nations["SOV"].MilitaryStock),
				map[bool]string{true: "its officer corps gutted by the purges", false: "its commanders intact"}[c.Flags["purge"]])
			if c.AtWar("GBR") {
				s += "Britain is still fighting: this means a war on two fronts. "
			}
			if c.treaty("GER", "SOV", TreatyNAP) != nil {
				s += "The pact with Stalin would be broken; Soviet grain and oil stop."
			}
			return s
		},
		Choices: []EventChoice{
			{Label: "Launch Barbarossa", Effect: "War with the Soviet Union",
				apply: func(c *Campaign) {
					c.Flags[FlagGerBarbarossa] = true
					if err := c.DeclareWar("SOV"); err != nil {
						c.logf("warning", "%v", err)
						return
					}
					c.logf("war", "Operation Barbarossa: three million German soldiers cross the Soviet border from the Baltic to the Black Sea.")
				}},
			{Label: "Keep the pact", Effect: "Peace in the East — for now"},
		}},
}

// westOffensive: the attack on France.
func (c *Campaign) westOffensive(ardennes bool) {
	if !c.AtWar("FRA") {
		if err := c.DeclareWar("FRA"); err != nil {
			c.logf("warning", "%v", err)
			return
		}
	}
	w := c.war("FRA")
	if w == nil {
		return
	}
	w.Posture = "attack"
	c.Flags["fall_gelb"] = true
	// The Low Countries are overrun in days (eighteen for Belgium): the way
	// round the Maginot Line. Their colonies stay out of it.
	var overrun []string
	for _, name := range []string{"Netherlands", "Belgium", "Luxembourg"} {
		r := c.regionByName(name)
		if r <= 0 {
			continue
		}
		o := c.regionController(r)
		if o == c.me() || o != c.Regions[r].Owner || c.allied(c.me(), o) {
			continue
		}
		c.setRegionController(r, c.me())
		overrun = append(overrun, name)
		c.changeRelations(o, -60, -40)
	}
	if len(overrun) > 0 {
		c.changeRelations("USA", -10, -5)
		c.logf("war", "%s overrun: the way round the Maginot Line is open.", strings.Join(overrun, ", "))
	}
	if ardennes {
		f := c.Nations["FRA"]
		f.MilitaryStock *= 0.65
		c.logf("war", "The panzers come out of the Ardennes at Sedan and race for the Channel. The best Allied armies are trapped in Belgium.")
	} else {
		c.logf("war", "The German army attacks through Belgium and the Netherlands.")
	}
}

// victimAlliesJoin: when the player attacks a nation, those who promised
// to defend it may declare war (historically Britain and France for Poland).
func (c *Campaign) victimAlliesJoin(victim string) {
	if c.polish() {
		return
	}
	for _, t := range append([]*Treaty(nil), c.Treaties...) {
		if !t.Has(victim) || t.Against != "" && t.Against != c.me() {
			continue
		}
		if t.Type != TreatyAlliance && !(t.Type == TreatyGuarantee && t.B == victim) {
			continue
		}
		ally := t.Other(victim)
		if ally == c.me() || c.controller(ally) != ally || c.AtWar(ally) || c.allied(ally, c.me()) {
			continue
		}
		if !c.profile(ally).Great && c.rng().Float64() < 0.5 {
			c.logf("warning", "%s does not come to the aid of %s.", c.Nations[ally].Name, nationLabel(c, victim))
			continue
		}
		c.startWar(ally, false)
		if n := len(c.Log); n > 0 {
			c.Log[n-1].Text = fmt.Sprintf("WAR: %s declares war on %s, honouring its word to %s.", c.Nations[ally].Name, c.playerName(), nationLabel(c, victim))
		}
	}
}

var germanGoals = []Goal{
	{ID: "ger_mark", Name: "Sound money", Description: "Break inflation before 1925.",
		DeadlineYear: 1925, DeadlineMonth: 1,
		check: func(c *Campaign) bool { return c.Player().CurrencyReformed && c.Player().Inflation < 0.1 }},
	{ID: "ger_versailles", Name: "Versailles torn up", Description: "Have a larger army than France before 1939.",
		DeadlineYear: 1939, DeadlineMonth: 1,
		check: func(c *Campaign) bool { return c.militaryPower() > c.Nations["FRA"].MilitaryStock }},
	{ID: "ger_vienna", Name: "Greater Germany", Description: "Unite Austria with the Reich.",
		check: func(c *Campaign) bool { return c.controller("AUT") == "GER" }},
	{ID: "ger_paris", Name: "Paris", Description: "Take Paris.",
		check: func(c *Campaign) bool { return c.controlsRegion("Île-de-France") }},
	{ID: "ger_moscow", Name: "Moscow", Description: "Take Moscow before 1943.",
		DeadlineYear: 1943, DeadlineMonth: 1,
		check: func(c *Campaign) bool { return c.controlsRegion("Moscow") }},
	{ID: "ger_survive", Name: "The Reich stands", Description: "Hold Berlin on 1 January 1946.",
		DeadlineYear: 1946, DeadlineMonth: 1, AtDate: true,
		check: func(c *Campaign) bool { return c.controlsRegion("Brandenburg & Berlin") }},
}

// sovietSphere: the Polish lands east of the line of the secret protocol
// (as amended in September 1939).
var sovietSphere = map[string]bool{"Wilno Land": true, "Nowogródek Voivodeship": true, "Polesie Voivodeship": true,
	"Wołyń Voivodeship": true, "Białystok Voivodeship": true, "Lwów Voivodeship": true,
	"Stanisławów Voivodeship": true, "Tarnopol Voivodeship": true}

// partitionPoland: when a German player makes peace with a beaten Poland
// and the protocol was signed, Poland is divided along its line: the east
// to the USSR, the rest to Germany; Poland ceases to exist.
func (c *Campaign) partitionPoland() {
	if c.me() != "GER" || !c.Flags[FlagPartitionPact] || c.controller("POL") != "POL" {
		return
	}
	sov := c.controller("SOV") == "SOV" && !c.AtWar("SOV")
	var ours, theirs []string
	for i, reg := range c.Regions {
		if reg.Owner != "POL" {
			continue
		}
		if sovietSphere[reg.Name] && sov {
			c.RegionControl[i] = "SOV"
			c.markAnnexed(i)
			theirs = append(theirs, reg.Name)
			continue
		}
		if c.regionController(i) != c.me() || !c.Annexed[i] {
			c.annexRegion(i)
			ours = append(ours, reg.Name)
		}
	}
	for _, w := range append([]*AIWar(nil), c.AIWars...) {
		if contains(w.SideB, "POL") || contains(w.SideA, "POL") {
			c.removeAIWar(w)
		}
	}
	for _, t := range append([]*Treaty(nil), c.Treaties...) {
		if t.Has("POL") {
			c.removeTreaty(t)
		}
	}
	c.Control["POL"] = "GER"
	c.Nations["POL"].MilitaryStock = 0
	c.Tension["POL"] = 0
	c.logf("world", "The partition of %s: Germany and the Soviet Union meet on the Bug. Germany takes %d provinces, the Soviet Union %d.",
		nationLabel(c, "POL"), len(ours), len(theirs))
}

// heldFromHome: r is reached from the player's home land (1921 or annexed)
// through provinces the player holds.
func (c *Campaign) heldFromHome(r int) bool {
	seen := map[int]bool{r: true}
	queue := []int{r}
	for len(queue) > 0 {
		x := queue[0]
		queue = queue[1:]
		for _, nb := range c.Regions[x].Neighbours {
			if seen[nb] || c.regionController(nb) != c.me() {
				continue
			}
			if c.Regions[nb].Owner == c.me() || c.Annexed[nb] {
				return true
			}
			seen[nb] = true
			queue = append(queue, nb)
		}
	}
	return false
}

// italyEntersWar: an Italy allied to a German player waits for the fall of
// France, then declares war on France and Britain to share the spoils
// (10 June 1940) — Libya against Egypt, the Alps, the Mediterranean.
func (c *Campaign) italyEntersWar() {
	if c.me() != "GER" || c.Flags["ita_at_war"] || !c.allied("GER", "ITA") || c.controller("ITA") != "ITA" || c.Date.Before(1940, 6) {
		return
	}
	var foes []string
	for _, id := range []string{"FRA", "GBR"} {
		if c.AtWar(id) && c.controller(id) == id {
			foes = append(foes, id)
		}
	}
	if len(foes) == 0 {
		return
	}
	// Mussolini needs "a few thousand dead to sit at the peace table":
	// France must be falling.
	falling := false
	for _, name := range []string{"Île-de-France", "Nord", "Alsace-Lorraine"} {
		if r := c.regionByName(name); r > 0 && c.regionController(r) == "GER" {
			falling = true
		}
	}
	if !falling && c.Date.Before(1941, 6) {
		return
	}
	c.Flags["ita_at_war"] = true
	for _, id := range foes {
		if w := c.war(id); w != nil && !containsStr(w.Allies, "ITA") {
			w.Allies = append(w.Allies, "ITA")
		}
	}
	c.startAIWar("Second World War", []string{"ITA"}, foes)
	c.logf("war", "Italy declares war on %s: Mussolini wants a seat at the peace table. Libya faces Egypt; the Mediterranean is a battlefield.", strings.Join(func() []string {
		var n []string
		for _, id := range foes {
			n = append(n, nationLabel(c, id))
		}
		return n
	}(), " and "))
}
