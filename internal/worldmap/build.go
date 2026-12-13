package worldmap

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Grid parameters of the generated map.
const (
	gridW    = 900
	gridH    = 540
	gridLon0 = -180.0
	gridLat0 = 75.0
	gridDLon = 0.4
	gridDLat = 0.25
)

// homeA3 restricts province seeds to an owner's home territory, so that
// colonies are not assigned to provinces of the mother country.
var homeA3 = map[string][]string{
	"POL": {"POL", "UKR", "BLR", "LTU", "CZE", "SVK", "LVA", "DEU"},
	"GER": {"DEU", "POL", "RUS", "LTU"},
	"SOV": {"RUS", "BLR", "UKR", "GEO", "ARM", "AZE", "KAZ", "UZB", "TKM", "KGZ", "TJK"},
	"FRA": {"FRA", "MCO"},
	"GBR": {"GBR", "IRL"},
	"ITA": {"ITA", "SVN", "HRV", "SMR", "VAT"},
	"CZE": {"CZE", "SVK"},
	"ROU": {"ROU", "MDA", "UKR", "BGR"},
	"USA": {"USA"},
	"CAN": {"CAN"},
	"CHN": {"CHN"},
	"BRA": {"BRA"},
	"AUS": {"AUS", "PNG"},
}

type geoFeature struct {
	Properties map[string]interface{} `json:"properties"`
	Geometry   struct {
		Type        string          `json:"type"`
		Coordinates json.RawMessage `json:"coordinates"`
	} `json:"geometry"`
}

func readFeatures(path string) ([]geoFeature, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var fc struct {
		Features []geoFeature `json:"features"`
	}
	if err := json.Unmarshal(data, &fc); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return fc.Features, nil
}

// polygons returns the polygons (each a list of rings) of a feature.
func (f *geoFeature) polygons() [][][][2]float64 {
	switch f.Geometry.Type {
	case "Polygon":
		var p [][][2]float64
		if json.Unmarshal(f.Geometry.Coordinates, &p) == nil {
			return [][][][2]float64{p}
		}
	case "MultiPolygon":
		var mp [][][][2]float64
		if json.Unmarshal(f.Geometry.Coordinates, &mp) == nil {
			return mp
		}
	}
	return nil
}

func (f *geoFeature) lines() [][][2]float64 {
	switch f.Geometry.Type {
	case "LineString":
		var l [][2]float64
		if json.Unmarshal(f.Geometry.Coordinates, &l) == nil {
			return [][][2]float64{l}
		}
	case "MultiLineString":
		var ml [][][2]float64
		if json.Unmarshal(f.Geometry.Coordinates, &ml) == nil {
			return ml
		}
	}
	return nil
}

func (f *geoFeature) str(key string) string {
	for _, k := range []string{key, strings.ToLower(key), strings.ToUpper(key)} {
		if v, ok := f.Properties[k].(string); ok {
			return v
		}
	}
	return ""
}

func (f *geoFeature) num(key string) float64 {
	for _, k := range []string{key, strings.ToLower(key), strings.ToUpper(key)} {
		if v, ok := f.Properties[k].(float64); ok {
			return v
		}
	}
	return 99
}

// grid describes a raster over the map's extent.
type grid struct {
	w, h       int
	lon0, lat0 float64
	dlon, dlat float64
}

var coarse = grid{gridW, gridH, gridLon0, gridLat0, gridDLon, gridDLat}

// rasterize calls fn for every tile whose centre lies inside the polygon
// (even-odd rule, so holes are respected).
func rasterize(rings [][][2]float64, fn func(i, j int)) { coarse.rasterize(rings, fn) }

