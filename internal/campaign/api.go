package campaign

import (
	"civilization/internal/worldmap"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Handler serves the campaign REST API under /api/campaign/.
// A single mutex guards the campaign state.
type Handler struct {
	mu        sync.Mutex
	c         *Campaign
	savesPath string
	walks     map[string]*WalkRecording // walkthroughs by plan, recorded on first use
	world     *worldmap.Map
}

// NewHandler creates a handler storing saves in savesPath. The world map is
// loaded from mapPath; without it the campaign runs without provinces.
func NewHandler(savesPath, mapPath string) *Handler {
	h := &Handler{savesPath: savesPath}
	if m, err := worldmap.Load(mapPath); err != nil {
		log.Printf("campaign: world map not loaded (%v); provinces disabled", err)
	} else {
		h.world = m
	}
	return h
}

func (h *Handler) newCampaign(seed int64) *Campaign { return h.newCampaignAs(seed, PlayerNation) }

func (h *Handler) newCampaignAs(seed int64, nation string) *Campaign {
	c := NewCampaignAs(seed, nation)
	c.initProvinces(h.world)
	return c
}

// Register mounts the API routes on mux.
func (h *Handler) Register(mux *http.ServeMux) {
	routes := map[string]func(*http.Request) (interface{}, error){
		"/api/campaign":                   h.get,
		"/api/campaign/new":               h.newGame,
		"/api/campaign/budget":            h.budget,
		"/api/campaign/propose":           h.propose,
		"/api/campaign/respond":           h.respond,
		"/api/campaign/agreement/cancel":  h.cancel,
		"/api/campaign/agreement/repay":   h.repay,
		"/api/campaign/research":          h.research,
		"/api/campaign/reform":            h.reform,
		"/api/campaign/event":             h.event,
		"/api/campaign/endturn":           h.endTurn,
		"/api/campaign/endweek":           h.endWeek,
		"/api/campaign/project":           h.project,
		"/api/campaign/project/cancel":    h.cancelProject,
		"/api/campaign/military/queue":    h.militaryQueue,
		"/api/campaign/military/dequeue":  h.militaryDequeue,
		"/api/campaign/military/disband":  h.militaryDisband,
		"/api/campaign/military/policy":   h.militaryPolicy,
		"/api/campaign/politics/policy":   h.politicsPolicy,
		"/api/campaign/politics/action":   h.politicsAction,
		"/api/campaign/diplomacy/propose": h.diplomacyPropose,
		"/api/campaign/diplomacy/cancel":  h.diplomacyCancel,
		"/api/campaign/diplomacy/action":  h.diplomacyAction,
		"/api/campaign/report":            h.report,
		"/api/campaign/war/front":         h.warFront,
		"/api/campaign/war/declare":       h.warDeclare,
		"/api/campaign/war/join":          h.warJoin,
		"/api/campaign/fleet/create":      h.fleetCreate,
		"/api/campaign/air/missions":      h.airMissions,
		"/api/campaign/fleet/assign":      h.fleetAssign,
		"/api/campaign/fleet/order":       h.fleetOrder,
		"/api/campaign/fleet/disband":     h.fleetDisband,
		"/api/campaign/war/peace":         h.warPeace,
		"/api/campaign/war/nuke":          h.warNuke,
		"/api/campaign/military/nuke":     h.militaryNuke,
		"/api/campaign/army/create":       h.armyCreate,
		"/api/campaign/industry/relocate": h.industryRelocate,
		"/api/campaign/army/disband":      h.armyDisband,
		"/api/campaign/army/assign":       h.armyAssign,
		"/api/campaign/army/order":        h.armyOrder,
		"/api/campaign/save":              h.save,
		"/api/campaign/saves":             h.listSaves,
		"/api/campaign/load":              h.load,
		"/api/campaign/walkthrough":       h.walkthrough,
		"/api/campaign/walkthrough/load":  h.walkthroughLoad,
	}
	for path, fn := range routes {
		fn := fn
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet && r.Method != http.MethodPost {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			h.mu.Lock()
			if h.c == nil {
				h.c = h.newCampaign(time.Now().UnixNano())
			}
			out, err := fn(r)
			msg := ""
			if err != nil {
				msg = h.c.localise(err.Error())
			}
			h.mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			if err != nil {
				status := http.StatusBadRequest
				var ae *ActionError
				if !errors.As(err, &ae) && !isUserError(err) {
					status = http.StatusInternalServerError
				}
				w.WriteHeader(status)
				json.NewEncoder(w).Encode(map[string]string{"error": msg})
				return
			}
			json.NewEncoder(w).Encode(out)
		})
	}
}

