package campaign

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
)

// Proposal is an offer waiting for the player's answer: either a partner's
// counter-offer to a player proposal or an offer the partner made itself.
type Proposal struct {
	ID          string        `json:"id"`
	Partner     string        `json:"partner"`
	Type        AgreementType `json:"type"`
	Terms       Terms         `json:"terms"`
	Kind        string        `json:"kind"` // "counter" or "offer"
	Message     string        `json:"message"`
	ExpiresTurn int           `json:"expires_turn"`
}

// NegotiationResult is a partner's answer to a player proposal.
type NegotiationResult struct {
	Outcome   string     `json:"outcome"` // accepted, rejected, countered
	Message   string     `json:"message"`
	Agreement *Agreement `json:"agreement,omitempty"`
	Proposal  *Proposal  `json:"proposal,omitempty"`
}

// ProposalRequest is what the player sends to propose an agreement.
type ProposalRequest struct {
	Partner string        `json:"partner"`
	Type    AgreementType `json:"type"`
	Terms   Terms         `json:"terms"`
}

// maxNegotiationsPerTurn limits how often one partner can be asked per month,
// so terms cannot be brute-forced.
const maxNegotiationsPerTurn = 3

// concessionInterest lists which sectors each investor wants.
var concessionInterest = map[string][]string{
	"SWE": {"matches"},
	"USA": {"electricity", "mining", "oil"},
	"FRA": {"oil", "mining"},
	"GBR": {"oil", "mining"},
	"ITA": {"tobacco"},
	"GER": {"mining", "electricity"},
}

// LendingLimit is the total exposure a lender will accept towards Poland.
func (c *Campaign) LendingLimit(lender *Nation) float64 {
	if !lender.CanLend {
		return 0
	}
	if lender.ID == "GER" && c.Date.Before(1926, 1) {
		return 0 // Germany is fighting its own hyperinflation
	}
	cyc := worldCycle(c.Date)
	return lender.GDP * lender.LendShare * 3 * math.Pow(cyc, 4)
}

// Exposure is the money a lender currently has in Poland.
func (c *Campaign) Exposure(lender string) float64 {
	total := 0.0
	for _, a := range c.Agreements {
		if a.Partner != lender || (a.Status != StatusActive && a.Status != StatusDefaulted) {
			continue
		}
		switch a.Type {
		case AgreementLoan, AgreementArms:
			total += a.Outstanding
		case AgreementConcession:
			total += a.Terms.Amount
		}
	}
	return total
}

// RequiredRate is the annual rate (or yield, for concessions) a lender asks
// for the given terms.
func (c *Campaign) RequiredRate(lender *Nation, t AgreementType, terms Terms) float64 {
	p := c.Player()
	rate := lender.BaseRate
	rate += math.Max(0, 80-p.RatingScore) / 100 * 0.12
	rate += float64(terms.DurationMonths) * 0.00005
	rate -= lender.Interest * 0.015
	if lender.Relations >= 0 {
		rate -= lender.Relations / 100 * 0.01
	} else {
		rate += -lender.Relations / 100 * 0.03
	}
	for _, cond := range terms.Conditions {
		rate -= Conditions[cond].RateDiscount
	}
	if c.Exposure(lender.ID)+terms.Amount > 0.7*c.LendingLimit(lender) {
		rate += 0.01
	}
	if t == AgreementConcession {
		rate += 0.03 // equity risk
	}
	return math.Max(rate, 0.02)
}

func roundUpQuarter(r float64) float64 { return math.Ceil(r*400-1e-9) / 400 }

func validateTerms(t AgreementType, terms Terms) error {
	switch t {
	case AgreementLoan:
		if terms.Amount < 10 || terms.Amount > 5000 || terms.InterestRate < 0 || terms.InterestRate > 0.3 ||
			terms.DurationMonths < 12 || terms.DurationMonths > 480 ||
			terms.GraceMonths < 0 || terms.GraceMonths > 60 || terms.GraceMonths >= terms.DurationMonths {
			return &ActionError{"Loan terms: 10–5000 mln zł, 0–30% interest, 1–40 years, up to 5 years of grace."}
		}
	case AgreementTrade:
		if terms.TariffCut < 0.05 || terms.TariffCut > 0.5 || terms.DurationMonths < 12 || terms.DurationMonths > 240 {
			return &ActionError{"Trade terms: tariff cut 5–50%, 1–20 years."}
		}
	case AgreementArms:
		if terms.Quantity < 1 || terms.Quantity > 20 || (terms.DurationMonths != 0 && (terms.DurationMonths < 12 || terms.DurationMonths > 240)) ||
			terms.InterestRate < 0 || terms.InterestRate > 0.3 {
			return &ActionError{"Arms terms: 1–20 formations, cash or credit for 1–20 years."}
		}
	case AgreementLicence:
	case AgreementConcession:
		if _, ok := ConcessionSectors[terms.Sector]; !ok {
			return &ActionError{"Unknown concession sector."}
		}
		if terms.Amount < 10 || terms.Amount > 3000 || terms.InterestRate < 0 || terms.InterestRate > 0.3 ||
			terms.DurationMonths < 60 || terms.DurationMonths > 480 {
			return &ActionError{"Concession terms: 10–3000 mln zł, 0–30% revenue share, 5–40 years."}
		}
	default:
		return ErrInvalidTerms
	}
	for _, cond := range terms.Conditions {
		if _, ok := Conditions[cond]; !ok {
			return &ActionError{"Unknown condition: " + cond}
		}
	}
	return nil
}