func (g grid) rasterize(rings [][][2]float64, fn func(i, j int)) {
	gridW, gridH, gridLon0, gridLat0, gridDLon, gridDLat := g.w, g.h, g.lon0, g.lat0, g.dlon, g.dlat
	minLat, maxLat := 90.0, -90.0
	for _, r := range rings {
		for _, p := range r {
			minLat = math.Min(minLat, p[1])
			maxLat = math.Max(maxLat, p[1])
		}
	}
	j0 := int(math.Floor((gridLat0-maxLat)/gridDLat - 0.5))
	j1 := int(math.Ceil((gridLat0-minLat)/gridDLat - 0.5))
	if j0 < 0 {
		j0 = 0
	}
	if j1 > gridH-1 {
		j1 = gridH - 1
	}
	xs := make([]float64, 0, 16)
	for j := j0; j <= j1; j++ {
		lat := gridLat0 - (float64(j)+0.5)*gridDLat
		xs = xs[:0]
		for _, r := range rings {
			n := len(r)
			for k := 0; k < n; k++ {
				a, b := r[k], r[(k+1)%n]
				if (a[1] > lat) != (b[1] > lat) {
					xs = append(xs, a[0]+(lat-a[1])/(b[1]-a[1])*(b[0]-a[0]))
				}
			}
		}
		sort.Float64s(xs)
		for k := 0; k+1 < len(xs); k += 2 {
			i0 := int(math.Ceil((xs[k]-gridLon0)/gridDLon - 0.5))
			i1 := int(math.Floor((xs[k+1]-gridLon0)/gridDLon - 0.5))
			if i0 < 0 {
				i0 = 0
			}
			if i1 > gridW-1 {
				i1 = gridW - 1
			}
			for i := i0; i <= i1; i++ {
				fn(i, j)
			}
		}
	}
}

func rasterizeSimple(poly [][2]float64, fn func(i, j int)) { rasterize([][][2]float64{poly}, fn) }

// elevation holds per-tile statistics in metres.
type elevation struct{ mean, max, std []float32 }

func readElevation(path string) (*elevation, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	hdr := map[string]float64{}
	for len(hdr) < 6 && sc.Scan() {
		fields := strings.Fields(sc.Text())
		v, _ := strconv.ParseFloat(fields[1], 64)
		hdr[strings.ToLower(fields[0])] = v
	}
	ncols, nrows := int(hdr["ncols"]), int(hdr["nrows"])
	cell := hdr["cellsize"]
	top := hdr["yllcenter"] + float64(nrows-1)*cell
	left := hdr["xllcenter"]

	n := gridW * gridH
	sum := make([]float64, n)
	sum2 := make([]float64, n)
	cnt := make([]int, n)
	e := &elevation{make([]float32, n), make([]float32, n), make([]float32, n)}
	for i := range e.max {
		e.max[i] = -1e9
	}
	// Precompute the tile column of each sample column.
	colTile := make([]int, ncols)
	for c := 0; c < ncols; c++ {
		lon := left + float64(c)*cell
		colTile[c] = int(math.Floor((lon - gridLon0) / gridDLon))
	}
	for r := 0; r < nrows && sc.Scan(); r++ {
		lat := top - float64(r)*cell
		j := int(math.Floor((gridLat0 - lat + 1e-9) / gridDLat))
		if j < 0 || j >= gridH {
			continue
		}
		fields := strings.Fields(sc.Text())
		for c, s := range fields {
			if c >= ncols {
				break
			}
			v, err := strconv.ParseFloat(s, 64)
			if err != nil {
				continue
			}
			i := colTile[c]
			if i < 0 || i >= gridW {
				continue
			}
			k := j*gridW + i
			sum[k] += v
			sum2[k] += v * v
			cnt[k]++
			if float32(v) > e.max[k] {
				e.max[k] = float32(v)
			}
		}
	}
	for k := 0; k < n; k++ {
		if cnt[k] == 0 {
			continue
		}
		m := sum[k] / float64(cnt[k])
		e.mean[k] = float32(m)
		e.std[k] = float32(math.Sqrt(math.Max(0, sum2[k]/float64(cnt[k])-m*m)))
	}
	return e, sc.Err()
}

// noise is smooth deterministic value noise in [0,1).
func noise(x, y float64, seed uint32) float64 {
	hash := func(i, j int) float64 {
		h := uint32(i)*374761393 + uint32(j)*668265263 + seed*2246822519
		h = (h ^ (h >> 13)) * 1274126177
		h ^= h >> 16
		return float64(h%10000) / 10000
	}
	x0, y0 := math.Floor(x), math.Floor(y)
	fx, fy := x-x0, y-y0
	fx, fy = fx*fx*(3-2*fx), fy*fy*(3-2*fy)
	i, j := int(x0), int(y0)
	a := hash(i, j) + fx*(hash(i+1, j)-hash(i, j))
	b := hash(i, j+1) + fx*(hash(i+1, j+1)-hash(i, j+1))
	return a + fy*(b-a)
}

