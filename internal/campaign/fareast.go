package campaign

import "math"

// The Far East: Japan and China as AI powers. Their history runs as the
// backdrop of the European game — Manchuria in 1931, the war with China
// from 1937, the border battles with the Soviet Union, the Axis, the oil
// embargo, Pearl Harbor and the drive south, and the surrender of 1945 —
// but every step has conditions, so the free game can go another way:
// a Japan beaten at Khalkhin Gol turns south, one that wins there or sees
// the Soviet Union collapsing may strike north instead, and no embargo
// means no Pearl Harbor.
//
// What it changes in Europe: the Soviet Union keeps an army in the Far
// East while Japan threatens it, and the United States and Britain split
// their forces between two oceans once the Pacific war begins.

// Far Eastern flags.
const (
	FlagJapanMilitarist = "jpn_militarist" // the army rules in Tokyo (from Manchuria)
	FlagJapanBeaten     = "jpn_beaten_north"
	FlagJapanNorthOpen  = "jpn_north_open"
	FlagJapanSovietPact = "jpn_sov_pact"
	FlagEmbargo         = "us_oil_embargo"
	FlagNoEmbargo       = "us_no_embargo"
	FlagPearlHarbor     = "jpn_pearl_harbor"
	FlagJapanDefeated   = "japan_defeated"
)

// TheatreAsia marks an AI war fought in Asia and the Pacific.
const TheatreAsia = "asia"

// hasFarEast: the campaign has Japan and China (saves from before do not).
func (c *Campaign) hasFarEast() bool {
	return c.Nations["JPN"] != nil && c.Nations["CHN"] != nil
}

// japanActive: Japan is an independent, undefeated power.
func (c *Campaign) japanActive() bool {
	return c.hasFarEast() && c.controller("JPN") == "JPN" && !c.Flags[FlagJapanDefeated]
}

// seaLinks join provinces across narrow seas for the Asian fronts (the map
// knows only land borders): the Japanese islands, Formosa, the Philippines,
// Malaya and the Indies.
var seaLinks = [][2]string{
	{"Western Japan", "Korea"}, {"Japan", "Western Japan"}, {"Japan", "Hokkaido"}, {"Hokkaido", "Far East"},
	{"Western Japan", "Formosa"}, {"Formosa", "Fujian"}, {"Formosa", "Philippines"},
	{"Philippines", "Mindanao"}, {"Mindanao", "Celebes"}, {"Mindanao", "British Borneo"},
	{"Malaya", "Sumatra"}, {"Sumatra", "Dutch East Indies"}, {"Borneo", "Dutch East Indies"},
	{"Celebes", "Borneo"}, {"Celebes", "Dutch New Guinea"}, {"Celebes", "Dutch East Indies"},
	{"Cambodia", "Malaya"}, {"Philippines", "Indochina (Annam & Tonkin)"},
}

// aiNeighbours: land neighbours and, in an Asian war, the sea links.
func (c *Campaign) aiNeighbours(w *AIWar, r int) []int {
	nb := c.Regions[r].Neighbours
	if w == nil || w.Theatre != TheatreAsia {
		return nb
	}
	name := c.Regions[r].Name
	out := nb
	for _, l := range seaLinks {
		other := ""
		switch name {
		case l[0]:
			other = l[1]
		case l[1]:
			other = l[0]
		}
		if other == "" {
			continue
		}
		if o := c.regionByName(other); o > 0 && !containsInt(out, o) {
			out = append(append([]int(nil), out...), o)
		}
	}
	return out
}

// inTheatre: an Asian war is fought east of India and the Yenisei (and in
// Alaska); the others in Europe, North Africa and the Middle East — west
// of the Urals and north of the Sahara — so that a war in Europe does not
// roll up Siberia or the colonies of Africa and India overland.
func (c *Campaign) inTheatre(w *AIWar, r int) bool {
	if w == nil || len(c.Regions) == 0 {
		return true
	}
	lon := -180 + c.Regions[r].X*0.4 // map tiles of 0.4° × 0.25° from 180°W, 75°N
	lat := 75 - c.Regions[r].Y*0.25
	if w.Theatre == TheatreAsia {
		return lon > 88 || lon < -130
	}
	return lon > -30 && lon < 60 && lat > 25
}

