package campaign

import "math"

// Economic model constants.
const (
	capitalShare     = 0.35 // α in the production function
	depreciation     = 0.03 // annual capital depreciation
	participation    = 0.45 // share of population in the labour force
	baseUnemployment = 0.04
	milDepreciation  = 0.012 // monthly wear of military stock
	researchPerZloty = 5.0   // research points per mln zł of science spending
	// techProductivityScale damps the productivity effects listed in the tech
	// tree (calibrated so that a full tree adds ~25% to output).
	techProductivityScale = 0.4
)

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

// effectiveCycle is the business cycle as felt by the player's economy.
// Foreign debt makes the economy more exposed to the world cycle.
func (c *Campaign) effectiveCycle(n *Nation) float64 {
	sens := 1.4 + 1.5*c.ForeignDebt()/math.Max(n.GDP, 1)
	return 1 + (worldCycle(c.Date)-1)*sens
}

// tradeFactor is the GDP effect of market access: trade agreements help,
// a customs war hurts.
func (c *Campaign) tradeFactor() float64 {
	f := 1.0
	for _, a := range c.activeAgreements(AgreementTrade) {
		f += c.Nations[a.Partner].TradeWeight * a.Terms.TariffCut * 0.12
	}
	if c.Flags[FlagCustomsWar] {
		f -= 0.04
	}
	if c.Flags[FlagGdynia] {
		f += 0.02
	}
	if c.Flags[FlagEEC] {
		f += 0.06 // common market
	}
	if len(c.AIWars) > 0 && len(c.Wars) == 0 {
		f -= 0.03 // world war disrupts neutral trade
	}
	return f
}

// potentialGDP evaluates the production function
// GDP = A · K^α · (L·H)^(1-α) · modifiers.
func (c *Campaign) potentialGDP(n *Nation) float64 {
	labour := n.Population * participation
	mods := c.techModifiers()
	a := n.TFP * (1 + techProductivityScale*mods.Productivity) * math.Pow(n.Infrastructure, 0.25) * (0.92 + 0.08*n.Integration)
	return a * math.Pow(n.Capital, capitalShare) * math.Pow(labour*n.HumanCapital, 1-capitalShare)
}

// outputFactor converts potential into actual output: capacity utilisation,
// market access, the business cycle and the damage done by inflation.
func (c *Campaign) outputFactor(n *Nation) float64 {
	inflPenalty := 1 / (1 + 0.05*math.Max(0, n.Inflation-0.1))
	war := 1.0
	if n.IsPlayer {
		war = 1 - c.occupiedShare()
		if len(c.Wars) > 0 {
			war *= 0.9                          // mobilised labour, disrupted transport
			war *= 1 - 0.25*c.Industry.Shortage // factories without steel or power
		}
	}
	return n.Utilization * c.tradeFactor() * c.effectiveCycle(n) * inflPenalty * war
}

