// Package campaign implements the "Poland 1921" alternate-history grand
// strategy game: a turn-based (one month per turn) simulation of economy,
// science and diplomacy, played as the Second Polish Republic.
//
// All money is expressed in millions of złoty at constant 1927 prices
// ("mln zł"). Real-world inflation is modelled separately as an index.
package campaign

import (
	"errors"
	"fmt"
	"math/rand"
)

// PlayerNation is the ID of the nation controlled by the player.
const PlayerNation = "POL"

// Errors returned by campaign actions.
var (
	ErrPendingEvents    = errors.New("resolve pending events first")
	ErrUnknownNation    = errors.New("unknown nation")
	ErrUnknownProposal  = errors.New("unknown or expired proposal")
	ErrUnknownAgreement = errors.New("unknown agreement")
	ErrUnknownTech      = errors.New("unknown technology")
	ErrUnknownEvent     = errors.New("unknown event")
	ErrInvalidTerms     = errors.New("invalid agreement terms")
)

// Date is a calendar month.
type Date struct {
	Year  int `json:"year"`
	Month int `json:"month"` // 1..12
}

// Next returns the following month.
func (d Date) Next() Date {
	if d.Month == 12 {
		return Date{d.Year + 1, 1}
	}
	return Date{d.Year, d.Month + 1}
}

// Index is the number of months since January 1921.
func (d Date) Index() int { return (d.Year-1921)*12 + d.Month - 1 }

// Before reports whether d is strictly before (year, month).
func (d Date) Before(year, month int) bool {
	return d.Index() < Date{year, month}.Index()
}

func (d Date) String() string {
	months := [...]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
	return fmt.Sprintf("%s %d", months[d.Month-1], d.Year)
}

// LogEntry is one line of the monthly report.
type LogEntry struct {
	Turn     int    `json:"turn"`
	Date     string `json:"date"`
	Category string `json:"category"` // economy, diplomacy, research, event, warning
	Text     string `json:"text"`
}

// HistoryPoint records key indicators at the end of a turn (for charts).
type HistoryPoint struct {
	Date      string  `json:"date"`
	GDP       float64 `json:"gdp"`
	GDPPerCap float64 `json:"gdp_per_capita"`
	Debt      float64 `json:"debt"`
	Treasury  float64 `json:"treasury"`
	Inflation float64 `json:"inflation"`
	Stability float64 `json:"stability"`
	Military  float64 `json:"military"`
	GermanMil float64 `json:"german_military"`
	SovietMil float64 `json:"soviet_military"`
	Research  float64 `json:"research"`
}

// Campaign is the complete, serialisable state of a game.
type Campaign struct {
	Seed int64 `json:"seed"`
	// Free history: war with any nation, joining any war between the
	// powers, keeping every conquest, research without world-knowledge dates.
	Free bool `json:"free,omitempty"`
	// PlayerID is the nation played ("" or POL: Poland).
	PlayerID    string             `json:"player,omitempty"`
	Turn        int                `json:"turn"`
	Date        Date               `json:"date"`
	Nations     map[string]*Nation `json:"nations"`
	NationOrder []string           `json:"nation_order"`

	Agreements []*Agreement `json:"agreements"`
	Proposals  []*Proposal  `json:"proposals"` // offers waiting for the player's answer
	// Negotiations counts proposals made to each partner this turn.
	Negotiations map[string]int `json:"negotiations"`

	Tech TechState `json:"tech"`

	Military  Military    `json:"military"`
	Provinces []*Province `json:"provinces"`
	Projects  []*Project  `json:"projects"`

	Politics Politics `json:"politics"`

	Regions        []RegionInfo      `json:"regions,omitempty"`
	RegionControl  map[int]string    `json:"region_control"`    // regions held by someone other than their 1921 owner
	Annexed        map[int]bool      `json:"annexed,omitempty"` // changes of sovereignty settled by treaty
	Nuked          map[int]string    `json:"nuked,omitempty"`   // regions hit by an atomic bomb, with the date
	Wars           []*War            `json:"wars"`
	Armies         []*Army           `json:"armies"`
	Industry       IndustryState     `json:"industry"`
	GameOver       bool              `json:"game_over"`
	GameOverReason string            `json:"game_over_reason,omitempty"`
	WarHistory     map[string]int    `json:"war_history,omitempty"`  // wars fought, by enemy
	Achievements   map[string]string `json:"achievements,omitempty"` // goal id -> date achieved, or "failed"

	AIWars []*AIWar `json:"ai_wars"`

	// The navy: Polish fleets, enemy navies, who holds each sea zone this
	// month, and this month's battles and landings (for the map).
	Air        AirState           `json:"air"`
	Fleets     []*Fleet           `json:"fleets,omitempty"`
	Navies     map[string]float64 `json:"navies,omitempty"`
	SeaControl map[string]string  `json:"sea_control,omitempty"`
	SeaBattles []SeaBattle        `json:"sea_battles,omitempty"`
	bombard    map[int]float64    // fleet support for attacks on coastal provinces this month

	Treaties []*Treaty          `json:"treaties"`
	Control  map[string]string  `json:"control"` // annexed nation -> controller
	Tension  map[string]float64 `json:"tension"` // war preparation against Poland, 0..100

	FiredEvents   map[string]bool `json:"fired_events"`
	PendingEvents []PendingEvent  `json:"pending_events"`
	Flags         map[string]bool `json:"flags"`

	LastBudget      BudgetReport   `json:"last_budget"`
	DebtServiceLast float64        `json:"debt_service_last"`
	Log             []LogEntry     `json:"log"`
	History         []HistoryPoint `json:"history"`
	NextID          int            `json:"next_id"`

	logTotal int // lines ever logged (the log keeps only the last ones)
}