// asiaWeights: what the provinces of the Asian fronts are worth (people,
// industry, oil), in place of their area, which in Asia says little.
var asiaWeights = map[string]float64{
	"Japan": 7, "Western Japan": 3, "Hokkaido": 1, "Korea": 3, "Formosa": 1.5,
	"Manchuria": 3.2, "Northern Manchuria": 1, "North China": 3, "Shandong": 1.5, "Shanxi": 1.2,
	"Yangtze": 2.5, "Lower Yangtze": 4, "Hunan": 1.5, "South China": 2.5, "Fujian": 1.2, "Guangxi": 0.8,
	"Sichuan": 2.2, "Yunnan": 0.8, "Inner Mongolia": 0.8, "Tibet": 0.3, "Xinjiang": 0.5,
	"Philippines": 2, "Mindanao": 0.8, "Malaya": 2.2, "British Borneo": 0.6, "Hawaii": 1,
	"Dutch East Indies": 2, "Sumatra": 2.5, "Borneo": 1.8, "Celebes": 0.6, "Dutch New Guinea": 0.2,
	"Burma": 1.5, "Bengal": 2, "Indochina (Annam & Tonkin)": 2, "Laos": 0.5, "Cambodia": 1, "Far East": 1.5,
	"Irkutsk": 0.8, "Central Siberia": 0.4, "Yakutia": 0.2, "Kamchatka & Chukotka": 0.2, "Alaska": 0.3,
}

// aiValue: a province's worth to the fronts of an AI war.
func (c *Campaign) aiValue(w *AIWar, r int) float64 {
	if w != nil && w.Theatre == TheatreAsia {
		if v, ok := asiaWeights[c.Regions[r].Name]; ok {
			return v / 10
		}
	}
	return c.Regions[r].Value
}

// homeIslands: Japan's own provinces fall only at the end of a lost war.
var homeIslands = map[string]float64{"Japan": -88, "Western Japan": -80, "Hokkaido": -92, "Korea": -50, "Formosa": -30}

// aiHolds: a province that cannot be taken (yet) in this war.
func (c *Campaign) aiHolds(w *AIWar, r int) bool {
	if w == nil || w.Theatre != TheatreAsia {
		return false
	}
	owner, name := c.Regions[r].Owner, c.Regions[r].Name
	if !contains(w.SideA, owner) && !contains(w.SideB, owner) {
		return true // another war's land (China's, in the Pacific war)
	}
	if owner != "JPN" || !contains(w.SideA, "JPN") {
		return false
	}
	at, ok := homeIslands[name]
	if !ok {
		return false
	}
	seaPower := contains(w.SideB, "USA") || contains(w.SideB, "GBR")
	if !seaPower && name != "Korea" {
		return true // no fleet to cross to the islands
	}
	return w.Progress > at
}

// aiKeeps: a conquest given up last — Manchuria, Japan's since 1931, goes
// back only to a China that is winning.
func (c *Campaign) aiKeeps(w *AIWar, r int) bool {
	return w != nil && w.Theatre == TheatreAsia && c.Regions[r].Name == "Manchuria" && w.Progress > 0
}

// aiTaker: who takes a province on an AI front. In the Pacific the islands
// fall to the Americans' landings, not to whoever borders them by land.
func (c *Campaign) aiTaker(w *AIWar, from, r int) string {
	who := c.regionController(from)
	if w == nil || w.Theatre != TheatreAsia {
		return who
	}
	// Land of a nation outside this war (China's, retaken from Japan by
	// the Allies) goes back to it.
	if owner := c.Regions[r].Owner; !contains(w.SideA, owner) && !contains(w.SideB, owner) && c.Nations[owner] != nil &&
		c.controller(owner) == owner && !contains(w.SideA, who) == contains(w.SideA, "JPN") {
		return owner
	}
	for _, side := range [][]string{w.SideA, w.SideB} {
		if contains(side, who) && contains(side, "USA") && c.controller("USA") == "USA" && who != "USA" {
			name := c.Regions[r].Name
			for _, l := range seaLinks {
				if l[0] == name || l[1] == name {
					return "USA"
				}
			}
		}
	}
	return who
}

// pacificRamp: America and Britain bring their strength to the Pacific
// over two and a half years.
func pacificRamp(w *AIWar) float64 {
	return clamp(0.25+0.025*float64(w.Months), 0.25, 1)
}

