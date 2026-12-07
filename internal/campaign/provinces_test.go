package campaign

import (
	"civilization/internal/worldmap"
	"testing"
)

func loadWorld(t *testing.T) *worldmap.Map {
	t.Helper()
	m, err := worldmap.Load("../../web/campaign/data/world.json")
	if err != nil {
		t.Fatalf("load map: %v", err)
	}
	return m
}

func TestProvincesFromMap(t *testing.T) {
	m := loadWorld(t)
	c := NewCampaign(1)
	c.initProvinces(m)
	if len(c.Provinces) != 16 {
		names := []string{}
		for _, p := range c.Provinces {
			names = append(names, p.Name)
		}
		t.Fatalf("want 16 voivodeships, got %d: %v", len(c.Provinces), names)
	}
	if pop := c.totalPopulation(); pop < 26 || pop > 28 {
		t.Errorf("population %.1f, want ≈27", pop)
	}
	coastal := 0
	for _, p := range c.Provinces {
		if p.Coastal {
			coastal++
			if p.Name != "Pomeranian Voivodeship" {
				t.Errorf("unexpected coastal province %s", p.Name)
			}
		}
	}
	if coastal != 1 {
		t.Errorf("want exactly one coastal province (the corridor), got %d", coastal)
	}
	// Key cities must lie in the right hands.
	for name, owner := range map[string]string{"Warsaw": "POL", "Wilno": "POL", "Lwów": "POL", "Danzig": "DAN",
		"Königsberg": "GER", "Breslau": "GER", "Kaunas": "LTU", "Minsk": "SOV", "Kishinev": "ROU", "Czernowitz": "ROU"} {
		found := false
		for _, city := range m.Cities {
			if city.Name == name {
				found = true
				if city.Owner != owner {
					t.Errorf("%s owned by %s, want %s", name, city.Owner, owner)
				}
			}
		}
		if !found {
			t.Errorf("city %s missing", name)
		}
	}
}

func TestProjectCompletes(t *testing.T) {
	c := NewCampaign(1)
	c.initProvinces(loadWorld(t))
	var silesia *Province
	for _, p := range c.Provinces {
		if p.Name == "Silesian Voivodeship" {
			silesia = p
		}
	}
	if err := c.StartProject(silesia.Region, "port"); err == nil {
		t.Errorf("Silesia has no coast; port must be refused")
	}
	if err := c.StartProject(silesia.Region, "fort"); err != nil {
		t.Fatal(err)
	}
	if err := c.StartProject(silesia.Region, "fort"); err == nil {
		t.Errorf("duplicate project should be refused")
	}
	play(t, c, 18, nil)
	if silesia.Fortification != 1 || len(c.Projects) != 0 {
		t.Fatalf("fortification %d, projects %d", silesia.Fortification, len(c.Projects))
	}
}
