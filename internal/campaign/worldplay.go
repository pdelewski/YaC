package campaign

import (
	"fmt"
	"strings"
)

// The world seen from a seat other than Poland's: which events everyone
// lives through, the great wars when the player is the one attacked, the
// invasion of Poland when Poland is run by the computer, and the goals.

// Events every nation lives through (with the nations that are the actors
// and decide for themselves instead). The other events are Poland's.
var worldEvents = map[string][]string{
	"rapallo": nil, "crash": {"SOV"}, "axis": {"GER", "ITA"}, "hitler": {"GER"},
	"anschluss": {"GER"}, "munich": {"GER"}, "prague": {"GER"}, "molotov_ribbentrop": {"GER", "SOV"},
	"fission": nil, "trinity": {"USA"}, "trinity_second": {"USA"}, "united_nations": nil,
	"iron_curtain": nil, "marshall_plan": {"SOV", "USA"}, "nato": {"SOV", "USA"}, "soviet_bomb": {"SOV"},
	"stalin_dies": nil, "common_market": {"SOV", "USA"}, "sputnik": nil, "year_of_africa": nil,
	"cuban_crisis": nil, "oil_crisis": nil, "soviet_collapse": {"SOV"}, "pandemic": nil,
}

// World events whose choices make sense for any nation.
var anyChoiceEvents = map[string]bool{"crash": true, "marshall_plan": true, "nato": true, "common_market": true}

// Texts of world events when Poland is not the player (they speak of
// Poland as Poland).
var worldTexts = map[string]string{
	"rapallo": "Germany and Soviet Russia, the two outcasts of Versailles, restore relations and begin secret military cooperation. Both want Poland's borders revised.",
	"munich":  "Britain and France hand the Sudetenland to Germany. Czechoslovakia is defenceless.",
	"prague":  "Hitler tears up the Munich agreement: Bohemia and Moravia become a German protectorate, Slovakia a German satellite. The Škoda works arm the Wehrmacht.",
	"molotov_ribbentrop": "Germany and the Soviet Union sign a non-aggression pact. Rumours speak of a secret protocol dividing Eastern Europe " +
		"into spheres of influence — with a line drawn through Poland.",
}

// Conditions of world events when Poland is not the player.
var worldConds = map[string]func(c *Campaign) bool{
	"prague": func(c *Campaign) bool { return c.Flags[FlagNazi] && c.controller("CZE") == "CZE" },
	"molotov_ribbentrop": func(c *Campaign) bool {
		return c.Flags[FlagNazi] && c.controller("POL") == "POL" && !c.allied("GER", "POL")
	},
	"iron_curtain": func(c *Campaign) bool {
		return c.controller("SOV") == "SOV" && !c.Flags[FlagSovietDefeated] && (c.me() == "SOV" || !c.allied(c.me(), "SOV"))
	},
	"nato":          func(c *Campaign) bool { return c.Flags[FlagColdWar] && !c.allied(c.me(), "SOV") },
	"common_market": func(c *Campaign) bool { return !c.allied(c.me(), "SOV") && c.Politics.Regime != RegimeDictatorship },
}

func init() {
	for i := range events {
		ev := &events[i]
		if nf, ok := worldEvents[ev.ID]; ok {
			ev.World, ev.NotFor = true, nf
		}
		ev.AnyChoice = anyChoiceEvents[ev.ID]
		ev.AIText = worldTexts[ev.ID]
		ev.AICond = worldConds[ev.ID]
	}
	events = append(events, sovietEvents...)
	events = append(events, germanEvents...)
	events = append(events, aiTerror)
	eventByID = map[string]*Event{}
	for i := range events {
		eventByID[events[i].ID] = &events[i]
	}
}

// eventFor: does this event happen to the player?
func (c *Campaign) eventFor(ev *Event) bool {
	if ev.Only != "" {
		return ev.Only == c.me()
	}
	if c.polish() {
		return true
	}
	return ev.World && !contains(ev.NotFor, c.me())
}

// eventChoices: a world event's choices are Poland's unless they fit anyone.
func (c *Campaign) eventChoices(ev *Event) []EventChoice {
	if c.polish() || ev.Only != "" || ev.AnyChoice {
		return ev.Choices
	}
	return infoOnly
}

// ---------------------------------------------------------------------------
// Wars.