// economyTick runs one month of the player's economy.
func (c *Campaign) economyTick() {
	n := c.Player()
	mods := c.techModifiers()
	cycle := c.effectiveCycle(n)

	// --- Output -----------------------------------------------------------
	n.GDP = c.potentialGDP(n) * c.outputFactor(n)
	monthlyGDP := n.GDP / 12
	slack := 1.2*math.Max(0, 1-cycle) + 0.3*(1-n.Utilization)
	if len(c.Wars) > 0 {
		// The army and the war industries take the unemployed: every
		// belligerent of 1939–45 ran short of labour, not of jobs.
		slack *= 0.25
	}
	n.Unemployment = clamp(baseUnemployment+slack, 0, 0.5)

	// --- Revenue ----------------------------------------------------------
	b := &n.Budget
	b.TaxRate = clamp(b.TaxRate, 0.05, 0.25)
	if c.hasActiveCondition(CondAdviser) && b.SpendingRatio > 1.0 {
		b.SpendingRatio = 1.0 // the foreign financial adviser vetoes deficits
	}
	b.SpendingRatio = clamp(b.SpendingRatio, 0.5, 2.0)
	b.Shares = b.Shares.normalised()

	efficiency := (0.6 + 0.4*n.Integration) * (1 + mods.TaxEfficiency)
	if n.Stability < 30 {
		efficiency *= 0.85 + 0.005*n.Stability
	}
	// Olivera–Tanzi effect: inflation erodes the real value of taxes.
	tax := monthlyGDP * b.TaxRate * efficiency / (1 + 0.3*math.Min(n.Inflation, 5))
	tax *= 1 - c.Politics.Unrest // disloyal provinces evade taxes

	rep := BudgetReport{TaxRevenue: tax}
	for _, a := range c.activeAgreements(AgreementTrade) {
		rep.CustomsLoss += tax * c.Nations[a.Partner].TradeWeight * a.Terms.TariffCut * 0.08
	}
	for _, a := range c.activeAgreements(AgreementConcession) {
		rep.ConcessionCost += a.Terms.Amount * a.Terms.InterestRate / 12
	}
	rep.RawTrade = c.rawTradeBalance()
	rep.Revenue = tax - rep.CustomsLoss - rep.ConcessionCost + rep.RawTrade
	rep.DebtService = c.DebtServiceLast

	// --- Spending ---------------------------------------------------------
	spending := math.Max(0, rep.Revenue) * b.SpendingRatio
	rep.Projects = c.projectSpending()
	n.Treasury += rep.Revenue - spending - rep.Projects
	if n.Treasury < 0 {
		rep.Printed = -n.Treasury // deficit financed by the central bank
		n.Treasury = 0
	}
	rep.Spending = spending
	rep.Balance = rep.Revenue - spending - rep.Projects - rep.DebtService
	s := b.Shares
	rep.Lines = BudgetShares{
		Military: spending * s.Military, Industry: spending * s.Industry,
		Infrastructure: spending * s.Infrastructure, Education: spending * s.Education,
		Science: spending * s.Science, Administration: spending * s.Administration,
	}
	c.LastBudget = rep

	// --- Inflation --------------------------------------------------------
	// Printing is smoothed so a one-off expense raises inflation for a while
	// instead of being treated as if it were repeated every month.
	if rep.Printed > 0.002*n.GDP && (n.PrintingAvg < 0.3*rep.Printed || c.Date.Month == 1) {
		c.logf("warning", "The treasury is empty: %.0f mln zł of spending and projects were paid with printed money. Inflation will rise — lower the spending ratio or slow the projects.", rep.Printed)
	}
	n.PrintingAvg += 0.15 * (rep.Printed - n.PrintingAvg)
	x := n.PrintingAvg * 12 / math.Max(n.GDP, 1) // money printed, share of GDP per year
	target := 0.02 + 20*x + 400*x*x
	if !n.CurrencyReformed {
		target = math.Max(target, 0.15) // nobody trusts the Polish mark
	}
	n.Inflation += 0.15 * (target - n.Inflation)
	n.Inflation = clamp(n.Inflation, -0.1, 10) // an economy in ruins: printing against almost no output
	if n.CurrencyReformed && n.Inflation > 1.0 {
		n.CurrencyReformed = false
		n.Stability -= 10
		c.logf("warning", "The %s has collapsed: inflation above 100%%. A new currency reform is needed.", currencyOf[c.me()])
	}

	// --- Capital, infrastructure, human capital ---------------------------
	confidence := clamp(n.Stability/60, 0.5, 1.15) / (1 + 0.8*n.Inflation) * cycle * cycle
	privateInvestment := monthlyGDP * 0.095 * confidence

	foreignArms := 0.0
	if c.hasActiveCondition(CondArmsPurchase) {
		foreignArms = 0.3 // part of the military budget must be spent abroad
	}
	militarySpillover := rep.Lines.Military * 0.15 * (1 - foreignArms) * (1 + mods.Industry)

	n.Capital += privateInvestment + rep.Lines.Industry*0.55*(1+mods.Industry) +
		rep.Lines.Infrastructure*0.5 + militarySpillover - n.Capital*depreciation/12

	infraShare := rep.Lines.Infrastructure * 12 / math.Max(n.GDP, 1) // a fully occupied country has none
	// Each step costs more than the last: railways first reach the towns, then the villages.
	n.Infrastructure += (2.0*infraShare*(1+mods.Infrastructure)/n.Infrastructure - 0.01) / 12
	n.Infrastructure = math.Max(n.Infrastructure, 0.5)

	eduShare := rep.Lines.Education * 12 / math.Max(n.GDP, 1)
	n.HumanCapital += (0.8*eduShare*(1+mods.Education)/n.HumanCapital - 0.004) / 12
	n.HumanCapital = math.Max(n.HumanCapital, 0.5)

	n.Integration = math.Min(1, n.Integration+0.004*(s.Administration/0.3)*(1+mods.Integration))
	n.Utilization += (1 - n.Utilization) * 0.03 / (1 + n.Inflation)
	if c.Date.Before(1950, 1) {
		n.TFP *= 1 + c.pack().Drift/12
	}
	n.PopGrowth = popGrowthFor(c.Date, n.PopGrowth)
	n.Population *= 1 + n.PopGrowth/12

	// --- Military ---------------------------------------------------------
	c.militaryTick(rep.Lines.Military, foreignArms)
	n.MilitaryStock = c.militaryPower()
	c.Military.Power = n.MilitaryStock

	// --- Research points --------------------------------------------------
	c.Tech.LastPoints = rep.Lines.Science * researchPerZloty * n.HumanCapital * (1 + mods.Research)

	// --- Stability --------------------------------------------------------
	// Year-over-year growth; in the first year, annualised growth since the start.
	growth := 0.0
	if k := len(c.History); k >= 12 {
		growth = n.GDP/c.History[k-12].GDP - 1
	} else if k > 0 {
		growth = math.Pow(n.GDP/c.History[0].GDP, 12/float64(k)) - 1
	}
	n.GDPGrowth = growth
	stTarget := 55 -
		math.Min(25, 10*n.Inflation) -
		80*math.Max(0, n.Unemployment-0.05) -
		100*math.Max(0, b.TaxRate-0.12) +
		40*(s.Administration-0.25) +
		150*clamp(growth, -0.1, 0.1) +
		mods.Stability +
		c.politicsStability()
	n.Stability = clamp(n.Stability+0.1*(stTarget-n.Stability), 0, 100)

	c.advanceProjects()
	c.updateRating(n)
}