func isUserError(err error) bool {
	for _, e := range []error{ErrPendingEvents, ErrUnknownNation, ErrUnknownProposal, ErrUnknownAgreement,
		ErrUnknownTech, ErrUnknownEvent, ErrInvalidTerms, ErrGameOver} {
		if errors.Is(err, e) {
			return true
		}
	}
	return false
}

func decode(r *http.Request, v interface{}) error {
	if r.Method != http.MethodPost {
		return &ActionError{"POST required"}
	}
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return &ActionError{"invalid request body: " + err.Error()}
	}
	return nil
}

// ---- View ---------------------------------------------------------------

// TechView is a technology with its status for the player.
type TechView struct {
	Tech
	Researched bool    `json:"researched"`
	Available  bool    `json:"available"`
	Reason     string  `json:"reason"`
	Progress   float64 `json:"progress"`
}

// LenderView summarises a nation's willingness to lend.
type LenderView struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Limit          float64  `json:"limit"`
	Exposure       float64  `json:"exposure"`
	Free           float64  `json:"free"`
	IndicativeRate float64  `json:"indicative_rate"` // for a 100 mln zł, 15-year loan
	Condition      string   `json:"condition"`
	ConditionAbove float64  `json:"condition_above"`
	Sectors        []string `json:"sectors"`
}

// Derived holds computed values for the UI.
type Derived struct {
	ForeignDebt   float64                               `json:"foreign_debt"`
	DebtRatio     float64                               `json:"debt_ratio"`
	TradeFactor   float64                               `json:"trade_factor"`
	WorldCycle    float64                               `json:"world_cycle"`
	Modifiers     TechModifiers                         `json:"modifiers"`
	Techs         []TechView                            `json:"techs"`
	Lenders       []LenderView                          `json:"lenders"`
	Conditions    map[string]ConditionInfo              `json:"conditions"`
	Sectors       map[string]string                     `json:"sectors"`
	CanReform     bool                                  `json:"can_reform"`
	ReformReason  string                                `json:"reform_reason"`
	AdviserActive bool                                  `json:"adviser_active"`
	ProjectTypes  []ProjectType                         `json:"project_types"`
	UnitTypes     []UnitType                            `json:"unit_types"`
	UnitQuality   map[string]float64                    `json:"unit_quality"`
	Doctrines     interface{}                           `json:"doctrines"`
	ArmsCatalog   interface{}                           `json:"arms_catalog"`
	ProjectCost   float64                               `json:"project_cost"`
	Parties       []Party                               `json:"parties"`
	PolicyOptions map[string][]string                   `json:"policy_options"`
	Demands       []Demand                              `json:"demands"`
	Threats       []ThreatView                          `json:"threats"`
	Alignment     string                                `json:"alignment"`
	Willingness   map[string]map[string]WillingnessView `json:"willingness"`
	Intermarium   []string                              `json:"intermarium"`
	Fronts        []FrontView                           `json:"fronts"`
	Armies        []ArmyView                            `json:"armies"`
	Goods         interface{}                           `json:"goods"`
	PlantTypes    []PlantType                           `json:"plant_types"`
	Garrison      map[string]float64                    `json:"garrison"`       // formations outside the armies
	GarrisonPower float64                               `json:"garrison_power"` // their strength, with reservists
	ArmyOrders    map[string]string                     `json:"army_orders"`
	Postures      map[string]string                     `json:"postures"`
	WarPower      float64                               `json:"war_power"`
	Occupied      float64                               `json:"occupied"`
	WorldWars     []AIWarView                           `json:"world_wars"`
	Goals         []GoalStatus                          `json:"goals"`
	Navy          NavyView                              `json:"navy"`
	Air           AirView                               `json:"air"`
	Player        PlayerInfo                            `json:"player"`
	Playable      []PlayerInfo                          `json:"playable"`
}

// PlayerInfo names a playable nation.
type PlayerInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Adjective   string `json:"adjective"`
	Capital     string `json:"capital"`
	CapitalCity string `json:"capital_city"`
	Intro       string `json:"intro,omitempty"`
}