// Propose sends a player proposal to a partner, who answers immediately.
func (c *Campaign) Propose(req ProposalRequest) (*NegotiationResult, error) {
	partner := c.Nations[req.Partner]
	if partner == nil || partner.IsPlayer {
		return nil, ErrUnknownNation
	}
	switch req.Type {
	case AgreementArms, AgreementLicence:
		offer := c.armsOffer(req.Partner, req.Terms.Sector, req.Type == AgreementLicence)
		if offer == nil {
			return nil, &ActionError{fmt.Sprintf("%s does not sell that.", partner.Name)}
		}
		if req.Type == AgreementLicence {
			req.Terms = Terms{Sector: req.Terms.Sector, Amount: offer.Price}
		} else {
			req.Terms.Amount = offer.Price * float64(req.Terms.Quantity)
			req.Terms.GraceMonths = 0
			req.Terms.Conditions = nil
		}
	}
	if err := validateTerms(req.Type, req.Terms); err != nil {
		return nil, err
	}
	if c.Negotiations[req.Partner] >= maxNegotiationsPerTurn {
		return &NegotiationResult{Outcome: "rejected",
			Message: fmt.Sprintf("The %s delegation needs time to consult its government. Try again next month.", partner.Name)}, nil
	}
	c.Negotiations[req.Partner]++

	res := c.evaluate(partner, req.Type, req.Terms)
	switch res.Outcome {
	case "accepted":
		res.Agreement = c.sign(partner.ID, req.Type, req.Terms)
	case "countered":
		res.Proposal.ID = c.newID("P")
		res.Proposal.ExpiresTurn = c.Turn + 1
		c.Proposals = append(c.Proposals, res.Proposal)
		c.logf("diplomacy", "%s counter-offers: %s", partner.Name, res.Message)
	case "rejected":
		c.logf("diplomacy", "%s rejects the proposal: %s", partner.Name, res.Message)
	}
	return res, nil
}

