package campaign

import (
	"strings"
	"testing"
)

// Any playable nation can ally with any other power that likes it enough,
// however unhistorical the pair.
func TestAnyAllianceCanBeMade(t *testing.T) {
	w := loadWorld(t)
	for _, me := range PlayableNations {
		for _, id := range PlayableNations {
			if id == me {
				continue
			}
			c := NewCampaignAs(1, me)
			c.initProvinces(w)
			c.Date = Date{1937, 1}
			c.Nations[id].Relations = 85
			// Free hands: the alliances of 1921 denounced first.
			for _, tr := range append([]*Treaty(nil), c.Treaties...) {
				if tr.Has(me) && tr.Type == TreatyAlliance {
					c.removeTreaty(tr)
				}
			}
			res, err := c.ProposeTreaty(id, TreatyAlliance)
			if err != nil {
				t.Errorf("%s → %s: %v", me, id, err)
				continue
			}
			if !res.Accepted && !strings.Contains(res.Message, "Danzig") {
				t.Errorf("%s → %s refused: %s", me, id, res.Message)
			}
		}
	}
}

// An invented alliance holds in war: Japan, allied to Poland, is asked to
// defend it; the Soviet Union, allied to Poland, marches to its defence.
func TestCallToArms(t *testing.T) {
	w := loadWorld(t)
	c := NewCampaignAs(1, "JPN")
	c.initProvinces(w)
	c.Date = Date{1939, 9}
	c.addTreaty(TreatyAlliance, "JPN", "POL", "Polish-Japanese Alliance", "")
	c.addTreaty(TreatyAlliance, "SOV", "POL", "Polish-Soviet Alliance", "")
	aw := c.startAIWar("Test war", []string{"GER"}, []string{"POL"})
	c.callToArms()
	if !contains(aw.SideB, "SOV") {
		t.Errorf("the Soviet ally should defend Poland: side B %v", aw.SideB)
	}
	asked := false
	for _, pe := range c.PendingEvents {
		asked = asked || pe.ID == "join:"+aw.ID+":b"
	}
	if !asked {
		t.Fatal("Japan should be asked to defend its Polish ally")
	}
	if err := c.ResolveEvent("join:"+aw.ID+":b", 0); err != nil {
		t.Fatal(err)
	}
	if !c.AtWar("GER") {
		t.Error("honouring the alliance should mean war with Germany")
	}

	// An ally that attacks only asks; no AI ally joins a war of conquest.
	c = NewCampaignAs(1, "USA")
	c.initProvinces(w)
	c.Date = Date{1939, 9}
	c.addTreaty(TreatyAlliance, "USA", "SOV", "Soviet-American Alliance", "")
	c.addTreaty(TreatyAlliance, "GBR", "SOV", "Anglo-Soviet Alliance", "")
	aw = c.startAIWar("Winter War", []string{"SOV"}, []string{"SWE"})
	c.callToArms()
	if contains(aw.SideA, "GBR") {
		t.Error("an ally should not join an aggressor's war on its own")
	}
	if len(c.PendingEvents) == 0 || c.PendingEvents[0].ID != "join:"+aw.ID+":a" {
		t.Errorf("the attacking ally should ask the player: %v", c.PendingEvents)
	}
}