func playerInfo(id string) PlayerInfo {
	pk := nationPacks[id]
	intro := pk.Intro
	if id == PlayerNation {
		intro = "The original campaign: the Second Polish Republic between Germany and Soviet Russia, with its own events, goals and walkthroughs."
	}
	return PlayerInfo{ID: id, Name: pk.Name, Adjective: pk.Adjective, Capital: pk.Capital, CapitalCity: pk.CapitalCity, Intro: intro}
}

// localiseMap rewrites UI descriptions written for Poland.
func (c *Campaign) localiseMap(m map[string]string) map[string]string {
	if c.polish() {
		return m
	}
	out := map[string]string{}
	for k, v := range m {
		out[k] = c.localise(v)
	}
	return out
}

// WillingnessView is an AI power's attitude to a treaty proposal.
type WillingnessView struct {
	Score  float64 `json:"score"`
	Need   float64 `json:"need"`
	Reason string  `json:"reason,omitempty"`
}

// View is the full API response: campaign state plus derived values.
type View struct {
	*Campaign
	Derived Derived `json:"derived"`
}

func (h *Handler) view() *View {
	c := h.c
	// Send empty lists as [] rather than null.
	if c.PendingEvents == nil {
		c.PendingEvents = []PendingEvent{}
	}
	if c.Proposals == nil {
		c.Proposals = []*Proposal{}
	}
	if c.Agreements == nil {
		c.Agreements = []*Agreement{}
	}
	if c.Projects == nil {
		c.Projects = []*Project{}
	}
	if c.Provinces == nil {
		c.Provinces = []*Province{}
	}
	if c.Military.Queue == nil {
		c.Military.Queue = []BuildOrder{}
	}
	p := c.Player()
	d := Derived{
		ForeignDebt:   c.ForeignDebt(),
		DebtRatio:     c.ForeignDebt() / math.Max(p.GDP, 1),
		TradeFactor:   c.tradeFactor(),
		WorldCycle:    worldCycle(c.Date),
		Modifiers:     c.techModifiers(),
		Conditions:    Conditions,
		Sectors:       ConcessionSectors,
		AdviserActive: c.hasActiveCondition(CondAdviser),
		ProjectTypes:  ProjectTypes,
		ProjectCost:   c.projectSpending(),
		UnitTypes:     UnitTypes,
		UnitQuality:   map[string]float64{},
		Doctrines:     Doctrines,
		ArmsCatalog:   ArmsCatalog,
		Parties:       c.parties(),
		PolicyOptions: PolicyOptions,
		Demands:       c.Demands(),
		Threats:       c.Threats(),
		Alignment:     c.Alignment(),
		Willingness:   map[string]map[string]WillingnessView{},
		Intermarium:   IntermariumMembers,
		Fronts:        c.Fronts(),
		Armies:        c.ArmyViews(),
		Goods:         Goods,
		PlantTypes:    PlantTypes,
		Garrison:      c.poolUnits(),
		GarrisonPower: c.garrisonPower(),
		ArmyOrders:    c.localiseMap(ArmyOrders),
		Postures:      c.localiseMap(Postures),
		Player:        playerInfo(c.me()),
		WarPower:      c.warPower(),
		Occupied:      c.occupiedShare(),
		WorldWars:     c.WorldWars(),
		Goals:         c.GoalStatuses(),
		Navy:          c.navyView(),
		Air:           c.airView(),
	}
	if c.Wars == nil {
		c.Wars = []*War{}
	}
	if d.Threats == nil {
		d.Threats = []ThreatView{} // the page reads .length
	}
	for _, id := range PlayableNations {
		d.Playable = append(d.Playable, playerInfo(id))
	}
	d.Navy.Orders = c.localiseMap(d.Navy.Orders)
	d.Air.Missions = c.localiseMap(d.Air.Missions)
	for _, id := range c.NationOrder {
		if id == c.me() {
			continue
		}
		w := map[string]WillingnessView{}
		for _, typ := range []string{TreatyNAP, TreatyAlliance, TreatyGuarantee} {
			sc, need, reason := c.Willingness(id, typ)
			w[typ] = WillingnessView{sc, need, reason}
		}
		d.Willingness[id] = w
	}
	if c.Treaties == nil {
		c.Treaties = []*Treaty{}
	}
	if d.Demands == nil {
		d.Demands = []Demand{}
	}
	if c.Politics.Government == nil {
		c.Politics.Government = []string{}
	}
	for i := range UnitTypes {
		d.UnitQuality[UnitTypes[i].ID] = c.unitQuality(&UnitTypes[i])
	}
	d.CanReform, d.ReformReason = c.CanReformCurrency()
	for i := range Techs {
		t := &Techs[i]
		avail, reason := c.TechStatus(t)
		d.Techs = append(d.Techs, TechView{Tech: *t, Researched: c.Tech.Researched[t.ID],
			Available: avail, Reason: reason, Progress: c.Tech.Progress[t.ID]})
	}
	for _, id := range c.NationOrder {
		n := c.Nations[id]
		if !n.CanLend {
			continue
		}
		limit := c.LendingLimit(n)
		exp := c.Exposure(id)
		d.Lenders = append(d.Lenders, LenderView{
			ID: id, Name: n.Name, Limit: limit, Exposure: exp, Free: limit - exp,
			IndicativeRate: c.RequiredRate(n, AgreementLoan, Terms{Amount: 100, DurationMonths: 180}),
			Condition:      n.LoanCondition, ConditionAbove: n.ConditionAbove,
			Sectors: concessionInterest[id],
		})
	}
	return &View{Campaign: c, Derived: d}
}