// farEastShare: the part of a power's forces tied down in Asia, not
// available in Europe.
func (c *Campaign) farEastShare(id string) float64 {
	if !c.japanActive() {
		return 0
	}
	switch id {
	case "SOV":
		switch {
		case c.japanFights("SOV"):
			return 0.3
		case c.Flags[FlagPearlHarbor]:
			return 0.05 // Japan has gone south: the Siberian divisions come west
		case c.Flags[FlagJapanSovietPact]:
			return 0.08
		case !c.Date.Before(1931, 9):
			return 0.12 // the Kwantung Army stands on the Amur
		}
		return 0.04
	case "USA":
		if c.japanFights("USA") {
			return 0.4
		}
	case "GBR":
		if c.japanFights("GBR") {
			return 0.15
		}
	}
	return 0
}

// japanFights: Japan is at war with id (an AI war, or the player's).
func (c *Campaign) japanFights(id string) bool {
	if c.japanPlayed() {
		return c.AtWar(id)
	}
	if id == c.me() {
		return c.AtWar("JPN")
	}
	return c.aiWarBetween("JPN", id) != nil
}

// theatreShare: the part of a power's strength that fights in this war,
// when it fights in Europe and in Asia at once.
func (c *Campaign) theatreShare(id string, w *AIWar) float64 {
	if !c.hasFarEast() {
		return 1
	}
	asia := w.Theatre == TheatreAsia
	if id == "JPN" {
		china := c.aiWarBetween("JPN", "CHN")
		others := 0
		for _, o := range c.AIWars {
			if o.Theatre == TheatreAsia && o != china && (contains(o.SideA, "JPN") || contains(o.SideB, "JPN")) {
				others++
			}
		}
		switch {
		case china == nil || others == 0:
			return 1
		case w == china:
			return 0.4 // the China Expeditionary Army stays where it is
		default:
			return 0.6 / float64(others)
		}
	}
	if asia {
		f := 1.0
		if c.fightsInEurope(id) {
			f = c.farEastShare(id)
		}
		if id == "USA" || id == "GBR" {
			f *= pacificRamp(w)
		}
		return f
	}
	return 1 - c.farEastShare(id)
}

// fightsInEurope: id is in a war outside Asia.
func (c *Campaign) fightsInEurope(id string) bool {
	if id != c.me() && c.AtWar(id) {
		return true
	}
	for _, o := range c.AIWars {
		if o.Theatre != TheatreAsia && (contains(o.SideA, id) || contains(o.SideB, id)) {
			return true
		}
	}
	return false
}

// farEastWarDelta: China's depth — Japan wins battles but cannot finish
// China; a war against a still-standing China settles into a stalemate.
func (c *Campaign) farEastWarDelta(w *AIWar, delta float64) float64 {
	if w.Theatre != TheatreAsia {
		return delta
	}
	if contains(w.SideA, "JPN") && (contains(w.SideB, "USA") || contains(w.SideB, "GBR")) {
		// The opening months belong to the attacker; then across the
		// ocean every advance is slow, and Japan's reach ends at the
		// perimeter of 1942.
		if w.Months <= 6 {
			delta += 8
		}
		delta *= 0.6
		if w.Progress+delta > 60 {
			delta = math.Max(0, 60-w.Progress)
		}
	}
	if contains(w.SideB, "CHN") && delta < 0 {
		delta *= 0.5 // China holds on, but has little to attack with
	}
	if contains(w.SideB, "CHN") && delta > 0 {
		delta *= 0.4
		chn, jpn := c.Nations["CHN"], c.Nations["JPN"]
		if w.Progress+delta > 55 && chn != nil && jpn != nil && chn.MilitaryStock > 0.15*jpn.MilitaryStock {
			delta = math.Max(0, 55-w.Progress)
		}
	}
	return delta
}

// farEastAttrition: China trades space and men for time — its armies lose
// battles without being destroyed.
func (c *Campaign) farEastAttrition(w *AIWar, la, lb float64) (float64, float64) {
	if w.Theatre == TheatreAsia && contains(w.SideB, "CHN") {
		lb *= 0.4
		if w.Progress >= 50 {
			// The front has stalled: the long, quiet years of 1939–44.
			la, lb = la*0.3, lb*0.3
		}
	}
	return la, lb
}

