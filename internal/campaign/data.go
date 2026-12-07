package campaign

// Scenario data for January 1921. Figures are approximations meant for
// gameplay; see docs/POLAND_1921_PLAN.md (§7) for calibration sources.

// NewCampaign creates the 1921 scenario.
func NewCampaign(seed int64) *Campaign {
	c := &Campaign{
		Seed:         seed,
		Date:         Date{1921, 1},
		Nations:      map[string]*Nation{},
		Negotiations: map[string]int{},
		FiredEvents:  map[string]bool{},
		Flags:        map[string]bool{},
		Tech:         TechState{Researched: map[string]bool{}, Progress: map[string]float64{}},
	}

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

	type ai struct {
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
	for _, a := range []ai{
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
	} {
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
	}
	return 0
}