// ForeignDebt is the outstanding principal of all active loans.
func (c *Campaign) ForeignDebt() float64 {
	total := 0.0
	for _, a := range c.Agreements {
		if (a.Type == AgreementLoan || a.Type == AgreementArms) && (a.Status == StatusActive || a.Status == StatusDefaulted) {
			total += a.Outstanding
		}
	}
	return total
}

// updateRating recomputes the player's credit rating.
func (c *Campaign) updateRating(n *Nation) {
	debtRatio := c.ForeignDebt() / math.Max(n.GDP, 1)
	s := 75 - 50*debtRatio - 12*math.Min(n.Inflation, 2) + 0.3*(n.Stability-50)
	if n.CurrencyReformed {
		s += 8
	}
	if c.hasActiveCondition(CondAdviser) {
		s += 8
	}
	s -= 15 * math.Min(float64(n.MissedPayments), 2)
	// Lenders watch the central bank: printing money to pay the bills, or
	// creditors collecting from pledged revenue, cost the rating at once.
	// (Before a currency reform the inflation term already says it all.)
	if n.CurrencyReformed {
		printed := n.PrintingAvg * 12 / math.Max(n.GDP, 1)
		s -= math.Min(20, 800*printed)
	}
	for _, a := range c.Agreements {
		if a.Seizing {
			s -= 10
			break
		}
	}
	if n.DefaultMonths > 0 {
		s -= 45
	}
	n.RatingScore = clamp(s, 0, 100)
	switch {
	case n.DefaultMonths > 0:
		n.Rating = "D"
	case s >= 85:
		n.Rating = "AAA"
	case s >= 75:
		n.Rating = "AA"
	case s >= 65:
		n.Rating = "A"
	case s >= 55:
		n.Rating = "BBB"
	case s >= 45:
		n.Rating = "BB"
	case s >= 35:
		n.Rating = "B"
	case s >= 25:
		n.Rating = "CCC"
	default:
		n.Rating = "CC"
	}
}

