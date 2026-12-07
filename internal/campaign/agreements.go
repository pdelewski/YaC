package campaign

import (
	"fmt"
	"math"
)

// AgreementType is the kind of economic agreement.
type AgreementType string

const (
	AgreementLoan       AgreementType = "loan"
	AgreementTrade      AgreementType = "trade"
	AgreementConcession AgreementType = "concession"
	AgreementArms       AgreementType = "arms"    // weapons bought abroad, cash or on credit
	AgreementLicence    AgreementType = "licence" // production licence (technology)
)

// Agreement statuses.
const (
	StatusActive    = "active"
	StatusCompleted = "completed"
	StatusDefaulted = "defaulted"
	StatusCancelled = "cancelled"
)

// Conditions a partner can attach to an agreement.
const (
	CondArmsPurchase     = "arms_purchase"
	CondAdviser          = "financial_adviser"
	CondCollateral       = "collateral_monopoly"
	CondPoliticalDanzig  = "political_danzig"
	CondPoliticalEastern = "political_eastern"
)

// ConditionInfo describes a condition for the UI.
type ConditionInfo struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Description  string  `json:"description"`
	RateDiscount float64 `json:"rate_discount"` // how much it lowers the rate a lender asks
}

// Conditions lists every agreement condition.
var Conditions = map[string]ConditionInfo{
	CondArmsPurchase: {CondArmsPurchase, "Arms purchases from lender",
		"30% of the military budget must be spent in the lender's arms industry: less benefit for Polish industry, slightly better equipment.", 0.010},
	CondAdviser: {CondAdviser, "Foreign financial adviser",
		"A foreign adviser sits on the central bank board and vetoes deficit budgets. Better credit rating, stability −3.", 0.015},
	CondCollateral: {CondCollateral, "State monopoly revenue as collateral",
		"Tobacco and alcohol monopoly revenue is pledged: missed payments are seized automatically instead of causing a default.", 0.010},
	CondPoliticalDanzig: {CondPoliticalDanzig, "Concessions on Danzig and the corridor",
		"Germany gains influence over Danzig and transit through Pomerania. Germany +20, France −15, UK −5, stability −8.", 0.020},
	CondPoliticalEastern: {CondPoliticalEastern, "Recognition of Soviet interests in the east",
		"Soviet influence over Belarusian and Ukrainian minorities, no alliance with Romania against the USSR. USSR +20, France −10, Romania −15, stability −10.", 0.020},
}

// ConcessionSectors lists sectors that can be granted as concessions.
var ConcessionSectors = map[string]string{
	"matches":     "Match monopoly",
	"electricity": "Electrification of a region",
	"mining":      "Coal & zinc mines in Upper Silesia",
	"oil":         "Oil fields near Borysław",
	"tobacco":     "Tobacco monopoly",
}

// Terms of an agreement or proposal.
type Terms struct {
	Amount         float64  `json:"amount"`        // loan principal / concession capital, mln zł
	InterestRate   float64  `json:"interest_rate"` // annual; for concessions the annual revenue share (of Amount)
	DurationMonths int      `json:"duration_months"`
	GraceMonths    int      `json:"grace_months"`       // loans: interest-only months
	TariffCut      float64  `json:"tariff_cut"`         // trade: 0.1..0.5
	Sector         string   `json:"sector,omitempty"`   // concession sector; arms: unit type; licence: technology
	Quantity       int      `json:"quantity,omitempty"` // arms: number of formations
	Conditions     []string `json:"conditions"`
}

func (t Terms) has(cond string) bool {
	for _, c := range t.Conditions {
		if c == cond {
			return true
		}
	}
	return false
}

// Agreement is a signed agreement between Poland and a partner.
type Agreement struct {
	ID            string        `json:"id"`
	Name          string        `json:"name"`
	Type          AgreementType `json:"type"`
	Partner       string        `json:"partner"`
	Status        string        `json:"status"`
	SignedDate    string        `json:"signed_date"`
	Terms         Terms         `json:"terms"`
	MonthsElapsed int           `json:"months_elapsed"`
	Outstanding   float64       `json:"outstanding"` // loans: remaining principal
	LastPayment   float64       `json:"last_payment"`
	Seizing       bool          `json:"seizing,omitempty"` // payments currently seized from collateral
	MissedInARow  int           `json:"missed_in_a_row"`
}

func (c *Campaign) activeAgreements(t AgreementType) []*Agreement {
	var out []*Agreement
	for _, a := range c.Agreements {
		if a.Type == t && a.Status == StatusActive {
			out = append(out, a)
		}
	}
	return out
}

func (c *Campaign) hasActiveCondition(cond string) bool {
	for _, a := range c.Agreements {
		if a.Status == StatusActive && a.Terms.has(cond) {
			return true
		}
	}
	return false
}

func (c *Campaign) hasActiveTrade(partner string) bool {
	for _, a := range c.activeAgreements(AgreementTrade) {
		if a.Partner == partner {
			return true
		}
	}
	return false
}