// Player returns the player's nation.
func (c *Campaign) Player() *Nation { return c.Nations[c.me()] }

// rng returns a deterministic random source for the current turn, so that a
// game replays identically from the same seed and survives save/load.
func (c *Campaign) rng() *rand.Rand {
	return rand.New(rand.NewSource(c.Seed + int64(c.Turn)*7919))
}

func (c *Campaign) newID(prefix string) string {
	c.NextID++
	return fmt.Sprintf("%s%d", prefix, c.NextID)
}

func (c *Campaign) logf(category, format string, args ...interface{}) {
	format = c.localise(format)
	c.Log = append(c.Log, LogEntry{
		Turn:     c.Turn,
		Date:     c.Date.String(),
		Category: category,
		Text:     fmt.Sprintf(format, args...),
	})
	c.logTotal++
	const maxLog = 600
	if len(c.Log) > maxLog {
		c.Log = c.Log[len(c.Log)-maxLog:]
	}
}

// EndTurn advances the simulation by one month.
func (c *Campaign) EndTurn() error {
	if c.GameOver {
		return ErrGameOver
	}
	if len(c.PendingEvents) > 0 {
		return ErrPendingEvents
	}

	c.expireProposals()
	c.processAgreements() // payments, maturities, defaults
	c.airMonth()          // the sky over the fronts, bombing raids
	c.navalMonth()        // fleets sail and fight; sea control
	c.warTick()           // four weekly combat rounds
	if c.GameOver {
		c.recordHistory()
		c.checkGoals()
		return nil
	}
	c.monthlyIndustry() // goods, plants, military capacity
	c.economyTick()     // budget, growth, inflation, stability
	c.politicsTick()    // parties, loyalty, coalition, elections, coups
	c.aiNationsTick()   // other economies, relations drift, AI offers
	c.diplomacyTick()   // AI war preparations
	c.worldTick()       // wars between AI powers, the post-war order
	c.armiesTick()      // army upkeep, peacetime deployment
	c.checkUltimatums()
	c.researchTick()
	c.nuclearTick()

	c.Turn++
	c.Date = c.Date.Next()
	c.Negotiations = map[string]int{}

	c.checkEvents()
	c.recordHistory()
	c.checkGoals()
	return nil
}

func (c *Campaign) recordHistory() {
	p := c.Player()
	c.History = append(c.History, HistoryPoint{
		Date:      c.Date.String(),
		GDP:       p.GDP,
		GDPPerCap: p.GDP / p.Population,
		Debt:      c.ForeignDebt(),
		Treasury:  p.Treasury,
		Inflation: p.Inflation,
		Stability: p.Stability,
		Military:  p.MilitaryStock,
		GermanMil: c.Nations["GER"].MilitaryStock,
		SovietMil: c.Nations["SOV"].MilitaryStock,
		Research:  c.Tech.LastPoints,
	})
}
