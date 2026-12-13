package campaign

import "math/rand"

// Scenario data for January 1921. Figures are approximations meant for
// gameplay; see docs/POLAND_1921_PLAN.md (§7) for calibration sources.

// NewCampaign creates the 1921 scenario, played as Poland.
func NewCampaign(seed int64) *Campaign { return NewCampaignAs(seed, PlayerNation) }

// NewCampaignAs creates the 1921 scenario played as the given nation.
func NewCampaignAs(seed int64, player string) *Campaign {
	if nationPacks[player] == nil {
		player = PlayerNation
	}
	c := &Campaign{
		Seed:         seed,
		Date:         Date{1921, 1},
		Nations:      map[string]*Nation{},
		Negotiations: map[string]int{},
		FiredEvents:  map[string]bool{},
		Flags:        map[string]bool{},
		Tech:         TechState{Researched: map[string]bool{}, Progress: map[string]float64{}},
	}
	if player != PlayerNation {
		c.PlayerID = player
	}
	pk := c.pack()

	var me *Nation
	if c.polish() {
		poland := &Nation{
			ID: PlayerNation, Name: "Poland", OnMap: true, IsPlayer: true,
			Population: 27.2, PopGrowth: 0.015,
			GDP:            16000,
			HumanCapital:   1.0,
			Infrastructure: 1.0,
			Integration:    0.55,
			Utilization:    0.88,
			Inflation:      2.0, // the Polish mark is collapsing
			Treasury:       60,
			PrintingAvg:    25,
			Stability:      50,
			Budget: Budget{
				TaxRate:       0.10,
				SpendingRatio: 1.35,
				Shares: BudgetShares{
					Military: 0.40, Industry: 0.05, Infrastructure: 0.10,
					Education: 0.12, Science: 0.02, Administration: 0.31,
				},
			},
			MilitaryStock: 2600,
			Agenda:        "Survive between Germany and Soviet Russia.",
		}
		poland.Capital = 2.0 * poland.GDP
		poland.BaseGDP = poland.GDP
		poland.TFP = 1
		poland.TFP = poland.GDP / (c.potentialGDP(poland) * c.outputFactor(poland))
		c.addNation(poland)
		me = poland
	}

	rows := aiRows
	if !c.polish() {
		rows = append([]aiRow{polandRow}, aiRows...)
	}
	fortune := rand.New(rand.NewSource(seed*7717 + 13))
	for _, a := range rows {
		if a.id == player {
			me = c.playerNation(a, pk)
			c.addNation(me)
			continue
		}
		if v, ok := pk.Relations[a.id]; ok && !c.polish() {
			a.rel = v
		}
		if v, ok := pk.Interest[a.id]; ok && !c.polish() {
			a.interest = v
		}
		if ag, ok := agendaFor[player][a.id]; ok {
			a.agenda = ag
		}
		if !c.polish() && (a.cond == CondPoliticalDanzig || a.cond == CondPoliticalEastern) {
			a.cond, a.condAbove = "", 0 // demands on Poland's borders
		}
		// Fortune: no two campaigns' worlds are quite alike — each power's
		// interwar growth (±0.4% a year) and army (±8%) vary with the seed.
		a.growth += (fortune.Float64() - 0.5) * 0.008
		a.mil *= 0.92 + 0.16*fortune.Float64()
		c.addNation(&Nation{
			ID: a.id, Name: a.name, OnMap: a.onMap,
			Population: a.pop, PopGrowth: 0.01,
			GDP: a.gdp, BaseGDP: a.gdp, BaseGrowth: a.growth, CycleSens: a.sens,
			Relations: a.rel, RelationsBase: a.rel,
			CanLend: a.canLend, LendShare: a.lendShare, BaseRate: a.rate,
			Interest: a.interest, LoanCondition: a.cond, ConditionAbove: a.condAbove,
			TradeWeight: a.tradeWeight, MilitaryStock: a.mil,
			Stability: 60, Inflation: 0.03, Agenda: a.agenda,
		})
	}
	if !c.polish() {
		c.startAs(me, pk)
		return c
	}
	poland := me

	// Debts inherited in 1921.
	c.addInitialLoan("USA", "US relief & war supplies credit", 1500, 0.03, 600, 36, nil)
	c.addInitialLoan("FRA", "French military loan (1921)", 250, 0.05, 120, 0, []string{CondArmsPurchase})
	c.addInitialLoan("GBR", "British relief credit", 150, 0.04, 240, 24, nil)

	c.Military = newMilitary()
	c.Politics = newPolitics()
	c.Treaties = initialTreaties()
	c.Control = map[string]string{}
	c.Tension = map[string]float64{}
	c.RegionControl = map[int]string{}
	poland.MilitaryStock = c.militaryPower()
	c.Military.Power = poland.MilitaryStock
	c.updateRating(poland)
	c.logf("event", "January 1921. The war with Soviet Russia is over, the Treaty of Riga is being negotiated. "+
		"The Polish mark is collapsing and the budget is deep in deficit.")
	c.recordHistory()
	return c
}