func fbm(x, y float64, seed uint32) float64 {
	return 0.65*noise(x/6, y/6, seed) + 0.35*noise(x/2.5, y/2.5, seed+17)
}

// Build generates the map from the source files in srcDir.
func Build(srcDir string) (*Map, error) {
	src := func(name string) string { return filepath.Join(srcDir, name) }
	n := gridW * gridH
	m := &Map{
		Width: gridW, Height: gridH, Lon0: gridLon0, Lat0: gridLat0, DLon: gridDLon, DLat: gridDLat,
		Terrains: TerrainNames, Owners: Owners1921,
		Terrain: make([]uint8, n), Owner: make([]uint8, n), Region: make([]uint16, n), RiverMap: make([]uint8, n),
	}
	ownerIdx := map[string]uint8{}
	for i, o := range Owners1921 {
		ownerIdx[o.ID] = uint8(i)
	}

	// --- Land, lakes ---------------------------------------------------------
	land := make([]bool, n)
	feats, err := readFeatures(src("ne_50m_land.geojson"))
	if err != nil {
		return nil, err
	}
	for _, f := range feats {
		for _, p := range f.polygons() {
			rasterize(p, func(i, j int) { land[j*gridW+i] = true })
		}
	}
	lake := make([]bool, n)
	if feats, err = readFeatures(src("ne_50m_lakes.geojson")); err != nil {
		return nil, err
	}
	for _, f := range feats {
		for _, p := range f.polygons() {
			rasterize(p, func(i, j int) { lake[j*gridW+i] = true })
		}
	}

	// --- Countries → 1921 owners --------------------------------------------
	a3 := make([]string, n)
	if feats, err = readFeatures(src("ne_50m_admin_0_countries.geojson")); err != nil {
		return nil, err
	}
	for _, f := range feats {
		code := f.str("ADM0_A3")
		for _, p := range f.polygons() {
			rasterize(p, func(i, j int) { a3[j*gridW+i] = code })
		}
	}
	regionName := make([]string, n)
	for k := 0; k < n; k++ {
		if land[k] && !lake[k] {
			m.Owner[k] = ownerIdx[countryOwner1921[a3[k]]]
		}
	}
	for _, ov := range overrides1921 {
		ov := ov
		rasterizeSimple(ov.poly, func(i, j int) {
			k := j*gridW + i
			if land[k] && !lake[k] {
				m.Owner[k] = ownerIdx[ov.owner]
				regionName[k] = ov.name
			}
		})
	}

	// --- Terrain -------------------------------------------------------------
	elev, err := readElevation(src("etopo.asc"))
	if err != nil {
		return nil, err
	}
	desert := make([]bool, n)
	tundra := make([]bool, n)
	ice := make([]bool, n)
	marsh := make([]bool, n)
	arid := make([]bool, n)
	if feats, err = readFeatures(src("ne_50m_geography_regions_polys.geojson")); err != nil {
		return nil, err
	}
	for _, f := range feats {
		cls, name := f.str("FEATURECLA"), f.str("NAME")
		var target []bool
		switch {
		case cls == "Desert" && name != "PUNJAB" && name != "CAATINGAS":
			target = desert
		case cls == "Tundra":
			target = tundra
		default:
			continue
		}
		for _, p := range f.polygons() {
			rasterize(p, func(i, j int) { target[j*gridW+i] = true })
		}
	}
	if feats, err = readFeatures(src("ne_50m_glaciated_areas.geojson")); err != nil {
		return nil, err
	}
	for _, f := range feats {
		for _, p := range f.polygons() {
			rasterize(p, func(i, j int) { ice[j*gridW+i] = true })
		}
	}
	for _, p := range marshPolys {
		rasterizeSimple(p, func(i, j int) { marsh[j*gridW+i] = true })
	}
	for _, p := range aridPolys {
		rasterizeSimple(p, func(i, j int) { arid[j*gridW+i] = true })
	}

	// Distance from the ocean (in tiles) as a proxy for continental climate.
	dist := make([]int, n)
	queue := make([]int, 0, n)
	for k := 0; k < n; k++ {
		if !land[k] {
			dist[k] = 0
			queue = append(queue, k)
		} else {
			dist[k] = -1
		}
	}
	for q := 0; q < len(queue); q++ {
		k := queue[q]
		x, y := k%gridW, k/gridW
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			nx, ny := (x+d[0]+gridW)%gridW, y+d[1]
			if ny < 0 || ny >= gridH {
				continue
			}
			nk := ny*gridW + nx
			if dist[nk] < 0 {
				dist[nk] = dist[k] + 1
				queue = append(queue, nk)
			}
		}
	}

	for k := 0; k < n; k++ {
		x, y := float64(k%gridW), float64(k/gridW)
		lat := gridLat0 - (y+0.5)*gridDLat
		alat := math.Abs(lat)
		switch {
		case !land[k]:
			m.Terrain[k] = Ocean
			continue
		case lake[k]:
			m.Terrain[k] = Lake
			continue
		case ice[k]:
			m.Terrain[k] = Ice
			continue
		}
		mean, max, std := float64(elev.mean[k]), float64(elev.max[k]), float64(elev.std[k])
		r := fbm(x, y, 1)
		r2 := fbm(x, y, 7)
		// Climate zones blend into each other instead of following exact parallels.
		alat += (fbm(x, y, 23) - 0.5) * 10
		switch {
		case max > 2300 || mean > 1700 || (std > 450 && mean > 700):
			m.Terrain[k] = Mountains
		case mean > 650 || std > 170 || max > 1300:
			m.Terrain[k] = Hills
		case marsh[k] && r2 < 0.62:
			m.Terrain[k] = Marsh
		case desert[k] || (arid[k] && r2 < 0.8):
			m.Terrain[k] = Desert
		case alat >= 67 || tundra[k] || (alat >= 63 && r < 0.4):
			m.Terrain[k] = Tundra
		case alat >= 55:
			if r < 0.68 {
				m.Terrain[k] = Forest
			} else if r < 0.85 {
				m.Terrain[k] = Grassland
			} else {
				m.Terrain[k] = Plains
			}
		case alat >= 35:
			continental := dist[k] > 30 && lat > 0 && (x > 450 || x < 300) // Eurasian & North American interiors
			switch {
			case continental && alat < 52 && r < 0.75:
				m.Terrain[k] = Plains // steppe, prairie
			case r < 0.36:
				m.Terrain[k] = Forest
			case r < 0.72:
				m.Terrain[k] = Grassland
			default:
				m.Terrain[k] = Plains
			}
		case alat >= 12:
			switch {
			case r < 0.12:
				m.Terrain[k] = Forest
			case r < 0.5:
				m.Terrain[k] = Grassland
			default:
				m.Terrain[k] = Plains
			}
		default:
			switch {
			case mean > 1200:
				m.Terrain[k] = Grassland // East African and Andean highlands
			case r < 0.72:
				m.Terrain[k] = Jungle
			case r < 0.88:
				m.Terrain[k] = Grassland
			default:
				m.Terrain[k] = Plains
			}
		}
	}

	// --- Rivers ----------------------------------------------------------------
	europe := func(lon, lat float64) bool { return lon > -12 && lon < 45 && lat > 34 && lat < 72 }
	addRivers := func(file string, maxRank float64, inEurope bool) error {
		feats, err := readFeatures(src(file))
		if err != nil {
			return err
		}
		for _, f := range feats {
			rank := f.num("scalerank")
			if rank > maxRank || f.str("featurecla") == "Lake Centerline" {
				continue
			}
			width := 1
			switch {
			case rank <= 3:
				width = 4
			case rank <= 5:
				width = 3
			case rank <= 7:
				width = 2
			}
			name := f.str("name_en")
			if name == "" {
				name = f.str("name")
			}
			for _, line := range f.lines() {
				if len(line) < 2 {
					continue
				}
				mid := line[len(line)/2]
				if europe(mid[0], mid[1]) != inEurope {
					continue
				}
				pts := simplify(line, 0.12)
				path := make([]float64, 0, len(pts)*2)
				for _, p := range pts {
					tx, ty := m.TileXY(p[0], p[1])
					path = append(path, math.Round(tx*100)/100, math.Round(ty*100)/100)
				}
				m.Rivers = append(m.Rivers, River{Name: name, Width: width, Path: path})
				markRiver(m, line)
			}
		}
		return nil
	}
	if err := addRivers("ne_10m_rivers_lake_centerlines.geojson", 7, false); err != nil {
		return nil, err
	}
	if err := addRivers("ne_10m_rivers_europe.geojson", 9, true); err != nil {
		return nil, err
	}
	if err := addRivers("ne_10m_rivers_lake_centerlines.geojson", 8, true); err != nil {
		return nil, err
	}

	// --- Regions ---------------------------------------------------------------
	regionIdx := map[string]uint16{}
	var refined []int // tiles of the finer provinces, placed after all others
	m.Regions = []Region{{}} // index 0 = none
	sumX := []float64{0}
	sumY := []float64{0}
	for k := 0; k < n; k++ {
		o := m.Owner[k]
		if o == 0 {
			continue
		}
		owner := Owners1921[o]
		lon := gridLon0 + (float64(k%gridW)+0.5)*gridDLon
		lat := gridLat0 - (float64(k/gridW)+0.5)*gridDLat
		name := regionName[k]
		if name == "" {
			if seeds, ok := regionSeeds[owner.ID]; ok && contains(homeA3[owner.ID], a3[k]) {
				best, bestD := "", math.MaxFloat64
				for _, s := range seeds {
					dx := (s.Lon - lon) * math.Cos(lat*math.Pi/180)
					dy := s.Lat - lat
					if d := dx*dx + dy*dy; d < bestD {
						best, bestD = s.Name, d
					}
				}
				name = best
			} else if cn, ok := colonyNames[a3[k]]; ok {
				name = cn
			} else {
				name = owner.Name
			}
		}
		key := owner.ID + ":" + name
		idx, ok := regionIdx[key]
		if !ok {
			idx = uint16(len(m.Regions))
			regionIdx[key] = idx
			m.Regions = append(m.Regions, Region{Name: name, Owner: owner.ID})
			sumX = append(sumX, 0)
			sumY = append(sumY, 0)
		}
		if refineName(owner.ID, name, lon, lat) != name {
			regionName[k] = name // the parent, for the second pass
			refined = append(refined, k)
			continue
		}
		m.Region[k] = idx
		r := &m.Regions[idx]
		r.Tiles++
		sumX[idx] += float64(k%gridW) + 0.5
		sumY[idx] += float64(k/gridW) + 0.5
	}
	// The finer provinces, numbered after every region of the older map.
	for _, k := range refined {
		owner := Owners1921[m.Owner[k]]
		lon := gridLon0 + (float64(k%gridW)+0.5)*gridDLon
		lat := gridLat0 - (float64(k/gridW)+0.5)*gridDLat
		parent := regionName[k]
		name := refineName(owner.ID, parent, lon, lat)
		key := owner.ID + ":" + name
		idx, ok := regionIdx[key]
		if !ok {
			idx = uint16(len(m.Regions))
			regionIdx[key] = idx
			m.Regions = append(m.Regions, Region{Name: name, Owner: owner.ID, Parent: int(regionIdx[owner.ID+":"+parent])})
			sumX = append(sumX, 0)
			sumY = append(sumY, 0)
		}
		m.Region[k] = idx
		r := &m.Regions[idx]
		r.Tiles++
		sumX[idx] += float64(k%gridW) + 0.5
		sumY[idx] += float64(k/gridW) + 0.5
	}
	// The label point is the centre of the region's main piece (by populated
	// area, as the game weighs it), so that scattered islands or land across
	// the date line do not pull it away.
	weight := func(t int) float64 {
		lon := gridLon0 + (float64(t%gridW)+0.5)*gridDLon
		lat := gridLat0 - (float64(t/gridW)+0.5)*gridDLat
		if lat > 58 || lat < 38 || lon > 55 {
			return 0.04
		}
		return 1
	}
	best := make([]float64, len(m.Regions))
	seen := make([]bool, n)
	for k := 0; k < n; k++ {
		idx := m.Region[k]
		if idx == 0 || seen[k] {
			continue
		}
		var sx, sy, wsum float64
		count := 0
		stack := []int{k}
		seen[k] = true
		for len(stack) > 0 {
			t := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			count++
			wsum += weight(t)
			sx += float64(t%gridW) + 0.5
			sy += float64(t/gridW) + 0.5
			x, y := t%gridW, t/gridW
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				if i := m.Index(x+d[0], y+d[1]); i >= 0 && !seen[i] && m.Region[i] == idx {
					seen[i] = true
					stack = append(stack, i)
				}
			}
		}
		if wsum > best[idx] {
			best[idx] = wsum
			sumX[idx], sumY[idx] = sx/float64(count), sy/float64(count)
		}
	}
	for i := 1; i < len(m.Regions); i++ {
		r := &m.Regions[i]
		r.X = math.Round(sumX[i]*10) / 10
		r.Y = math.Round(sumY[i]*10) / 10
	}
	for k := 0; k < n; k++ {
		if m.Region[k] == 0 {
			continue
		}
		x, y := k%gridW, k/gridW
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			if i := m.Index(x+d[0], y+d[1]); i >= 0 && m.Terrain[i] == Ocean {
				m.Regions[m.Region[k]].Coastal = true
			}
		}
	}

	// --- Cities ----------------------------------------------------------------
	for _, c := range cities1921 {
		tx, ty := m.TileXY(c.Lon, c.Lat)
		x, y := int(tx), int(ty)
		k := m.Index(x, y)
		if k < 0 {
			continue
		}
		if m.Owner[k] == 0 { // coastal city rounded into the sea: use a land neighbour
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, -1}, {1, -1}, {-1, 1}} {
				if i := m.Index(x+d[0], y+d[1]); i >= 0 && m.Owner[i] != 0 {
					k = i
					break
				}
			}
		}
		m.Cities = append(m.Cities, City{
			Name: c.Name, X: math.Round(tx*100) / 100, Y: math.Round(ty*100) / 100, Pop: c.Pop, Capital: c.Capital,
			Owner: Owners1921[m.Owner[k]].ID, Region: int(m.Region[k]),
		})
	}
	return m, nil
}

