package campaign

import (
	"fmt"
	"strings"
)

// Battle is one fight of a week on the map, for the battle report and the
// map's battle markers.
type Battle struct {
	Week      int      `json:"week"` // 1..4 of the month
	Region    int      `json:"region"`
	Name      string   `json:"name"`
	X         float64  `json:"x"`
	Y         float64  `json:"y"`
	Enemy     string   `json:"enemy"`
	Ours      bool     `json:"ours"` // the player attacked
	Kind      string   `json:"kind"` // attack | defence | landing | airdrop
	From      []int    `json:"from,omitempty"`
	Armies    []string `json:"armies,omitempty"` // the player's armies in it
	Attack    float64  `json:"attack"`
	Defence   float64  `json:"defence"`
	OurLoss   float64  `json:"our_loss"` // strength lost
	EnemyLoss float64  `json:"enemy_loss"`
	Chance    float64  `json:"chance"` // of the attacker breaking through
	Result    string   `json:"result"` // taken | held (our attack failed) | repulsed | lost
	Note      string   `json:"note"`
}

func (c *Campaign) newBattle(week, t int, enemy, kind string, ours bool, armies []*Army) *Battle {
	reg := c.Regions[t]
	b := Battle{Week: week + 1, Region: t, Name: reg.Name, X: reg.X, Y: reg.Y, Enemy: enemy, Ours: ours, Kind: kind}
	for _, a := range armies {
		b.Armies = append(b.Armies, a.Name)
		if ours && !containsInt(b.From, a.Location) {
			b.From = append(b.From, a.Location)
		}
	}
	c.Battles = append(c.Battles, b)
	return &c.Battles[len(c.Battles)-1]
}

// battleIndex: battles are appended, so keep indexes, not pointers, across appends.
func (c *Campaign) battleAt(i int) *Battle { return &c.Battles[i] }

func pctText(x float64) string { return fmt.Sprintf("%.0f%%", x*100) }

func oddsText(att, def float64) string {
	if def <= 0 {
		return "—"
	}
	return fmt.Sprintf("%.2f:1", att/def)
}

// BattleSummary: the week's battles in a line, for the log.
func (c *Campaign) battleSummary(week int) string {
	var parts []string
	for _, b := range c.Battles {
		if b.Week != week {
			continue
		}
		switch b.Result {
		case "taken":
			parts = append(parts, "took "+b.Name)
		case "held":
			parts = append(parts, "attack on "+b.Name+" failed")
		case "repulsed":
			parts = append(parts, "held "+b.Name)
		case "lost":
			parts = append(parts, "lost "+b.Name)
		}
	}
	return strings.Join(parts, "; ")
}

// resetMoves forgets the armies' last moves.
func (c *Campaign) resetMoves() {
	for _, a := range c.Armies {
		a.From, a.Moved = 0, ""
	}
}
