package campaign

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"
)

// Wars between other powers on the map. Who is winning is decided by the
// war's progress (strength against strength, in worldTick); the front line
// follows it: each week the side ahead takes border provinces of the other
// until the land it holds matches its progress, and gives them back when
// the war turns. Provinces held by Poland are never part of these fronts.

// aiFrontWeek moves the front of an AI war by a week.
func (c *Campaign) aiFrontWeek(w *AIWar, rng *rand.Rand) {
	if len(c.Regions) == 0 {
		return
	}
	pA, pB := 0.0, 0.0
	if w.Progress > 0 {
		pA = w.Progress / 100
	} else {
		pB = -w.Progress / 100
	}
	c.aiAdvance(w, w.SideA, w.SideB, pA, rng)
	c.aiAdvance(w, w.SideB, w.SideA, pB, rng)
}

// aiAdvance: att takes land of def up to a share of p, or gives it back.
func (c *Campaign) aiAdvance(w *AIWar, att, def []string, p float64, rng *rand.Rand) {
	inAtt := c.sideSet(att)
	inDef := c.sideSet(def)
	total, lost := 0.0, 0.0
	for r, reg := range c.Regions {
		if r == 0 || !contains(def, reg.Owner) || reg.Owner == c.me() || c.regionController(r) == c.me() || !c.inTheatre(w, r) {
			continue
		}
		v := c.aiValue(w, r) + 0.002
		total += v
		if inAtt[c.regionController(r)] {
			lost += v
		}
	}
	if total == 0 {
		return
	}
	target := 0.85 * p
	share := lost / total
	switch {
	case share < target-0.01:
		n := 1 + int((target-share)*8)
		if n > 3 {
			n = 3
		}
		if w.Theatre == TheatreAsia {
			n = 1 // the provinces are large: one at a time
		}
		for i := 0; i < n; i++ {
			if !c.aiTake(w, inAtt, inDef, rng) {
				break
			}
		}
	case share > target+0.06:
		maxV := math.Inf(1)
		if w.Theatre == TheatreAsia {
			// A big province is handed back only if the front still
			// reaches its target without it: never back and forth.
			maxV = lost - target*total
		}
		c.aiGiveBack(w, inAtt, inDef, def, maxV)
	}
}

// sideSet: the controllers that fight on a side (a side's member and
// whoever it controls count).
func (c *Campaign) sideSet(side []string) map[string]bool {
	m := map[string]bool{}
	for _, id := range side {
		if c.controller(id) == id {
			m[id] = true
		}
	}
	return m
}

// aiTake: an attacker takes the most valuable defender province on the
// front.
func (c *Campaign) aiTake(w *AIWar, inAtt, inDef map[string]bool, rng *rand.Rand) bool {
	best, from, bs := 0, 0, -1.0
	for r, reg := range c.Regions {
		if r == 0 || reg.Owner == c.me() || !inDef[c.regionController(r)] || !c.inTheatre(w, r) || c.aiHolds(w, r) {
			continue
		}
		for _, nb := range c.aiNeighbours(w, r) {
			if !inAtt[c.regionController(nb)] {
				continue
			}
			// The attacker goes round a fortified line (through Belgium, not
			// at the Maginot Line).
			s := (c.aiValue(w, r)*3 + 0.3/c.Regions[r].Defence + 0.3*rng.Float64()) / c.fortFactor(r)
			if s > bs {
				best, from, bs = r, nb, s
			}
			break
		}
	}
	if best == 0 {
		return false
	}
	who := c.aiTaker(w, from, best)
	if w.Theatre != TheatreAsia {
		who = c.strongestAt(w, best, inAtt, who)
	}
	c.setRegionController(best, who)
	w.Attacks = append(w.Attacks, [2]int{from, best})
	w.Taken = append(w.Taken, fmt.Sprintf("%s takes %s", nationLabel(c, who), c.Regions[best].Name))
	return true
}

// aiGiveBack: the war has turned; the defender retakes a province.
func (c *Campaign) aiGiveBack(w *AIWar, inAtt, inDef map[string]bool, def []string, maxV float64) {
	best, from, bv := 0, 0, -1.0
	for r, reg := range c.Regions {
		if r == 0 || !contains(def, reg.Owner) || !inAtt[c.regionController(r)] || !c.inTheatre(w, r) {
			continue
		}
		for _, nb := range c.aiNeighbours(w, r) {
			if v := c.aiValue(w, r); inDef[c.regionController(nb)] && v > bv && v <= maxV && !c.aiKeeps(w, r) {
				best, from, bv = r, nb, v
				break
			}
		}
	}
	if best == 0 {
		return
	}
	who := c.regionController(from)
	if w.Theatre == TheatreAsia {
		who = c.Regions[best].Owner
	}
	c.setRegionController(best, c.Regions[best].Owner)
	w.Attacks = append(w.Attacks, [2]int{from, best})
	w.Taken = append(w.Taken, fmt.Sprintf("%s retakes %s", nationLabel(c, who), c.Regions[best].Name))
}

// aiFront: the provinces fought over in an AI war (for the map).
func (c *Campaign) aiFront(w *AIWar) []int {
	inA, inB := c.sideSet(w.SideA), c.sideSet(w.SideB)
	seen := map[int]bool{}
	var out []int
	for r, reg := range c.Regions {
		if r == 0 || reg.Owner == c.me() && c.regionController(r) == c.me() {
			continue
		}
		o := c.regionController(r)
		if o == c.me() || !inA[o] && !inB[o] || !c.inTheatre(w, r) {
			continue
		}
		for _, nb := range c.aiNeighbours(w, r) {
			on := c.regionController(nb)
			if inA[o] && inB[on] || inB[o] && inA[on] {
				if !seen[r] {
					seen[r] = true
					out = append(out, r)
				}
				break
			}
		}
	}
	sort.Ints(out)
	return out
}

// settleAIWarMap: when an AI war ends, the winners' land comes back to them
// and a loser that makes peace gets its land back.
func (c *Campaign) settleAIWarMap(winners, losers []string, occupied map[string]bool) {
	for r, o := range c.RegionControl {
		owner := c.Regions[r].Owner
		switch {
		case contains(losers, o) && contains(winners, owner):
			delete(c.RegionControl, r)
		case contains(winners, o) && contains(losers, owner) && !occupied[owner]:
			delete(c.RegionControl, r)
		}
	}
}

// aiWarNews: the month's changes on the AI fronts, for the log.
func (c *Campaign) aiWarNews(w *AIWar) {
	if len(w.Taken) == 0 {
		return
	}
	list := w.Taken
	if len(list) > 6 {
		list = append(append([]string(nil), list[:6]...), fmt.Sprintf("and %d more", len(w.Taken)-6))
	}
	c.logf("world", "%s: %s.", w.Name, strings.Join(list, "; "))
}

// strongestAt: of the attackers touching r, the one with most strength to
// spare takes it — the Wehrmacht, not its Italian ally, takes Paris.
func (c *Campaign) strongestAt(w *AIWar, r int, inAtt map[string]bool, who string) string {
	side := w.SideA
	if !contains(side, who) {
		side = w.SideB
	}
	bs := -1.0
	for _, nb := range c.aiNeighbours(w, r) {
		id := c.regionController(nb)
		if !inAtt[id] {
			continue
		}
		if s := c.sideStrength(w, []string{id}); s > bs {
			who, bs = id, s
		}
	}
	return who
}