// ---- Handlers -----------------------------------------------------------

func (h *Handler) get(r *http.Request) (interface{}, error) { return h.view(), nil }

func (h *Handler) newGame(r *http.Request) (interface{}, error) {
	var req struct {
		Seed   int64  `json:"seed"`
		Free   bool   `json:"free"`
		Nation string `json:"nation"`
		Start  *Date  `json:"start"`
	}
	if r.Method == http.MethodPost && r.ContentLength > 0 {
		if err := decode(r, &req); err != nil {
			return nil, err
		}
	}
	explicitSeed := req.Seed != 0
	if !explicitSeed {
		req.Seed = time.Now().UnixNano()
	}
	if nationPacks[req.Nation] == nil {
		req.Nation = PlayerNation
	}
	var c *Campaign
	if req.Start != nil && (Date{1921, 1}).Before(req.Start.Year, req.Start.Month) {
		// History is played with chance: if the nation did not live to the
		// chosen month, try another history (unless the seed was given).
		tries := 8
		if explicitSeed {
			tries = 1
		}
		for i := 0; i < tries; i++ {
			c = NewCampaignAt(h.world, req.Seed+int64(i)*7919, req.Nation, req.Free, *req.Start)
			if !c.GameOver && c.controller(req.Nation) == req.Nation {
				break
			}
		}
		if c.GameOver || c.controller(req.Nation) != req.Nation {
			return nil, fmt.Errorf("%s did not survive to %s in any history tried (it fell by %s): choose an earlier date", c.Player().Name, *req.Start, c.Date)
		}
	} else {
		c = h.newCampaignAs(req.Seed, req.Nation)
		c.Free = req.Free
	}
	h.c = c
	if req.Free {
		h.c.logf("world", "Free history: any nation can be fought, any war joined, every conquest kept; science is limited only by what Poland researches.")
	}
	return h.view(), nil
}

func (h *Handler) budget(r *http.Request) (interface{}, error) {
	var b Budget
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	if err := h.c.SetBudget(b); err != nil {
		return nil, err
	}
	return h.view(), nil
}

func (h *Handler) propose(r *http.Request) (interface{}, error) {
	var req ProposalRequest
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	res, err := h.c.Propose(req)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"result": res, "state": h.view()}, nil
}