// evaluate decides how a partner answers the given terms. It never mutates
// the campaign.
func (c *Campaign) evaluate(partner *Nation, t AgreementType, terms Terms) *NegotiationResult {
	reject := func(msg string) *NegotiationResult { return &NegotiationResult{Outcome: "rejected", Message: msg} }
	counter := func(nt Terms, msg string) *NegotiationResult {
		nt.Conditions = append([]string(nil), nt.Conditions...)
		sort.Strings(nt.Conditions)
		return &NegotiationResult{Outcome: "countered", Message: msg,
			Proposal: &Proposal{Partner: partner.ID, Type: t, Terms: nt, Kind: "counter", Message: msg}}
	}
	p := c.Player()

	if partner.Relations < -50 {
		return reject(fmt.Sprintf("%s refuses to negotiate with Poland (relations %.0f).", partner.Name, partner.Relations))
	}

	if t == AgreementTrade {
		return c.evaluateTrade(partner, terms, reject, counter)
	}
	if t == AgreementArms || t == AgreementLicence {
		minRel := -10.0
		if partner.ID == "GER" || partner.ID == "SOV" {
			minRel = 20
		}
		if partner.Relations < minRel {
			return reject(fmt.Sprintf("%s will not sell weapons or licences to Poland (relations %.0f).", partner.Name, partner.Relations))
		}
		if t == AgreementLicence && c.Tech.Researched[terms.Sector] {
			return reject("Poland already masters this technology.")
		}
		if t == AgreementLicence || terms.DurationMonths == 0 {
			if p.Treasury < terms.Amount {
				return reject(fmt.Sprintf("The treasury holds %.0f mln zł; %.0f is needed. Ask for credit instead.", p.Treasury, terms.Amount))
			}
			return &NegotiationResult{Outcome: "accepted", Message: fmt.Sprintf("%s agrees to the sale.", partner.Name)}
		}
		if !partner.CanLend {
			return reject(fmt.Sprintf("%s sells only for cash.", partner.Name))
		}
	}

	// Loans and concessions.
	if !partner.CanLend {
		return reject(fmt.Sprintf("%s has no capital to export.", partner.Name))
	}
	if t == AgreementConcession && !contains(concessionInterest[partner.ID], terms.Sector) {
		return reject(fmt.Sprintf("%s investors are not interested in this sector.", partner.Name))
	}
	if p.DefaultMonths > 0 && !terms.has(CondCollateral) {
		return reject("Bankers will not lend to a country in default without collateral.")
	}
	limit := c.LendingLimit(partner)
	free := limit - c.Exposure(partner.ID)
	if free < 30 {
		if limit == 0 {
			return reject(fmt.Sprintf("%s's capital market is closed to foreign borrowers right now.", partner.Name))
		}
		return reject(fmt.Sprintf("%s's bankers already hold as much Polish risk as they want (%.0f mln zł).", partner.Name, c.Exposure(partner.ID)))
	}

	nt := terms
	nt.Conditions = append([]string(nil), terms.Conditions...)
	var notes []string
	if nt.Amount > free {
		if t == AgreementArms {
			price := nt.Amount / float64(nt.Quantity)
			nt.Quantity = int(free / price)
			if nt.Quantity < 1 {
				return reject(fmt.Sprintf("%s's bankers will not finance more arms for Poland now.", partner.Name))
			}
			nt.Amount = price * float64(nt.Quantity)
			notes = append(notes, fmt.Sprintf("credit only for %d formations", nt.Quantity))
		} else {
			nt.Amount = math.Floor(free/10) * 10
			notes = append(notes, fmt.Sprintf("at most %.0f mln zł is available", nt.Amount))
		}
	}
	if t == AgreementLoan && partner.LoanCondition != "" && nt.Amount > partner.ConditionAbove &&
		!nt.has(partner.LoanCondition) && !(isPolitical(partner.LoanCondition) && partner.Relations >= 40) {
		nt.Conditions = append(nt.Conditions, partner.LoanCondition)
		notes = append(notes, "condition: "+Conditions[partner.LoanCondition].Name)
	}
	required := c.RequiredRate(partner, t, nt)
	if terms.InterestRate < required/2 {
		return reject(fmt.Sprintf("The offered %s is far below what %s's market asks (about %.2f%%).",
			rateLabel(t), partner.Name, roundUpQuarter(required)*100))
	}
	if nt.InterestRate < required {
		nt.InterestRate = roundUpQuarter(required)
		notes = append(notes, fmt.Sprintf("%s %.2f%%", rateLabel(t), nt.InterestRate*100))
	}
	if len(notes) == 0 {
		return &NegotiationResult{Outcome: "accepted", Message: fmt.Sprintf("%s accepts the terms.", partner.Name)}
	}
	return counter(nt, fmt.Sprintf("%s would agree with changes: %s.", partner.Name, joinNotes(notes)))
}

func (c *Campaign) evaluateTrade(partner *Nation, terms Terms,
	reject func(string) *NegotiationResult, counter func(Terms, string) *NegotiationResult) *NegotiationResult {
	if partner.TradeWeight <= 0 {
		return reject(fmt.Sprintf("Trade with %s is negligible.", partner.Name))
	}
	if c.hasActiveTrade(partner.ID) {
		return reject(fmt.Sprintf("A trade treaty with %s is already in force.", partner.Name))
	}
	if partner.ID == "LTU" {
		return reject("Lithuania keeps the border closed while Vilnius is Polish.")
	}
	if partner.Relations < -20 {
		return reject(fmt.Sprintf("Relations with %s are too poor for a trade treaty.", partner.Name))
	}
	nt := terms
	nt.Conditions = append([]string(nil), terms.Conditions...)
	var notes []string
	if partner.ID == "GER" && partner.Relations < 10 && !nt.has(CondPoliticalDanzig) {
		nt.Conditions = append(nt.Conditions, CondPoliticalDanzig)
		notes = append(notes, "Germany links trade to "+Conditions[CondPoliticalDanzig].Name)
	}
	maxCut := 0.2 + math.Max(0, partner.Relations)/100*0.4
	if nt.TariffCut > maxCut {
		nt.TariffCut = math.Floor(maxCut*20) / 20
		notes = append(notes, fmt.Sprintf("tariff cut limited to %.0f%%", nt.TariffCut*100))
	}
	if len(notes) == 0 {
		return &NegotiationResult{Outcome: "accepted", Message: fmt.Sprintf("%s signs the trade treaty.", partner.Name)}
	}
	return counter(nt, fmt.Sprintf("%s would agree with changes: %s.", partner.Name, joinNotes(notes)))
}