// readyAgainst: is a threat to a non-Polish player willing to go to war?
// (The great scripted wars start on their own; this is the pressure of an
// ultimatum.)
func (c *Campaign) readyAgainst(id string) bool {
	switch id {
	case "GER":
		return c.Flags[FlagNazi] && !c.Date.Before(1939, 9)
	case "ITA":
		return !c.Date.Before(1935, 10)
	case "SOV":
		return !c.Date.Before(1940, 1)
	}
	return false
}

// powerWar opens a great war: when the player is attacked it is the
// player's own war; when the player would be the aggressor nothing
// happens (the player decides); otherwise it is fought between the AIs.
func (c *Campaign) powerWar(name string, a, b []string) *AIWar {
	if contains(a, c.me()) {
		return nil
	}
	if contains(b, c.me()) {
		var allies []string
		for _, x := range b {
			if x != c.me() && c.controller(x) == x && c.Nations[x] != nil {
				allies = append(allies, x)
			}
		}
		for _, e := range a {
			if c.controller(e) != e || c.AtWar(e) {
				continue
			}
			w := c.startWar(e, false)
			for _, x := range allies {
				if !contains(w.Allies, x) {
					w.Allies = append(w.Allies, x)
				}
			}
		}
		if len(allies) > 0 {
			return c.startAIWar(name, a, allies)
		}
		return nil
	}
	return c.startAIWar(name, a, b)
}

// FlagPolandInvaded: the German invasion of Poland (Poland not played).
const FlagPolandInvaded = "poland_invaded"

// invadePoland: September 1939 when someone else is played. Germany attacks
// (with the USSR if the partition protocol was signed); France and Britain
// honour their guarantees — or the player decides whether to.
func (c *Campaign) invadePoland() {
	if c.polish() || c.me() == "GER" || c.Flags[FlagPolandInvaded] || c.Date.Before(1939, 9) || !c.Flags[FlagNazi] ||
		c.controller("GER") != "GER" || c.controller("POL") != "POL" || c.allied("GER", "POL") || c.AtWar("POL") {
		return
	}
	c.Flags[FlagPolandInvaded] = true
	w := c.startAIWar("Second World War", []string{"GER"}, []string{"POL"})
	c.logf("world", "Germany invades %s. The Second World War begins.", nationLabel(c, "POL"))
	for _, g := range []string{"FRA", "GBR"} {
		if c.controller(g) != g {
			continue
		}
		if g == c.me() {
			c.offerJoin(w, false, "Germany has invaded Poland. In March you guaranteed Polish independence; "+
				"Warsaw asks you to declare war on Germany now, while most of the Wehrmacht is in the east.")
			continue
		}
		c.joinAIWar(w, g, false)
	}
	if c.Flags[FlagPartitionPact] && c.controller("SOV") == "SOV" {
		if c.me() == "SOV" {
			c.PendingEvents = append(c.PendingEvents, PendingEvent{
				ID: "partition:POL", Title: "The secret protocol", Date: c.Date.String(),
				Text: "The Wehrmacht is deep in Poland. Berlin reminds Moscow of the protocol: the lands east of the Narew, Vistula and San " +
					"are the Soviet sphere. The Red Army can march in now — 'to protect the Ukrainian and Belarusian population'.",
				Choices: []EventChoice{
					{Label: "March in", Effect: "War with Poland; Germany fights it from the west"},
					{Label: "Stay out", Effect: "Germany takes all of Poland and stands on the Soviet border"},
				},
			})
		} else {
			// A war of its own: Britain and France do not fight the USSR.
			c.startAIWar("Soviet invasion of Poland", []string{"SOV"}, []string{"POL"})
		}
	}
}

// offerJoin asks the player whether to enter an AI war.
func (c *Campaign) offerJoin(w *AIWar, sideA bool, text string) {
	side := "b"
	if sideA {
		side = "a"
	}
	if c.Flags["asked:"+w.ID] {
		return // one offer per war
	}
	c.Flags["asked:"+w.ID] = true
	c.PendingEvents = append(c.PendingEvents, PendingEvent{
		ID: "join:" + w.ID + ":" + side, Title: "War: " + w.Name, Date: c.Date.String(), Text: text,
		Choices: []EventChoice{
			{Label: "Declare war", Effect: "Enter the war on their side"},
			{Label: "Stay out", Effect: "The war goes on without you; they will remember"},
		},
	})
}

