package worldmap

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
)

// Detail is a finer raster of the same world used only for display:
// coastlines, national and provincial borders. The game itself runs on the
// coarse grid; region indices are shared with it.
type Detail struct {
	Factor    int      `json:"factor"` // detail cells per tile, along each axis
	Width     int      `json:"width"`
	Height    int      `json:"height"`
	Region    []uint16 `json:"-"` // 0 = water, DetailLand = land outside any region
	RegionRLE string   `json:"region"`
}

// DetailLand marks land that belongs to no region.
const DetailLand = 0xFFFF

// BuildDetail rasterises the source data at factor× the resolution of m.
func BuildDetail(srcDir string, m *Map, factor int) (*Detail, error) {
	src := func(name string) string { return filepath.Join(srcDir, name) }
	g := grid{gridW * factor, gridH * factor, gridLon0, gridLat0, gridDLon / float64(factor), gridDLat / float64(factor)}
	n := g.w * g.h
	land := make([]bool, n)
	feats, err := readFeatures(src("ne_50m_land.geojson"))
	if err != nil {
		return nil, err
	}
	for _, f := range feats {
		for _, p := range f.polygons() {
			g.rasterize(p, func(i, j int) { land[j*g.w+i] = true })
		}
	}
	if feats, err = readFeatures(src("ne_50m_lakes.geojson")); err != nil {
		return nil, err
	}
	for _, f := range feats {
		for _, p := range f.polygons() {
			g.rasterize(p, func(i, j int) { land[j*g.w+i] = false })
		}
	}

	// Countries (as small indices to save memory).
	codes := []string{""}
	codeIdx := map[string]uint16{"": 0}
	a3 := make([]uint16, n)
	if feats, err = readFeatures(src("ne_50m_admin_0_countries.geojson")); err != nil {
		return nil, err
	}
	for _, f := range feats {
		code := f.str("ADM0_A3")
		ci, ok := codeIdx[code]
		if !ok {
			ci = uint16(len(codes))
			codes = append(codes, code)
			codeIdx[code] = ci
		}
		for _, p := range f.polygons() {
			g.rasterize(p, func(i, j int) { a3[j*g.w+i] = ci })
		}
	}
	ownerOf := make([]uint8, n)
	ownerIdx := map[string]uint8{}
	for i, o := range Owners1921 {
		ownerIdx[o.ID] = uint8(i)
	}
	for k := 0; k < n; k++ {
		if land[k] {
			ownerOf[k] = ownerIdx[countryOwner1921[codes[a3[k]]]]
		}
	}
	overrideName := make([]int16, n) // index+1 into overrides1921
	for oi, ov := range overrides1921 {
		oi, ov := oi, ov
		g.rasterize([][][2]float64{ov.poly}, func(i, j int) {
			k := j*g.w + i
			if land[k] {
				ownerOf[k] = ownerIdx[ov.owner]
				overrideName[k] = int16(oi + 1)
			}
		})
	}

	// Regions: the same rules as the coarse map, at the finer resolution.
	regionIdx := map[string]uint16{}
	for i, r := range m.Regions {
		if i > 0 {
			regionIdx[r.Owner+":"+r.Name] = uint16(i)
		}
	}
	d := &Detail{Factor: factor, Width: g.w, Height: g.h, Region: make([]uint16, n)}
	for k := 0; k < n; k++ {
		if !land[k] {
			continue
		}
		o := ownerOf[k]
		if o == 0 {
			d.Region[k] = DetailLand
			continue
		}
		ow := Owners1921[o]
		x, y := k%g.w, k/g.w
		lon := g.lon0 + (float64(x)+0.5)*g.dlon
		lat := g.lat0 - (float64(y)+0.5)*g.dlat
		var name string
		code := codes[a3[k]]
		if overrideName[k] > 0 {
			name = overrides1921[overrideName[k]-1].name
		}
		if name == "" {
			if seeds, ok := regionSeeds[ow.ID]; ok && contains(homeA3[ow.ID], code) {
				best, bestD := "", math.MaxFloat64
				for _, s := range seeds {
					dx := (s.Lon - lon) * math.Cos(lat*math.Pi/180)
					dy := s.Lat - lat
					if dd := dx*dx + dy*dy; dd < bestD {
						best, bestD = s.Name, dd
					}
				}
				name = best
			} else if cn, ok := colonyNames[code]; ok {
				name = cn
			} else {
				name = ow.Name
			}
		}
		name = refineName(ow.ID, name, lon, lat)
		if r, ok := regionIdx[ow.ID+":"+name]; ok {
			d.Region[k] = r
			continue
		}
		// A sliver the coarse grid did not see: use the coarse region nearby.
		d.Region[k] = DetailLand
		cx, cy := x/factor, y/factor
		for rad := 0; rad <= 2 && d.Region[k] == DetailLand; rad++ {
			for dy := -rad; dy <= rad && d.Region[k] == DetailLand; dy++ {
				for dx := -rad; dx <= rad; dx++ {
					if i := m.Index(cx+dx, cy+dy); i >= 0 && m.Region[i] != 0 && m.Regions[m.Region[i]].Owner == ow.ID {
						d.Region[k] = m.Region[i]
						break
					}
				}
			}
		}
	}
	return d, nil
}

// Save writes the detail layer.
func (d *Detail) Save(path string) error {
	d.RegionRLE = encodeRLE16(d.Region)
	data, err := json.Marshal(d)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