// CanReformCurrency reports whether a currency reform is possible now.
func (c *Campaign) CanReformCurrency() (bool, string) {
	n := c.Player()
	switch {
	case n.CurrencyReformed:
		return false, "The currency is already stable."
	case n.Treasury < 300:
		return false, "A reserve of at least 300 mln zł is needed to back a new currency (a foreign loan can provide it)."
	case n.Inflation > 0.6:
		return false, "Inflation must first be brought below 60% by cutting the deficit."
	case c.LastBudget.Printed > 0:
		return false, "The budget must not be financed by printing money."
	}
	return true, ""
}

// ReformCurrency introduces a new, gold-backed currency (the złoty).
func (c *Campaign) ReformCurrency() error {
	if ok, why := c.CanReformCurrency(); !ok {
		return &ActionError{why}
	}
	n := c.Player()
	n.CurrencyReformed = true
	n.Inflation = math.Min(n.Inflation, 0.05)
	n.Treasury -= 200 // reserves moved to the new central bank
	n.Stability += 5
	c.Flags[FlagCurrencyReform] = true
	if c.polish() {
		c.logf("economy", "Currency reform: the złoty replaces the Polish mark. Inflation is broken.")
	} else {
		c.logf("economy", "Currency reform: the %s replaces the old money. Inflation is broken.", currencyOf[c.me()])
	}
	c.updateRating(n)
	return nil
}

// ActionError is a user-facing rejection of an action.
type ActionError struct{ Msg string }

func (e *ActionError) Error() string { return e.Msg }

// SetBudget updates fiscal policy.
func (c *Campaign) SetBudget(b Budget) error {
	if b.TaxRate < 0.05 || b.TaxRate > 0.25 {
		return &ActionError{"Tax rate must be between 5% and 25% of GDP."}
	}
	if b.SpendingRatio < 0.5 || b.SpendingRatio > 2.0 {
		return &ActionError{"Spending must be between 50% and 200% of revenue."}
	}
	if c.hasActiveCondition(CondAdviser) && b.SpendingRatio > 1.0 {
		return &ActionError{"The foreign financial adviser does not allow a deficit budget."}
	}
	if b.Shares.total() <= 0 {
		return &ActionError{"Budget shares must not all be zero."}
	}
	b.Shares = b.Shares.normalised()
	c.Player().Budget = b
	return nil
}

// aiNationsTick advances the simplified AI economies and relations.
func (c *Campaign) aiNationsTick() {
	cycle := worldCycle(c.Date)
	for _, id := range c.NationOrder {
		n := c.Nations[id]
		if n.IsPlayer {
			continue
		}
		prev := n.GDP
		n.BaseGDP *= 1 + (n.BaseGrowth+c.aiGrowth(id))/12
		n.GDP = n.BaseGDP * (1 + (cycle-1)*n.CycleSens)
		n.GDPGrowth = (n.GDP/prev - 1) * 12
		n.Population *= 1 + n.PopGrowth/12
		n.MilitaryStock += n.GDP/12*c.aiMilitaryShareNow(id)*c.warEconomyLeft(id) - n.MilitaryStock*milDepreciation
		n.Relations += (n.RelationsBase - n.Relations) * 0.02
		n.Relations = clamp(n.Relations, -100, 100)
	}
	c.generateAIOffers()
}

// changeRelations shifts both current relations and (partly) the baseline.
func (c *Campaign) changeRelations(id string, delta float64, permanent float64) {
	n := c.Nations[id]
	if n == nil || id == c.me() {
		return
	}
	n.Relations = clamp(n.Relations+delta, -100, 100)
	n.RelationsBase = clamp(n.RelationsBase+permanent, -100, 100)
}

// popGrowthFor follows the demographic transition after 1945.
func popGrowthFor(d Date, current float64) float64 {
	switch {
	case d.Year < 1946:
		return current
	case d.Year < 1960:
		return 0.012
	case d.Year < 1980:
		return 0.009
	case d.Year < 2000:
		return 0.003
	default:
		return -0.001
	}
}
