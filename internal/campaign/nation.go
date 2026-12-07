package campaign

// BudgetShares splits state spending between budget lines. Shares sum to 1.
type BudgetShares struct {
	Military       float64 `json:"military"`
	Industry       float64 `json:"industry"`
	Infrastructure float64 `json:"infrastructure"`
	Education      float64 `json:"education"`
	Science        float64 `json:"science"`
	Administration float64 `json:"administration"`
}

func (b BudgetShares) total() float64 {
	return b.Military + b.Industry + b.Infrastructure + b.Education + b.Science + b.Administration
}

// normalised returns shares scaled to sum to 1 (negative values become 0).
func (b BudgetShares) normalised() BudgetShares {
	clamp := func(v float64) float64 {
		if v < 0 {
			return 0
		}
		return v
	}
	b = BudgetShares{clamp(b.Military), clamp(b.Industry), clamp(b.Infrastructure),
		clamp(b.Education), clamp(b.Science), clamp(b.Administration)}
	t := b.total()
	if t <= 0 {
		return BudgetShares{Administration: 1}
	}
	return BudgetShares{b.Military / t, b.Industry / t, b.Infrastructure / t,
		b.Education / t, b.Science / t, b.Administration / t}
}

// Budget holds the player's fiscal policy.
type Budget struct {
	TaxRate float64 `json:"tax_rate"` // share of GDP levied, 0.05..0.25
	// SpendingRatio is total spending relative to revenue (1.0 = balanced,
	// above 1.0 the deficit is covered from the treasury, then by printing money).
	SpendingRatio float64      `json:"spending_ratio"`
	Shares        BudgetShares `json:"shares"`
}

// BudgetReport is last month's realised budget (all in mln zł per month).
type BudgetReport struct {
	TaxRevenue     float64      `json:"tax_revenue"`
	CustomsLoss    float64      `json:"customs_loss"`
	ConcessionCost float64      `json:"concession_cost"`
	Revenue        float64      `json:"revenue"`
	DebtService    float64      `json:"debt_service"`
	Spending       float64      `json:"spending"`
	Projects       float64      `json:"projects"`  // province investments
	RawTrade       float64      `json:"raw_trade"` // raw-material trade compared with 1921
	Lines          BudgetShares `json:"lines"`     // spending per line, mln zł
	Printed        float64      `json:"printed"`
	Balance        float64      `json:"balance"`
}

// Nation is a country in the simulation. The player's nation uses the full
// economic model; AI nations use a simplified growth path.
type Nation struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	OnMap    bool   `json:"on_map"`
	IsPlayer bool   `json:"is_player"`

	// Economy
	Population       float64 `json:"population"` // millions
	PopGrowth        float64 `json:"pop_growth"` // annual
	GDP              float64 `json:"gdp"`        // annual, mln zł (1927 prices)
	GDPGrowth        float64 `json:"gdp_growth"` // year over year
	Capital          float64 `json:"capital"`    // capital stock K
	HumanCapital     float64 `json:"human_capital"`
	Infrastructure   float64 `json:"infrastructure"`
	Integration      float64 `json:"integration"` // administrative integration of the partitions, 0..1
	Utilization      float64 `json:"utilization"` // post-war capacity utilisation, 0..1
	TFP              float64 `json:"tfp"`         // calibrated productivity constant
	Inflation        float64 `json:"inflation"`   // annual rate, 0.05 = 5%
	Unemployment     float64 `json:"unemployment"`
	Treasury         float64 `json:"treasury"`
	PrintingAvg      float64 `json:"printing_avg"` // smoothed monthly money printing
	Stability        float64 `json:"stability"`    // 0..100
	CurrencyReformed bool    `json:"currency_reformed"`
	Budget           Budget  `json:"budget"`
	MilitaryStock    float64 `json:"military_stock"` // value of equipment & trained reserves
	RatingScore      float64 `json:"rating_score"`
	Rating           string  `json:"rating"`
	MissedPayments   int     `json:"missed_payments"` // in the last 24 months
	DefaultMonths    int     `json:"default_months"`  // months left of "recent default" stigma

	// AI-nation parameters
	BaseGDP        float64 `json:"base_gdp"`
	BaseGrowth     float64 `json:"base_growth"`
	CycleSens      float64 `json:"cycle_sensitivity"`
	Relations      float64 `json:"relations"` // towards Poland, -100..100
	RelationsBase  float64 `json:"relations_baseline"`
	CanLend        bool    `json:"can_lend"`
	LendShare      float64 `json:"lend_share"`         // share of GDP available for foreign lending per year
	BaseRate       float64 `json:"base_rate"`          // lender's base interest rate
	Interest       float64 `json:"strategic_interest"` // -1..1, how much it wants a strong Poland
	LoanCondition  string  `json:"loan_condition"`     // condition it attaches to large loans
	ConditionAbove float64 `json:"condition_above"`    // loan size above which it attaches it
	TradeWeight    float64 `json:"trade_weight"`       // importance as Poland's trade partner
	Agenda         string  `json:"agenda"`
}