// farEastTick: the Far East's turning points, each when its conditions hold.
func (c *Campaign) farEastTick() {
	if !c.hasFarEast() {
		return
	}
	if c.japanPlayed() {
		c.japanPlayerTick()
		c.chinaAfterTheWar()
		return
	}
	c.japanSurrender()
	if !c.japanActive() {
		c.chinaAfterTheWar()
		return
	}
	once := func(flag string, y, m int, cond bool) bool {
		if c.Flags[flag] || c.Date.Before(y, m) || !cond {
			return false
		}
		c.Flags[flag] = true
		return true
	}
	china := c.controller("CHN") == "CHN"

	// The Mukden incident: the Kwantung Army takes Manchuria; the
	// Depression has discredited the parties in Tokyo.
	if once("fe_manchuria", 1931, 9, china && worldCycle(c.Date) < 0.97) {
		c.Flags[FlagJapanMilitarist] = true
		if r := c.regionByName("Manchuria"); r > 0 && c.regionController(r) == "CHN" {
			c.setRegionController(r, "JPN")
		}
		c.logf("world", "The Mukden incident: the Kwantung Army seizes Manchuria and sets up the puppet state of Manchukuo. "+
			"The League of Nations protests; in Tokyo the army, not the cabinet, now makes policy.")
	}
	militarist := c.Flags[FlagJapanMilitarist]
	if once("fe_league", 1933, 3, militarist) {
		c.logf("world", "Japan walks out of the League of Nations rather than give up Manchuria.")
	}
	// The war with China.
	if once("fe_china_war", 1937, 7, militarist && china) {
		w := c.startAIWar("Second Sino-Japanese War", []string{"JPN"}, []string{"CHN"})
		w.Theatre = TheatreAsia
		w.Progress = 20 // Manchuria is Japan's already
		c.logf("world", "Shots at the Marco Polo Bridge near Peking become a full war: Japan invades China.")
	}
	// Khalkhin Gol: the border battle with the Red Army decides north or south.
	sov := c.controller("SOV") == "SOV" && !c.Flags[FlagSovietDefeated]
	if once("fe_nomonhan", 1939, 8, militarist && sov && !c.japanFights("SOV")) {
		red := c.Nations["SOV"].MilitaryStock * 0.12 * c.fightingQuality("SOV")
		kwantung := c.Nations["JPN"].MilitaryStock * 0.12 * c.fightingQuality("JPN")
		if c.AtWar("SOV") || c.aiAtWar("SOV") && c.me() != "SOV" {
			red *= 0.7 // the Red Army is busy in the west
		}
		if red >= kwantung*0.8 {
			c.Flags[FlagJapanBeaten] = true
			c.logf("world", "Khalkhin Gol: Soviet tanks and aircraft encircle the Japanese on the Mongolian border. "+
				"Tokyo draws the lesson — the north is closed; if Japan expands, it will be to the south.")
		} else {
			c.Flags[FlagJapanNorthOpen] = true
			c.logf("world", "Khalkhin Gol: the Kwantung Army holds the Red Army on the Mongolian border. "+
				"In Tokyo the 'strike north' faction gains ground.")
		}
		c.Nations["JPN"].MilitaryStock *= 0.98
	}
	// The Axis: Japan joins a Germany that is at war or has beaten France —
	// the side that looks like winning.
	if !c.Flags["fe_axis"] && !c.Date.Before(1940, 9) && militarist && c.Flags[FlagNazi] && c.controller("GER") == "GER" &&
		(c.aiAtWar("GER") || c.me() == "GER" && len(c.Wars) > 0 || c.controller("FRA") == "GER") {
		c.Flags["fe_axis"] = true
		if c.me() == "GER" {
			c.PendingEvents = append(c.PendingEvents, PendingEvent{
				ID: "fareast:axis", Title: "The Tripartite Pact", Date: c.Date.String(),
				Text: "Tokyo proposes a pact: Germany, Italy and Japan recognise each other's new order in Europe and in Asia, and promise " +
					"to help one another if attacked by a power not yet in the war — that is, the United States.",
				Choices: []EventChoice{
					{Label: "Sign", Effect: "Alliance with Japan; America must watch two oceans, but may come into the war through Japan"},
					{Label: "Decline", Effect: "Japan goes its own way"},
				},
			})
		} else {
			c.tripartitePact()
		}
	}
	// French Indochina: with France beaten, Japan moves in.
	if once("fe_indochina", 1940, 9, militarist && c.controller("FRA") != "FRA") {
		for _, name := range []string{"Indochina (Annam & Tonkin)", "Laos", "Cambodia"} {
			if r := c.regionByName(name); r > 0 && c.Regions[r].Owner == "FRA" && c.RegionControl[r] == "" {
				c.setRegionController(r, "JPN")
			}
		}
		c.logf("world", "Japanese troops enter French Indochina; the colonial government, cut off from a defeated France, gives way.")
	}
	// Neutrality with Moscow once the north is closed.
	if once(FlagJapanSovietPact, 1941, 4, c.Flags[FlagJapanBeaten] && sov && !c.japanFights("SOV")) {
		c.logf("world", "Japan and the Soviet Union sign a neutrality pact: Tokyo secures its back for the move south, Moscow for the war in the west.")
	}
	// The oil embargo.
	if !c.Flags["fe_embargo_asked"] && !c.Date.Before(1941, 7) && militarist && c.controller("USA") == "USA" &&
		(c.aiWarBetween("JPN", "CHN") != nil || c.Flags["fe_indochina"]) {
		c.Flags["fe_embargo_asked"] = true
		if c.me() == "USA" {
			c.PendingEvents = append(c.PendingEvents, PendingEvent{
				ID: "fareast:embargo", Title: "Oil for Japan", Date: c.Date.String(),
				Text: "Japan's armies are deep in China and now in Indochina. Four-fifths of its oil comes from American wells. " +
					"Freeze Japanese assets and stop the oil — or keep selling and keep the peace in the Pacific a while longer?",
				Choices: []EventChoice{
					{Label: "Embargo", Effect: "Japan must give up China or take the oil of the Indies by force"},
					{Label: "Keep selling", Effect: "No war in the Pacific for now; China, Britain and the Dutch are dismayed"},
				},
			})
		} else {
			c.Flags[FlagEmbargo] = true
			c.logf("world", "The United States, Britain and the Netherlands freeze Japanese assets and stop selling oil to Japan.")
		}
	}
	// Strike south: Pearl Harbor and the Indies (not while Japan fights in Siberia).
	if c.Flags[FlagEmbargo] && !c.Flags[FlagPearlHarbor] && !c.Date.Before(1941, 12) && !c.japanFights("USA") &&
		!c.japanFights("SOV") && c.controller("USA") == "USA" {
		c.Flags[FlagPearlHarbor] = true
		var b []string
		for _, id := range []string{"USA", "GBR"} {
			if c.controller(id) == id {
				b = append(b, id)
			}
		}
		b = append(b, "NLD")
		c.logf("world", "Japanese carriers strike the American fleet at Pearl Harbor; within hours Japanese troops land in Malaya and the Philippines.")
		if c.me() == "USA" {
			c.pearlHarborBlow()
		}
		if w := c.powerWar("Pacific War", []string{"JPN"}, b); w != nil {
			w.Theatre = TheatreAsia
		}
	}
	// Strike north: a Japan that won on the Mongolian border, or sees the
	// Soviet Union collapsing, attacks Siberia instead.
	if !c.Flags["fe_north"] && !c.Flags[FlagPearlHarbor] && !c.Date.Before(1941, 8) && sov && !c.japanFights("SOV") {
		gs := c.aiWarBetween("GER", "SOV")
		collapsing := gs != nil && (contains(gs.SideA, "GER") && gs.Progress > 50 || contains(gs.SideB, "GER") && gs.Progress < -50)
		if c.me() == "SOV" && c.AtWar("GER") {
			collapsing = c.occupiedShare() > 0.35
		}
		if collapsing || c.Flags[FlagJapanNorthOpen] && (gs != nil || c.me() == "SOV" && c.AtWar("GER")) {
			c.Flags["fe_north"] = true
			c.logf("world", "Japan tears up its promises and strikes north: the Kwantung Army crosses the Amur into the Soviet Far East.")
			if w := c.powerWar("Soviet-Japanese War", []string{"JPN"}, []string{"SOV"}); w != nil {
				w.Theatre = TheatreAsia
			}
		}
	}
	// August 1945: with Germany beaten the Red Army turns on Manchuria.
	if pw := c.pacificWar(); pw != nil && !c.Flags["fe_august_storm"] && c.Flags[FlagGermanyDefeated] && sov && !c.japanFights("SOV") &&
		!c.Date.Before(1945, 8) {
		c.Flags["fe_august_storm"] = true
		if c.me() == "SOV" {
			c.offerJoin(pw, false, "Germany is beaten. At Yalta you promised to enter the war against Japan three months after victory in Europe; "+
				"a million and a half men stand ready on the Manchurian border.")
		} else {
			c.joinAIWar(pw, "SOV", false)
			c.logf("world", "The Soviet Union declares war on Japan; its armies pour into Manchuria.")
		}
	}
}