// startAs finishes a game played as a nation other than Poland.
func (c *Campaign) startAs(me *Nation, pk *nationPack) {
	row := rowFor(me.ID)
	c.Military = c.newMilitaryFor(row, pk)
	c.Politics = newPoliticsFor(pk)
	c.Treaties = initialTreaties()
	c.Control = map[string]string{}
	c.Tension = map[string]float64{}
	c.RegionControl = map[int]string{}
	me.MilitaryStock = c.militaryPower()
	c.Military.Power = me.MilitaryStock
	c.updateRating(me)
	c.logf("event", "%s", pk.Intro)
	c.recordHistory()
}

func (c *Campaign) addNation(n *Nation) {
	c.Nations[n.ID] = n
	c.NationOrder = append(c.NationOrder, n.ID)
}

// worldCycle is the world business-cycle index (1.0 = normal) by date:
// post-war recovery, the boom of the late 1920s, the Great Depression and
// the slow recovery of the 1930s.
func worldCycle(d Date) float64 {
	points := []struct {
		y, m int
		v    float64
	}{
		{1921, 1, 0.97}, {1922, 6, 0.99}, {1924, 1, 1.0}, {1928, 6, 1.03},
		{1929, 9, 1.03}, {1930, 6, 0.96}, {1931, 6, 0.88}, {1932, 9, 0.82},
		{1934, 1, 0.86}, {1936, 1, 0.93}, {1937, 6, 0.98}, {1938, 6, 0.96},
	}
	for _, p := range lateCycle {
		points = append(points, struct {
			y, m int
			v    float64
		}{p.y, p.m, p.v})
	}
	idx := d.Index()
	if idx <= (Date{points[0].y, points[0].m}).Index() {
		return points[0].v
	}
	for i := 1; i < len(points); i++ {
		b := Date{points[i].y, points[i].m}.Index()
		if idx <= b {
			a := Date{points[i-1].y, points[i-1].m}.Index()
			t := float64(idx-a) / float64(b-a)
			return points[i-1].v + t*(points[i].v-points[i-1].v)
		}
	}
	return points[len(points)-1].v
}

// aiMilitaryShare is the share of GDP an AI nation spends on its armed
// forces, following the historical baseline (German rearmament from 1933,
// Soviet build-up in the 1930s).
func aiMilitaryShare(id string, d Date) float64 {
	y := d.Year
	switch id {
	case "GER":
		// Calibrated so that in 1939 the Wehrmacht is about 2.5–3× the
		// mobilised Polish army on the Polish front.
		switch {
		case y < 1933:
			return 0.01 // Versailles limits
		case y < 1935:
			return 0.02
		case y < 1937:
			return 0.04
		default:
			return 0.065
		}
	case "SOV":
		switch {
		case y < 1929:
			return 0.012
		case y < 1934:
			return 0.022
		case y < 1937:
			return 0.035
		default:
			return 0.05
		}
	case "FRA":
		if y >= 1936 {
			return 0.04
		}
		return 0.028
	case "GBR":
		if y >= 1936 {
			return 0.03
		}
		return 0.02
	case "JPN":
		switch {
		case y < 1931:
			return 0.016 // the Washington treaty fleet
		case y < 1937:
			return 0.022
		default:
			return 0.03
		}
	case "CHN":
		return 0.015 // the warlords' armies, then Nanking's
	default:
		return 0.02
	}
}

// aiGrowthBonus adds historical growth spurts (Soviet five-year plans,
// German rearmament boom).
func aiGrowthBonus(id string, d Date) float64 {
	switch id {
	case "SOV":
		if d.Year >= 1929 {
			return 0.04
		}
	case "GER":
		if d.Year >= 1933 && d.Year < 1939 {
			return 0.03
		}
	case "JPN":
		if d.Year >= 1932 && d.Year < 1941 {
			return 0.02 // Takahashi's recovery and the war economy
		}
	}
	return 0
}