// RespondToProposal accepts or declines an offer or counter-offer.
func (c *Campaign) RespondToProposal(id string, accept bool) (*Agreement, error) {
	for i, pr := range c.Proposals {
		if pr.ID != id {
			continue
		}
		c.Proposals = append(c.Proposals[:i], c.Proposals[i+1:]...)
		partner := c.Nations[pr.Partner]
		if !accept {
			c.logf("diplomacy", "Offer from %s declined.", partner.Name)
			return nil, nil
		}
		if pr.Type == AgreementArms && pr.Terms.DurationMonths == 0 && c.Player().Treasury < pr.Terms.Amount {
			return nil, &ActionError{"Not enough money in the treasury."}
		}
		if pr.Type != AgreementTrade && !(pr.Type == AgreementArms && pr.Terms.DurationMonths == 0) {
			if free := c.LendingLimit(partner) - c.Exposure(partner.ID); pr.Terms.Amount > free+1 {
				return nil, &ActionError{fmt.Sprintf("%s can no longer provide this amount.", partner.Name)}
			}
		} else if c.hasActiveTrade(partner.ID) {
			return nil, &ActionError{"A trade treaty is already in force."}
		}
		return c.sign(pr.Partner, pr.Type, pr.Terms), nil
	}
	return nil, ErrUnknownProposal
}

func (c *Campaign) expireProposals() {
	kept := c.Proposals[:0]
	for _, pr := range c.Proposals {
		if pr.ExpiresTurn > c.Turn {
			kept = append(kept, pr)
		} else {
			c.logf("diplomacy", "The offer from %s has lapsed.", c.Nations[pr.Partner].Name)
		}
	}
	c.Proposals = kept
}

// addOffer registers an offer made by a partner on its own initiative.
func (c *Campaign) addOffer(partner string, t AgreementType, terms Terms, msg string, months int) {
	c.Proposals = append(c.Proposals, &Proposal{
		ID: c.newID("P"), Partner: partner, Type: t, Terms: terms, Kind: "offer",
		Message: msg, ExpiresTurn: c.Turn + months,
	})
	c.logf("diplomacy", "New offer from %s: %s", c.Nations[partner].Name, msg)
}

// generateAIOffers lets lenders and trading partners approach Poland.
func (c *Campaign) generateAIOffers() {
	if len(c.Proposals) >= 3 {
		return
	}
	rng := c.rng()
	p := c.Player()
	for _, id := range c.NationOrder {
		n := c.Nations[id]
		if n.IsPlayer || len(c.Proposals) >= 3 || c.hasPendingFrom(id) {
			continue
		}
		political := id == "GER" || id == "SOV"
		// Loan offers.
		if n.CanLend && p.DefaultMonths == 0 && (n.Relations > 0 || (political && n.Relations > -30)) {
			free := c.LendingLimit(n) - c.Exposure(id)
			chance := 0.03
			if n.Relations > 30 {
				chance = 0.05
			}
			if free >= 80 && rng.Float64() < chance {
				amount := math.Round(math.Min(free*0.5, p.GDP*0.03)/10) * 10
				terms := Terms{Amount: amount, DurationMonths: pick(rng, 120, 180, 240), GraceMonths: 12}
				if n.LoanCondition != "" && amount > n.ConditionAbove {
					terms.Conditions = []string{n.LoanCondition}
				}
				terms.InterestRate = roundUpQuarter(c.RequiredRate(n, AgreementLoan, terms) + 0.005)
				c.addOffer(id, AgreementLoan, terms, fmt.Sprintf("a loan of %.0f mln zł at %.2f%% for %d years%s.",
					amount, terms.InterestRate*100, terms.DurationMonths/12, condSuffix(terms)), 3)
				continue
			}
		}
		// Trade treaty offers.
		if n.TradeWeight > 0 && id != "LTU" && n.Relations > 20 && !c.hasActiveTrade(id) && rng.Float64() < 0.015 {
			terms := Terms{TariffCut: 0.2, DurationMonths: 120}
			c.addOffer(id, AgreementTrade, terms, "a trade treaty cutting tariffs by 20% for 10 years.", 3)
		}
	}
}

func (c *Campaign) hasPendingFrom(partner string) bool {
	for _, pr := range c.Proposals {
		if pr.Partner == partner {
			return true
		}
	}
	return false
}

func pick(rng *rand.Rand, vals ...int) int { return vals[rng.Intn(len(vals))] }

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func isPolitical(cond string) bool {
	return cond == CondPoliticalDanzig || cond == CondPoliticalEastern
}

func rateLabel(t AgreementType) string {
	if t == AgreementConcession {
		return "revenue share"
	}
	return "interest rate"
}

func condSuffix(t Terms) string {
	if len(t.Conditions) == 0 {
		return ""
	}
	s := ", on condition: "
	for i, c := range t.Conditions {
		if i > 0 {
			s += ", "
		}
		s += Conditions[c].Name
	}
	return s
}

func joinNotes(notes []string) string {
	s := ""
	for i, n := range notes {
		if i > 0 {
			s += "; "
		}
		s += n
	}
	return s
}
