package worldmap

import "math"

// Finer provinces carved out of a region of the 1921 map. Each parent keeps
// its name and its index (saves and recorded games refer to it); the new
// provinces are appended after every older region, so the numbering of the
// map only grows. A tile of the parent goes to whichever is nearest: the
// parent's anchor or one of its children.
type refinement struct {
	anchor   [2]float64 // the parent's own centre (lon, lat)
	children []seed
}

type seed struct {
	Name     string
	Lon, Lat float64
}

// refinements by "OWNER:Parent".
var refinements = map[string]refinement{
	// The home islands: Kantō and Kansai keep the name Japan.
	"JPN:Japan": {[2]float64{137.0, 35.6}, []seed{{"Western Japan", 131.2, 33.2}, {"Hokkaido", 142.8, 43.4}}},
	// China, for a war fought province by province.
	"CHN:North China": {[2]float64{116.0, 38.0}, []seed{{"Shandong", 118.3, 36.3}, {"Shanxi", 112.3, 37.6}}},
	"CHN:Yangtze":     {[2]float64{114.0, 30.5}, []seed{{"Lower Yangtze", 119.8, 31.2}, {"Hunan", 111.8, 27.4}}},
	"CHN:South China": {[2]float64{112.0, 24.0}, []seed{{"Fujian", 118.2, 26.0}, {"Guangxi", 108.4, 23.6}}},
	"CHN:Sichuan":     {[2]float64{104.0, 30.0}, []seed{{"Yunnan", 101.6, 24.6}}},
	"CHN:Manchuria":   {[2]float64{126.0, 45.0}, []seed{{"Northern Manchuria", 126.5, 49.5}}},
	// The Indies: Java keeps the colony's name; the oil is in Sumatra and Borneo.
	"NLD:Dutch East Indies": {[2]float64{110.0, -7.3}, []seed{{"Sumatra", 101.5, -0.5}, {"Borneo", 114.2, 0.2},
		{"Celebes", 121.0, -2.0}, {"Dutch New Guinea", 138.0, -4.5}}},
	"USA:Philippines":   {[2]float64{121.0, 15.5}, []seed{{"Mindanao", 124.8, 8.0}}},
	"GBR:Malaya":        {[2]float64{102.0, 4.0}, []seed{{"British Borneo", 115.5, 4.5}}},
	"USA:Pacific Coast": {[2]float64{-121.0, 40.0}, []seed{{"Hawaii", -157.0, 20.5}}},
}

// refineName: the province a tile of region owner:name at lon, lat belongs to.
func refineName(owner, name string, lon, lat float64) string {
	rf, ok := refinements[owner+":"+name]
	if !ok {
		return name
	}
	dist := func(sLon, sLat float64) float64 {
		dx := (sLon - lon) * math.Cos(lat*math.Pi/180)
		dy := sLat - lat
		return dx*dx + dy*dy
	}
	best, bestD := name, dist(rf.anchor[0], rf.anchor[1])
	for _, s := range rf.children {
		if d := dist(s.Lon, s.Lat); d < bestD {
			best, bestD = s.Name, d
		}
	}
	return best
}

// parentOf: the parent region's name of a refined province, if any.
func parentOf(owner, name string) string {
	for key, rf := range refinements {
		for _, s := range rf.children {
			if s.Name == name && key[:len(owner)+1] == owner+":" {
				return key[len(owner)+1:]
			}
		}
	}
	return ""
}