// resolveWarOffer handles the join and partition events.
func (c *Campaign) resolveWarOffer(id string, choice int) error {
	idx := -1
	for i, pe := range c.PendingEvents {
		if pe.ID == id {
			idx = i
		}
	}
	if idx < 0 {
		return ErrUnknownEvent
	}
	c.PendingEvents = append(c.PendingEvents[:idx], c.PendingEvents[idx+1:]...)
	if strings.HasPrefix(id, "partition:") {
		victim := strings.TrimPrefix(id, "partition:")
		if choice == 0 && c.controller(victim) == victim && !c.AtWar(victim) {
			c.startWar(victim, true)
			if w := c.war(victim); w != nil && !contains(w.Allies, "GER") {
				w.Allies = append(w.Allies, "GER")
			}
		} else {
			c.logf("diplomacy", "The Red Army stays in its barracks; Germany will take all of %s.", nationLabel(c, victim))
		}
		return nil
	}
	parts := strings.Split(id, ":")
	if len(parts) != 3 {
		return ErrUnknownEvent
	}
	if choice == 0 {
		if err := c.JoinAIWar(parts[1], parts[2] == "a"); err != nil {
			c.logf("warning", "%v", err)
		}
		return nil
	}
	for _, aw := range c.AIWars {
		if aw.ID != parts[1] {
			continue
		}
		side := aw.SideB
		if parts[2] == "a" {
			side = aw.SideA
		}
		for _, x := range side {
			c.changeRelations(x, -30, -20)
		}
		c.logf("diplomacy", "%s stays out of the %s.", c.playerName(), aw.Name)
	}
	return nil
}

// barbarossaAgainstPlayer: Germany attacks the Soviet player, if it dares.
func (c *Campaign) barbarossaAgainstPlayer() {
	if c.AtWar("GER") || c.Flags["barbarossa"] {
		return
	}
	// Hitler counts on a rotten Red Army; after a purge of its generals he
	// is sure of it.
	force, det := c.attackForce("GER"), c.Deterrence("GER")
	need := 0.5
	if c.Flags["purge"] {
		need = 0.35
	}
	if force < need*det {
		if !c.Flags["barbarossa_deterred"] {
			c.Flags["barbarossa_deterred"] = true
			c.logf("warning", "German generals plan a campaign in the East, but the Red Army is too strong (%.0f against %.0f): Hitler waits.", force, det)
		}
		return
	}
	c.Flags["barbarossa"] = true
	c.logf("war", "Operation Barbarossa: three million German soldiers cross the Soviet border along its whole length.")
	if w := c.startWar("GER", false); w != nil {
		w.Surprise = true
	}
	if w := c.aiWarBetween("GER", "GBR"); w != nil {
		if pw := c.war("GER"); pw != nil && !contains(pw.Allies, "GBR") {
			pw.Allies = append(pw.Allies, "GBR")
		}
	}
}

// ---------------------------------------------------------------------------
// Soviet events.