func (h *Handler) respond(r *http.Request) (interface{}, error) {
	var req struct {
		ID     string `json:"id"`
		Accept bool   `json:"accept"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if _, err := h.c.RespondToProposal(req.ID, req.Accept); err != nil {
		return nil, err
	}
	return h.view(), nil
}

func (h *Handler) idAction(r *http.Request, fn func(string) error) (interface{}, error) {
	var req struct {
		ID string `json:"id"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := fn(req.ID); err != nil {
		return nil, err
	}
	return h.view(), nil
}

func (h *Handler) cancel(r *http.Request) (interface{}, error) {
	return h.idAction(r, h.c.CancelAgreement)
}

func (h *Handler) repay(r *http.Request) (interface{}, error) {
	return h.idAction(r, h.c.RepayLoan)
}

func (h *Handler) research(r *http.Request) (interface{}, error) {
	return h.idAction(r, h.c.SetResearch)
}

func (h *Handler) reform(r *http.Request) (interface{}, error) {
	if r.Method != http.MethodPost {
		return nil, &ActionError{"POST required"}
	}
	if err := h.c.ReformCurrency(); err != nil {
		return nil, err
	}
	return h.view(), nil
}

func (h *Handler) project(r *http.Request) (interface{}, error) {
	var req struct {
		Region int    `json:"region"`
		Type   string `json:"type"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := h.c.StartProject(req.Region, req.Type); err != nil {
		return nil, err
	}
	return h.view(), nil
}

func (h *Handler) cancelProject(r *http.Request) (interface{}, error) {
	return h.idAction(r, h.c.CancelProject)
}

func (h *Handler) militaryQueue(r *http.Request) (interface{}, error) {
	var req struct {
		Unit  string `json:"unit"`
		Count int    `json:"count"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := h.c.QueueUnit(req.Unit, req.Count); err != nil {
		return nil, err
	}
	return h.view(), nil
}

func (h *Handler) militaryDequeue(r *http.Request) (interface{}, error) {
	var req struct {
		Index int `json:"index"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := h.c.DequeueUnit(req.Index); err != nil {
		return nil, err
	}
	return h.view(), nil
}

func (h *Handler) militaryDisband(r *http.Request) (interface{}, error) {
	var req struct {
		Unit  string `json:"unit"`
		Count int    `json:"count"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := h.c.DisbandUnit(req.Unit, req.Count); err != nil {
		return nil, err
	}
	return h.view(), nil
}

func (h *Handler) militaryPolicy(r *http.Request) (interface{}, error) {
	var req struct {
		Doctrine string  `json:"doctrine"`
		Training float64 `json:"training"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := h.c.SetMilitaryPolicy(req.Doctrine, req.Training); err != nil {
		return nil, err
	}
	return h.view(), nil
}

func (h *Handler) politicsPolicy(r *http.Request) (interface{}, error) {
	var req struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := h.c.SetPolicy(req.Key, req.Value); err != nil {
		return nil, err
	}
	return h.view(), nil
}

func (h *Handler) politicsAction(r *http.Request) (interface{}, error) {
	var req struct {
		Action string `json:"action"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := h.c.PoliticalAction(req.Action); err != nil {
		return nil, err
	}
	return h.view(), nil
}

func (h *Handler) diplomacyPropose(r *http.Request) (interface{}, error) {
	var req struct {
		Partner string `json:"partner"`
		Type    string `json:"type"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	res, err := h.c.ProposeTreaty(req.Partner, req.Type)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"result": res, "state": h.view()}, nil
}

func (h *Handler) diplomacyCancel(r *http.Request) (interface{}, error) {
	return h.idAction(r, h.c.CancelTreaty)
}

func (h *Handler) diplomacyAction(r *http.Request) (interface{}, error) {
	var req struct {
		Action  string `json:"action"`
		Partner string `json:"partner"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := h.c.DiplomaticAction(req.Action, req.Partner); err != nil {
		return nil, err
	}
	return h.view(), nil
}

func (h *Handler) warFront(r *http.Request) (interface{}, error) {
	var req struct {
		Enemy      string  `json:"enemy"`
		Posture    string  `json:"posture"`
		Allocation float64 `json:"allocation"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := h.c.SetFront(req.Enemy, req.Posture, req.Allocation); err != nil {
		return nil, err
	}
	return h.view(), nil
}

func (h *Handler) warNuke(r *http.Request) (interface{}, error) {
	var req struct {
		Enemy  string `json:"enemy"`
		Region int    `json:"region"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := h.c.NuclearStrike(req.Enemy, req.Region); err != nil {
		return nil, err
	}
	return h.view(), nil
}

func (h *Handler) militaryNuke(r *http.Request) (interface{}, error) {
	if err := h.c.BuildNuke(); err != nil {
		return nil, err
	}
	return h.view(), nil
}

func (h *Handler) industryRelocate(r *http.Request) (interface{}, error) {
	var req struct {
		From int    `json:"from"`
		Type string `json:"type"`
		To   int    `json:"to"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := h.c.RelocatePlant(req.From, req.Type, req.To); err != nil {
		return nil, err
	}
	return h.view(), nil
}

func (h *Handler) armyCreate(r *http.Request) (interface{}, error) {
	var req struct {
		Name     string `json:"name"`
		Location int    `json:"location"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if _, err := h.c.CreateArmy(strings.TrimSpace(req.Name), req.Location); err != nil {
		return nil, err
	}
	return h.view(), nil
}

func (h *Handler) armyDisband(r *http.Request) (interface{}, error) {
	var req struct {
		ID string `json:"id"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := h.c.DisbandArmy(req.ID); err != nil {
		return nil, err
	}
	return h.view(), nil
}

func (h *Handler) armyAssign(r *http.Request) (interface{}, error) {
	var req struct {
		ID    string  `json:"id"`
		Unit  string  `json:"unit"`
		Count float64 `json:"count"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := h.c.AssignUnits(req.ID, req.Unit, req.Count); err != nil {
		return nil, err
	}
	return h.view(), nil
}

func (h *Handler) armyOrder(r *http.Request) (interface{}, error) {
	var req struct {
		ID     string `json:"id"`
		Order  string `json:"order"`
		Target int    `json:"target"`
		Auto   bool   `json:"auto"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := h.c.OrderArmy(req.ID, req.Order, req.Target, req.Auto); err != nil {
		return nil, err
	}
	return h.view(), nil
}

func (h *Handler) warDeclare(r *http.Request) (interface{}, error) {
	var req struct {
		Partner string `json:"partner"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := h.c.DeclareWar(req.Partner); err != nil {
		return nil, err
	}
	return h.view(), nil
}

func (h *Handler) airMissions(r *http.Request) (interface{}, error) {
	var req struct {
		Fighters string `json:"fighters"`
		Bombers  string `json:"bombers"`
		Target   string `json:"target"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := h.c.SetAirMissions(req.Fighters, req.Bombers, req.Target); err != nil {
		return nil, err
	}
	return h.view(), nil
}

func (h *Handler) fleetCreate(r *http.Request) (interface{}, error) {
	var req struct {
		Name string `json:"name"`
		Zone string `json:"zone"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if _, err := h.c.CreateFleet(req.Name, req.Zone); err != nil {
		return nil, err
	}
	return h.view(), nil
}

func (h *Handler) fleetAssign(r *http.Request) (interface{}, error) {
	var req struct {
		ID    string  `json:"id"`
		Unit  string  `json:"unit"`
		Count float64 `json:"count"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := h.c.AssignShips(req.ID, req.Unit, req.Count); err != nil {
		return nil, err
	}
	return h.view(), nil
}

func (h *Handler) fleetOrder(r *http.Request) (interface{}, error) {
	var req struct {
		ID     string `json:"id"`
		Order  string `json:"order"`
		Zone   string `json:"zone"`
		Region int    `json:"region"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := h.c.OrderFleet(req.ID, req.Order, req.Zone, req.Region); err != nil {
		return nil, err
	}
	return h.view(), nil
}

func (h *Handler) fleetDisband(r *http.Request) (interface{}, error) {
	var req struct {
		ID string `json:"id"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := h.c.DisbandFleet(req.ID); err != nil {
		return nil, err
	}
	return h.view(), nil
}

func (h *Handler) warJoin(r *http.Request) (interface{}, error) {
	var req struct {
		War   string `json:"war"`
		SideA bool   `json:"side_a"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := h.c.JoinAIWar(req.War, req.SideA); err != nil {
		return nil, err
	}
	return h.view(), nil
}

func (h *Handler) warPeace(r *http.Request) (interface{}, error) {
	var req struct {
		Enemy string `json:"enemy"`
		Terms string `json:"terms"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	res, err := h.c.ProposePeace(req.Enemy, req.Terms)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"result": res, "state": h.view()}, nil
}

func (h *Handler) report(r *http.Request) (interface{}, error) {
	return h.c.MakeReport(), nil
}

func (h *Handler) event(r *http.Request) (interface{}, error) {
	var req struct {
		ID     string `json:"id"`
		Choice int    `json:"choice"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := h.c.ResolveEvent(req.ID, req.Choice); err != nil {
		return nil, err
	}
	return h.view(), nil
}

func (h *Handler) endTurn(r *http.Request) (interface{}, error) {
	var req struct {
		Months int `json:"months"`
	}
	if r.ContentLength > 0 {
		if err := decode(r, &req); err != nil {
			return nil, err
		}
	} else if r.Method != http.MethodPost {
		return nil, &ActionError{"POST required"}
	}
	if req.Months < 1 {
		req.Months = 1
	}
	if req.Months > 12 {
		req.Months = 12
	}
	// Advance several months at once, stopping as soon as an event needs a decision.
	for i := 0; i < req.Months; i++ {
		if err := h.c.EndTurn(); err != nil {
			return nil, err
		}
		if len(h.c.PendingEvents) > 0 || len(h.c.Wars) > 0 || h.c.GameOver {
			break // events, war and defeat need the player's attention
		}
	}
	return h.view(), nil
}

// endWeek fights one week of the war (or ends the month in peace).
func (h *Handler) endWeek(r *http.Request) (interface{}, error) {
	if r.Method != http.MethodPost {
		return nil, &ActionError{"POST required"}
	}
	if err := h.c.EndWeek(); err != nil {
		return nil, err
	}
	return h.view(), nil
}

// ---- Save / load ----------------------------------------------------------

const savePrefix = "campaign_"

func (h *Handler) save(r *http.Request) (interface{}, error) {
	if r.Method != http.MethodPost {
		return nil, &ActionError{"POST required"}
	}
	if err := os.MkdirAll(h.savesPath, 0o755); err != nil {
		return nil, err
	}
	name := savePrefix + h.c.me() + "_" + h.c.Date.String() + "_" + time.Now().Format("2006-01-02_15-04-05") + ".json"
	name = strings.ReplaceAll(name, " ", "-")
	data, err := json.Marshal(h.c)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(h.savesPath, name), data, 0o644); err != nil {
		return nil, err
	}
	return map[string]string{"filename": name}, nil
}

func (h *Handler) listSaves(r *http.Request) (interface{}, error) {
	entries, err := os.ReadDir(h.savesPath)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	// Each save: the nation and month it holds (from its name), and when it
	// was saved; the newest first.
	type saveInfo struct {
		File   string `json:"file"`
		Nation string `json:"nation,omitempty"`
		Date   string `json:"date"`
		Saved  string `json:"saved"`
		t      time.Time
	}
	list := []saveInfo{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasPrefix(e.Name(), savePrefix) || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		si := saveInfo{File: e.Name()}
		if fi, err := e.Info(); err == nil {
			si.t = fi.ModTime()
			si.Saved = si.t.Format("2006-01-02 15:04")
		}
		// campaign_[NAT_]Mon-YYYY_stamp.json
		parts := strings.Split(strings.TrimPrefix(e.Name(), savePrefix), "_")
		if len(parts) > 0 && len(parts[0]) == 3 && strings.ToUpper(parts[0]) == parts[0] {
			si.Nation, parts = parts[0], parts[1:]
		}
		if len(parts) > 0 {
			si.Date = strings.ReplaceAll(parts[0], "-", " ")
		}
		list = append(list, si)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].t.After(list[j].t) })
	names := make([]string, len(list))
	for i, si := range list {
		names[i] = si.File
	}
	return map[string]any{"saves": names, "details": list}, nil
}

func (h *Handler) load(r *http.Request) (interface{}, error) {
	var req struct {
		Filename string `json:"filename"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	name := filepath.Base(req.Filename) // never leave the saves directory
	if !strings.HasPrefix(name, savePrefix) || !strings.HasSuffix(name, ".json") {
		return nil, &ActionError{"not a campaign save file"}
	}
	data, err := os.ReadFile(filepath.Join(h.savesPath, name))
	if err != nil {
		return nil, &ActionError{"cannot read save: " + err.Error()}
	}
	c := &Campaign{}
	if err := json.Unmarshal(data, c); err != nil {
		return nil, &ActionError{"corrupt save: " + err.Error()}
	}
	if c.Player() == nil {
		return nil, &ActionError{"save has no player nation"}
	}
	if c.Negotiations == nil {
		c.Negotiations = map[string]int{}
	}
	if c.Flags == nil {
		c.Flags = map[string]bool{}
	}
	if c.FiredEvents == nil {
		c.FiredEvents = map[string]bool{}
	}
	if h.world != nil && len(c.Regions) > 0 && len(c.Regions) < len(h.world.Regions) {
		c.upgradeMap(h.world) // a save from before the finer provinces
	}
	if h.world != nil && len(c.Regions) == len(h.world.Regions) {
		c.assignZones(h.world) // saves from before the navy
	}
	h.c = c
	return h.view(), nil
}