func markRiver(m *Map, line [][2]float64) {
	for k := 0; k+1 < len(line); k++ {
		a, b := line[k], line[k+1]
		ax, ay := m.TileXY(a[0], a[1])
		bx, by := m.TileXY(b[0], b[1])
		steps := int(math.Ceil(math.Hypot(bx-ax, by-ay)*2)) + 1
		for s := 0; s <= steps; s++ {
			t := float64(s) / float64(steps)
			if i := m.Index(int(ax+t*(bx-ax)), int(ay+t*(by-ay))); i >= 0 && m.Terrain[i] != Ocean {
				m.RiverMap[i] = 1
			}
		}
	}
}

// simplify reduces a polyline with the Douglas–Peucker algorithm (tolerance in degrees).
func simplify(pts [][2]float64, tol float64) [][2]float64 {
	if len(pts) <= 2 {
		return pts
	}
	maxD, idx := 0.0, 0
	a, b := pts[0], pts[len(pts)-1]
	for i := 1; i < len(pts)-1; i++ {
		if d := segDist(pts[i], a, b); d > maxD {
			maxD, idx = d, i
		}
	}
	if maxD <= tol {
		return [][2]float64{a, b}
	}
	left := simplify(pts[:idx+1], tol)
	right := simplify(pts[idx:], tol)
	return append(left[:len(left)-1], right...)
}

func segDist(p, a, b [2]float64) float64 {
	dx, dy := b[0]-a[0], b[1]-a[1]
	l2 := dx*dx + dy*dy
	if l2 == 0 {
		return math.Hypot(p[0]-a[0], p[1]-a[1])
	}
	t := math.Max(0, math.Min(1, ((p[0]-a[0])*dx+(p[1]-a[1])*dy)/l2))
	return math.Hypot(p[0]-a[0]-t*dx, p[1]-a[1]-t*dy)
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