// tripartitePact: Japan allied with Germany (and Italy).
func (c *Campaign) tripartitePact() {
	c.addTreaty(TreatyAlliance, "GER", "JPN", "Tripartite Pact", "")
	if c.allied("GER", "ITA") {
		c.addTreaty(TreatyAlliance, "ITA", "JPN", "Tripartite Pact", "")
	}
	c.logf("world", "The Tripartite Pact: Germany, Italy and Japan divide the world into spheres and promise to stand together against America.")
}

// pacificWar: Japan's war with the United States or Britain.
func (c *Campaign) pacificWar() *AIWar {
	for _, w := range c.AIWars {
		if w.Theatre == TheatreAsia && contains(w.SideA, "JPN") && (contains(w.SideB, "USA") || contains(w.SideB, "GBR")) {
			return w
		}
	}
	return nil
}

// japanSurrender: the American bomb, or the war lost at sea, ends Japan's war.
func (c *Campaign) japanSurrender() {
	pw := c.pacificWar()
	if pw == nil || c.Flags[FlagJapanDefeated] {
		return
	}
	bomb := c.Flags[FlagUSBomb] && contains(pw.SideB, "USA") && !c.Date.Before(1945, 8)
	if bomb || pw.Progress <= -100 {
		if bomb {
			c.logf("world", "Atomic bombs destroy Hiroshima and Nagasaki. The Emperor speaks on the radio: Japan accepts the terms of surrender.")
		}
		c.endAIWar(pw, false)
	}
}