var sovietEvents = []Event{
	{ID: "sov_nep", Only: "SOV", Title: "Kronstadt and the New Economic Policy", Year: 1921, Month: 3,
		Text: "The sailors of Kronstadt, heroes of 1917, rise against the Bolsheviks. Lenin tells the Tenth Party Congress that war communism " +
			"has failed: replace grain requisitions with a tax in kind, let peasants trade and small firms reopen.",
		Choices: []EventChoice{
			{Label: "Adopt the NEP", Effect: "Stability +10, capacity utilisation +, the Left Opposition grows",
				apply: func(c *Campaign) {
					p := c.Player()
					p.Stability += 10
					p.Utilization = 0.7
					c.Politics.Support["communists"] += 0.03
					c.Flags["nep"] = true
				}},
			{Label: "Hold to war communism", Effect: "Stability −10, the famine deepens; the state keeps all the grain",
				apply: func(c *Campaign) {
					p := c.Player()
					p.Stability -= 10
					p.Population -= 3
					p.Treasury += 200
				}},
		}},
	{ID: "sov_lenin", Only: "SOV", Title: "Lenin is dead", Year: 1924, Month: 1,
		Text: "Lenin dies after two years of strokes. His testament warns against Stalin's rudeness; Trotsky, Zinoviev, Kamenev and Bukharin manoeuvre for the succession.",
		Choices: []EventChoice{
			{Label: "Stalin: socialism in one country", Effect: "Army loyalty +10, legitimacy +5; the Left Opposition is crushed",
				apply: func(c *Campaign) {
					c.Politics.ArmyLoyalty += 10
					c.Politics.Legitimacy += 5
					c.Politics.Support["communists"] *= 0.5
					c.Flags["stalin"] = true
				}},
			{Label: "Trotsky: permanent revolution", Effect: "Science +, Western powers −15, army loyalty +5",
				apply: func(c *Campaign) {
					for _, id := range []string{"FRA", "GBR", "USA", "GER", "POL"} {
						c.changeRelations(id, -15, -10)
					}
					c.Politics.ArmyLoyalty += 5
					c.Player().HumanCapital += 0.05
				}},
			{Label: "Bukharin: keep the NEP", Effect: "Stability +5, growth stays market-led",
				apply: func(c *Campaign) { c.Player().Stability += 5 }},
		}},
	{ID: "sov_five_year", Only: "SOV", Title: "The First Five-Year Plan", Year: 1928, Month: 10,
		Text: "Gosplan proposes a leap: Magnitogorsk, the Dnieper dam, tractor works in Stalingrad and Kharkov — paid for by squeezing the peasants into collective farms.",
		Choices: []EventChoice{
			{Label: "Industrialise at any cost", Effect: "Capital +60% over the plan, plants in the Urals and Ukraine; stability −15, famine in Ukraine and Kazakhstan",
				apply: func(c *Campaign) {
					p := c.Player()
					p.Capital *= 1.25
					p.Stability -= 15
					p.Population -= 6
					c.Flags["five_year_plan"] = true
					for _, pr := range c.Provinces {
						add := map[string]map[string]int{
							"Urals":     {"steelworks": 3, "coal_mine": 2, "iron_mine": 2, "power": 2, "vehicle_works": 1},
							"Kharkov":   {"steelworks": 2, "power": 2, "vehicle_works": 1},
							"Tsaritsyn": {"vehicle_works": 1, "industry": 1},
							"Moscow":    {"industry": 3, "aircraft_works": 2, "arms_works": 2, "power": 2},
						}[pr.Name]
						for t, n := range add {
							for i := 0; i < n; i++ {
								c.addPlant(pr, t, false)
							}
						}
						if pr.Minorities["ukrainian"] > 0.5 || pr.Minorities["kazakh"] > 0.5 {
							pr.Loyalty -= 25
						}
					}
				}},
			{Label: "A balanced plan", Effect: "Capital +10%, stability unchanged",
				apply: func(c *Campaign) { c.Player().Capital *= 1.1 }},
		}},
	{ID: "sov_purge", Only: "SOV", Title: "The Great Terror", Year: 1937, Month: 6,
		Text: "Marshal Tukhachevsky and the high command are accused of a German-inspired plot. Yezhov's NKVD stands ready to purge the army, the party and the factories.",
		Choices: []EventChoice{
			{Label: "Purge the army", Effect: "Army loyalty +20 to the leader; the officer corps is gutted (armed forces −25%), stability −5",
				apply: func(c *Campaign) {
					c.Politics.ArmyLoyalty += 20
					for k := range c.Military.Units {
						c.Military.Units[k] *= 0.75
					}
					c.Player().Stability -= 5
					c.Flags["purge"] = true
				}},
			{Label: "Spare the generals", Effect: "Army loyalty −10; the Red Army keeps its best commanders",
				apply: func(c *Campaign) { c.Politics.ArmyLoyalty -= 10 }},
		}},
	{ID: "sov_pact", Only: "SOV", Title: "Ribbentrop in Moscow", Year: 1939, Month: 8,
		Cond: func(c *Campaign) bool { return c.Flags[FlagNazi] && c.controller("POL") == "POL" && !c.AtWar("GER") },
		Text: "Talks with Britain and France have stalled: Poland will not let the Red Army cross its territory. Hitler sends Ribbentrop with an offer: " +
			"a pact of non-aggression and a secret protocol — eastern Poland, the Baltic states and Bessarabia for the USSR.",
		Choices: []EventChoice{
			{Label: "Sign the pact and the protocol", Effect: "Germany will invade Poland; the Soviet sphere is ours to take",
				apply: func(c *Campaign) {
					c.Flags[FlagPartitionPact] = true
					c.addTreaty(TreatyNAP, "GER", "SOV", "Molotov–Ribbentrop Pact", "").Secret = true
					c.changeRelations("GER", 30, 20)
					c.changeRelations("FRA", -20, -10)
					c.changeRelations("GBR", -20, -10)
				}},
			{Label: "Refuse: collective security", Effect: "France and Britain +15; Germany −20",
				apply: func(c *Campaign) {
					c.changeRelations("FRA", 15, 10)
					c.changeRelations("GBR", 15, 10)
					c.changeRelations("GER", -20, -10)
				}},
		}},
}