func (c *Campaign) addInitialLoan(partner, name string, amount, rate float64, months, grace int, conds []string) {
	c.Agreements = append(c.Agreements, &Agreement{
		ID: c.newID("A"), Name: name, Type: AgreementLoan, Partner: partner,
		Status: StatusActive, SignedDate: "before 1921",
		Terms:       Terms{Amount: amount, InterestRate: rate, DurationMonths: months, GraceMonths: grace, Conditions: conds},
		Outstanding: amount,
	})
}

// sign turns accepted terms into an active agreement and applies its
// immediate effects.
func (c *Campaign) sign(partner string, t AgreementType, terms Terms) *Agreement {
	p := c.Nations[partner]
	n := c.Player()
	a := &Agreement{
		ID: c.newID("A"), Type: t, Partner: partner, Status: StatusActive,
		SignedDate: c.Date.String(), Terms: terms,
	}
	switch t {
	case AgreementLoan:
		a.Name = p.Name + " loan"
		a.Outstanding = terms.Amount
		n.Treasury += terms.Amount
		c.logf("diplomacy", "Loan from %s signed: %.0f mln zł at %.2f%% for %d years.",
			p.Name, terms.Amount, terms.InterestRate*100, terms.DurationMonths/12)
	case AgreementTrade:
		a.Name = "Trade treaty with " + p.Name
		c.logf("diplomacy", "Trade treaty with %s signed: tariffs cut by %.0f%% for %d years.",
			p.Name, terms.TariffCut*100, terms.DurationMonths/12)
		if partner == "GER" && c.Flags[FlagCustomsWar] {
			c.Flags[FlagCustomsWar] = false
			c.logf("economy", "The customs war with Germany is over.")
		}
		c.changeRelations(partner, 5, 3)
	case AgreementArms:
		a.Name = fmt.Sprintf("%d × %s from %s", terms.Quantity, unitTypeByID[terms.Sector].Name, p.Name)
		if terms.DurationMonths == 0 {
			n.Treasury -= terms.Amount
			a.Status = StatusCompleted
		} else {
			a.Outstanding = terms.Amount
		}
		c.deliverArms(a)
		c.changeRelations(partner, 3, 1)
	case AgreementLicence:
		a.Name = fmt.Sprintf("Licence: %s (%s)", techByID[terms.Sector].Name, p.Name)
		n.Treasury -= terms.Amount
		a.Status = StatusCompleted
		c.deliverArms(a)
		c.changeRelations(partner, 2, 1)
	case AgreementConcession:
		a.Name = ConcessionSectors[terms.Sector] + " (" + p.Name + ")"
		n.Treasury += terms.Amount
		n.Capital += terms.Amount * 0.3 // the foreign firm modernises the sector
		n.Stability -= 2
		c.logf("diplomacy", "%s granted to %s for %d years: %.0f mln zł paid to the treasury, %.1f%% a year of it goes abroad.",
			ConcessionSectors[terms.Sector], p.Name, terms.DurationMonths/12, terms.Amount, terms.InterestRate*100)
	}
	for _, cond := range terms.Conditions {
		c.applyConditionOnSigning(cond)
	}
	c.Agreements = append(c.Agreements, a)
	c.updateRating(n)
	return a
}

func (c *Campaign) applyConditionOnSigning(cond string) {
	n := c.Player()
	switch cond {
	case CondAdviser:
		n.Stability -= 3
		if n.Budget.SpendingRatio > 1 {
			n.Budget.SpendingRatio = 1
		}
	case CondPoliticalDanzig:
		n.Stability -= 8
		c.changeRelations("GER", 20, 15)
		c.changeRelations("FRA", -15, -10)
		c.changeRelations("GBR", -5, -3)
		c.Flags[FlagDanzigConcession] = true
	case CondPoliticalEastern:
		n.Stability -= 10
		c.changeRelations("SOV", 20, 15)
		c.changeRelations("FRA", -10, -6)
		c.changeRelations("ROU", -15, -10)
		c.Flags[FlagSovietInfluence] = true
	}
	n.Stability = clamp(n.Stability, 0, 100)
}

// annuity is the fixed monthly payment that repays principal p at monthly
// rate r over n months.
func annuity(p, r float64, n int) float64 {
	if n <= 0 {
		return p
	}
	if r == 0 {
		return p / float64(n)
	}
	return p * r / (1 - math.Pow(1+r, -float64(n)))
}

// processAgreements runs monthly payments, maturities and defaults.
func (c *Campaign) processAgreements() {
	n := c.Player()
	paid := 0.0
	if c.Turn%12 == 11 && n.MissedPayments > 0 {
		n.MissedPayments-- // missed payments are slowly forgotten
	}
	if n.DefaultMonths > 0 {
		n.DefaultMonths--
	}

	for _, a := range c.Agreements {
		if a.Status != StatusActive {
			continue
		}
		a.MonthsElapsed++
		switch a.Type {
		case AgreementLoan, AgreementArms:
			paid += c.payLoan(a)
		case AgreementTrade, AgreementConcession:
			if a.MonthsElapsed >= a.Terms.DurationMonths {
				a.Status = StatusCompleted
				c.logf("diplomacy", "%s has expired.", a.Name)
				if a.Type == AgreementTrade && a.Partner == "GER" && !c.Date.Before(1925, 6) && !c.hasActiveTrade("GER") {
					c.Flags[FlagCustomsWar] = true
					c.logf("warning", "Without a trade treaty Germany reimposes punitive tariffs: customs war.")
				}
			}
		}
	}
	c.DebtServiceLast = paid
}