// japanOccupied: the defeated empire gives back what it took.
func (c *Campaign) japanOccupied(winners []string) {
	c.Flags[FlagJapanDefeated] = true
	n := c.Nations["JPN"]
	n.MilitaryStock *= 0.03
	n.BaseGDP *= 0.55
	occ := winners[0]
	if contains(winners, "USA") && c.controller("USA") == "USA" {
		occ = "USA"
	}
	c.Control["JPN"] = occ
	// Everything taken in the Asian wars goes back to its owner.
	asia := &AIWar{Theatre: TheatreAsia}
	for r, o := range c.RegionControl {
		if o == "JPN" || c.Regions[r].Owner == "JPN" || o != c.Regions[r].Owner && c.inTheatre(asia, r) && (contains(winners, o) || o == "SOV") {
			delete(c.RegionControl, r)
		}
	}
	for _, name := range []string{"Korea", "Formosa"} {
		if r := c.regionByName(name); r > 0 {
			switch name {
			case "Formosa":
				c.setRegionController(r, "CHN")
			default:
				c.RegionControl[r] = occ
			}
		}
	}
	for _, w := range append([]*AIWar(nil), c.AIWars...) {
		if contains(w.SideA, "JPN") || contains(w.SideB, "JPN") {
			c.removeAIWar(w)
		}
	}
	c.logf("world", "Japan is occupied by %s; Manchuria, Formosa and the conquests in China and the south are given back.", nationLabel(c, occ))
}

// chinaAfterTheWar: the civil war that the Japanese war interrupted.
func (c *Campaign) chinaAfterTheWar() {
	if c.Flags["fe_prc"] || c.Date.Before(1949, 10) || c.controller("CHN") != "CHN" {
		return
	}
	c.Flags["fe_prc"] = true
	if r := c.regionByName("Formosa"); r > 0 && c.RegionControl[r] == "CHN" {
		delete(c.RegionControl, r) // the Nationalists keep the island
	}
	c.logf("world", "In Peking Mao Zedong proclaims the People's Republic of China; Chiang Kai-shek's government withdraws to Formosa.")
	if c.controller("SOV") == "SOV" && !c.Flags[FlagSovietCollapse] {
		c.Nations["CHN"].Agenda = "Rebuild under the Communist Party, in alliance with Moscow."
	}
}

// resolveFarEast handles the Far Eastern choices of the player.
func (c *Campaign) resolveFarEast(id string, choice int) error {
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
	switch id {
	case "fareast:axis":
		if choice == 0 {
			c.tripartitePact()
		} else {
			c.logf("diplomacy", "Berlin declines the Japanese pact; Tokyo will make its own decisions.")
		}
	case "fareast:bomb":
		c.resolveJapanBomb(choice)
	case "fareast:embargo":
		if choice == 0 {
			c.Flags[FlagEmbargo] = true
			c.logf("diplomacy", "Washington freezes Japanese assets; Britain and the Netherlands follow. Japan has oil for eighteen months.")
		} else {
			c.Flags[FlagNoEmbargo] = true
			c.changeRelations("GBR", -5, -2)
			c.logf("diplomacy", "American oil keeps flowing to Japan.")
		}
	default:
		return ErrUnknownEvent
	}
	return nil
}