// ---------------------------------------------------------------------------
// Goals for the other nations.

var sovietGoals = []Goal{
	{ID: "sov_currency", Name: "The chervonets", Description: "Introduce a stable currency before 1925.",
		DeadlineYear: 1925, DeadlineMonth: 1,
		check: func(c *Campaign) bool { return c.Player().CurrencyReformed }},
	{ID: "sov_industry", Name: "Catch up and overtake", Description: "Have a larger economy than Germany before June 1941.",
		DeadlineYear: 1941, DeadlineMonth: 6,
		check: func(c *Campaign) bool { return c.Player().GDP > c.Nations["GER"].GDP }},
	{ID: "sov_moscow", Name: "Moscow holds", Description: "Hold Moscow and Petrograd on 1 January 1946.",
		DeadlineYear: 1946, DeadlineMonth: 1, AtDate: true,
		check: func(c *Campaign) bool { return c.controlsRegion("Moscow") && c.controlsRegion("Petrograd") }},
	{ID: "sov_berlin", Name: "The banner over the Reichstag", Description: "Take Berlin.",
		check: func(c *Campaign) bool { return c.controlsRegion("Brandenburg & Berlin") }},
	{ID: "sov_bomb", Name: "Our own bomb", Description: "Build a nuclear weapon before 1950.",
		DeadlineYear: 1950, DeadlineMonth: 1,
		check: func(c *Campaign) bool { return c.Tech.Researched["nuclear_weapon"] }},
	{ID: "sov_superpower", Name: "Superpower", Description: "Have a larger economy than the United States.",
		check: func(c *Campaign) bool { return c.Player().GDP > c.Nations["USA"].GDP }},
}

// goalsFor: the scenario goals of the nation played.
func (c *Campaign) goals() []Goal {
	if c.polish() {
		return Goals
	}
	switch c.me() {
	case "SOV":
		return sovietGoals
	case "GER":
		return germanGoals
	case "JPN":
		return japaneseGoals
	}
	rival := map[string]string{"GER": "FRA", "FRA": "GER", "GBR": "USA", "USA": "GBR", "ITA": "FRA"}[c.me()]
	return []Goal{
		{ID: "currency", Name: "Sound money", Description: "Keep inflation under 5% in 1925.",
			DeadlineYear: 1925, DeadlineMonth: 1, AtDate: true,
			check: func(c *Campaign) bool { return c.Player().Inflation < 0.05 }},
		{ID: "rival", Name: "First among equals", Description: fmt.Sprintf("Have a larger economy than %s.", nationLabel(c, rival)),
			check: func(c *Campaign) bool { return c.Player().GDP > c.Nations[rival].GDP }},
		{ID: "survive_war", Name: "Through the storm", Description: "Remain independent on 1 January 1946.",
			DeadlineYear: 1946, DeadlineMonth: 1, AtDate: true,
			check: func(c *Campaign) bool { return !c.GameOver }},
		{ID: "bomb", Name: "The bomb", Description: "Build a nuclear weapon before 1946.",
			DeadlineYear: 1946, DeadlineMonth: 1,
			check: func(c *Campaign) bool { return c.Tech.Researched["nuclear_weapon"] }},
		{ID: "rich", Name: "Rich country", Description: "Reach a GDP per capita of 5,000 zł (1927 prices).",
			check: func(c *Campaign) bool { p := c.Player(); return p.GDP/p.Population >= 5000 }},
	}
}

// aiTerror: the purge of the Red Army when the USSR is run by the computer
// (outside the Polish campaign, which is calibrated without it).
var aiTerror = Event{ID: "sov_purge_ai", World: true, NotFor: []string{"SOV"}, Title: "The Great Terror", Year: 1937, Month: 6,
	Cond: func(c *Campaign) bool { return !c.polish() && c.controller("SOV") == "SOV" },
	Text: "Marshal Tukhachevsky and the Soviet high command are shot as German spies. In two years the NKVD kills or imprisons three of five marshals " +
		"and tens of thousands of officers. The Red Army is as large as ever — and leaderless.",
	OnFire: func(c *Campaign) {
		c.Nations["SOV"].MilitaryStock *= 0.85
		c.Flags["purge"] = true
	},
	Choices: infoOnly}