func (c *Campaign) payLoan(a *Agreement) float64 {
	n := c.Player()
	r := a.Terms.InterestRate / 12
	interest := a.Outstanding * r
	var payment float64
	if a.MonthsElapsed <= a.Terms.GraceMonths {
		payment = interest
	} else {
		remaining := a.Terms.DurationMonths - a.MonthsElapsed + 1
		payment = annuity(a.Outstanding, r, remaining)
	}
	a.LastPayment = payment

	seizing := a.Seizing
	a.Seizing = false
	switch {
	case n.Treasury >= payment:
		n.Treasury -= payment
	case a.Terms.has(CondCollateral):
		n.Treasury -= payment // seized from pledged monopoly revenue
		n.Stability = clamp(n.Stability-1, 0, 100)
		a.Seizing = true
		if !seizing {
			c.logf("warning", "%s: the treasury cannot pay %.1f mln zł; payments are seized from pledged monopoly revenue until it can (stability −1 a month).", a.Name, payment)
		}
	case n.Inflation < 5:
		// The central bank buys foreign exchange with printed money; a weak
		// currency makes the hard-currency payment dearer.
		n.Treasury -= payment * (1 + 0.3*math.Min(n.Inflation, 3))
	default:
		a.MissedInARow++
		n.MissedPayments++
		a.Outstanding += interest // unpaid interest is capitalised
		c.changeRelations(a.Partner, -5, -1)
		c.logf("warning", "%s: payment of %.1f mln zł missed (%d in a row). Three in a row means default.",
			a.Name, payment, a.MissedInARow)
		if a.MissedInARow >= 3 {
			c.defaultOn(a)
		}
		return 0
	}

	a.MissedInARow = 0
	a.Outstanding -= payment - interest
	if a.Outstanding <= 0.01 {
		a.Outstanding = 0
		a.Status = StatusCompleted
		c.changeRelations(a.Partner, 3, 2)
		c.logf("diplomacy", "%s fully repaid.", a.Name)
	}
	return payment
}

func (c *Campaign) defaultOn(a *Agreement) {
	n := c.Player()
	a.Status = StatusDefaulted
	n.DefaultMonths = 60
	c.changeRelations(a.Partner, -40, -20)
	for _, id := range c.NationOrder {
		if p := c.Nations[id]; p.CanLend && id != a.Partner {
			c.changeRelations(id, -10, -3)
		}
	}
	c.logf("warning", "Poland has defaulted on the %s. Foreign credit is closed for years.", a.Name)
	c.updateRating(n)
}

func (c *Campaign) findAgreement(id string) *Agreement {
	for _, a := range c.Agreements {
		if a.ID == id {
			return a
		}
	}
	return nil
}

// CancelAgreement terminates a trade treaty or concession early, or
// unilaterally suspends payments on a loan (a deliberate default).
func (c *Campaign) CancelAgreement(id string) error {
	a := c.findAgreement(id)
	if a == nil || a.Status != StatusActive {
		return ErrUnknownAgreement
	}
	switch a.Type {
	case AgreementLoan, AgreementArms:
		c.logf("diplomacy", "The government suspends payments on the %s.", a.Name)
		c.defaultOn(a)
	case AgreementTrade:
		a.Status = StatusCancelled
		c.changeRelations(a.Partner, -15, -5)
		c.logf("diplomacy", "%s denounced.", a.Name)
		if a.Partner == "GER" && !c.Date.Before(1925, 6) && !c.hasActiveTrade("GER") {
			c.Flags[FlagCustomsWar] = true
		}
	case AgreementConcession:
		a.Status = StatusCancelled
		c.changeRelations(a.Partner, -30, -10)
		c.Player().Stability += 3
		c.logf("diplomacy", "%s nationalised. Foreign investors are alarmed.", a.Name)
		for _, nid := range c.NationOrder {
			if p := c.Nations[nid]; p.CanLend && nid != a.Partner {
				c.changeRelations(nid, -5, -2)
			}
		}
	}
	return nil
}

// RepayLoan pays off a loan early from the treasury.
func (c *Campaign) RepayLoan(id string) error {
	a := c.findAgreement(id)
	if a == nil || a.Status != StatusActive || (a.Type != AgreementLoan && a.Type != AgreementArms) {
		return ErrUnknownAgreement
	}
	n := c.Player()
	if n.Treasury < a.Outstanding {
		return &ActionError{"Not enough money in the treasury to repay this loan."}
	}
	n.Treasury -= a.Outstanding
	a.Outstanding = 0
	a.Status = StatusCompleted
	c.changeRelations(a.Partner, 5, 2)
	c.logf("diplomacy", "%s repaid early.", a.Name)
	c.updateRating(n)
	return nil
}
