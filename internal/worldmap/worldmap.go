// Package worldmap holds the real-geography world map used by the Poland 1921
// campaign: a tile grid (equirectangular, 0.4° × 0.25° per tile, roughly
// 27 km square at Polish latitudes) with terrain, 1921 political owners,
// regions (provinces), rivers and cities.
//
// The map is generated offline by cmd/mapbuild from public-domain sources
// (Natural Earth, NOAA ETOPO1) plus hand-drawn 1921 borders, and stored as
// web/campaign/data/world.json, which both the server and the browser load.
package worldmap

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
)

// Terrain types. The order is part of the file format.
const (
	Ocean uint8 = iota
	Lake
	Grassland
	Plains
	Desert
	Hills
	Mountains
	Forest
	Tundra
	Ice
	Jungle
	Marsh
)

// TerrainNames lists terrain names by type.
var TerrainNames = []string{"Ocean", "Lake", "Grassland", "Plains", "Desert", "Hills",
	"Mountains", "Forest", "Tundra", "Ice", "Jungle", "Marsh"}

// Owner is a 1921 political entity.
type Owner struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

// Region is a province: a part of one owner's territory.
type Region struct {
	Name    string  `json:"name"`
	Owner   string  `json:"owner"`
	X       float64 `json:"x"` // label position, tile coordinates
	Y       float64 `json:"y"`
	Tiles   int     `json:"tiles"`
	Coastal bool    `json:"coastal"`
	Parent  int     `json:"parent,omitempty"` // a finer province carved out of this region
}

// River is a polyline in tile coordinates.
type River struct {
	Name  string    `json:"n,omitempty"`
	Width int       `json:"w"` // 1 (small) .. 4 (great river)
	Path  []float64 `json:"p"` // x0,y0,x1,y1,...
}

// City is a settlement shown on the map.
type City struct {
	Name    string  `json:"n"`
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	Pop     float64 `json:"pop"` // millions, about 1921
	Capital bool    `json:"cap,omitempty"`
	Owner   string  `json:"o"`
	Region  int     `json:"r"`
}

// Map is the decoded world map.
type Map struct {
	Width  int     `json:"width"`
	Height int     `json:"height"`
	Lon0   float64 `json:"lon0"` // longitude of the left edge
	Lat0   float64 `json:"lat0"` // latitude of the top edge
	DLon   float64 `json:"dlon"`
	DLat   float64 `json:"dlat"`

	Terrains []string `json:"terrains"`
	Owners   []Owner  `json:"owners"`
	Regions  []Region `json:"regions"`
	Rivers   []River  `json:"rivers"`
	Cities   []City   `json:"cities"`

	// Per-tile layers, row-major, run-length encoded in the file.
	Terrain  []uint8  `json:"-"`
	Owner    []uint8  `json:"-"` // index into Owners (0 = none)
	Region   []uint16 `json:"-"` // index into Regions (0 = none)
	RiverMap []uint8  `json:"-"` // 1 if a river crosses the tile

	TerrainRLE string `json:"terrain"`
	OwnerRLE   string `json:"owner"`
	RegionRLE  string `json:"region"`
	RiverRLE   string `json:"river"`
}

// TileAt returns tile coordinates for a longitude/latitude.
func (m *Map) TileAt(lon, lat float64) (int, int) {
	return int((lon - m.Lon0) / m.DLon), int((m.Lat0 - lat) / m.DLat)
}

// TileXY converts longitude/latitude to fractional tile coordinates.
func (m *Map) TileXY(lon, lat float64) (float64, float64) {
	return (lon - m.Lon0) / m.DLon, (m.Lat0 - lat) / m.DLat
}

// Index returns the array index of a tile, or -1 if out of bounds.
func (m *Map) Index(x, y int) int {
	if x < 0 || y < 0 || x >= m.Width || y >= m.Height {
		return -1
	}
	return y*m.Width + x
}

// OwnerID returns the owner of a tile.
func (m *Map) OwnerID(x, y int) string {
	i := m.Index(x, y)
	if i < 0 || m.Owner[i] == 0 {
		return ""
	}
	return m.Owners[m.Owner[i]].ID
}

// Load reads a map file.
func Load(path string) (*Map, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	m := &Map{}
	if err := json.Unmarshal(data, m); err != nil {
		return nil, err
	}
	n := m.Width * m.Height
	if m.Terrain, err = decodeRLE8(m.TerrainRLE, n); err != nil {
		return nil, fmt.Errorf("terrain: %w", err)
	}
	if m.Owner, err = decodeRLE8(m.OwnerRLE, n); err != nil {
		return nil, fmt.Errorf("owner: %w", err)
	}
	if m.Region, err = decodeRLE16(m.RegionRLE, n); err != nil {
		return nil, fmt.Errorf("region: %w", err)
	}
	if m.RiverMap, err = decodeRLE8(m.RiverRLE, n); err != nil {
		return nil, fmt.Errorf("river: %w", err)
	}
	return m, nil
}

// Save encodes the layers and writes the map file.
func (m *Map) Save(path string) error {
	m.TerrainRLE = encodeRLE8(m.Terrain)
	m.OwnerRLE = encodeRLE8(m.Owner)
	m.RegionRLE = encodeRLE16(m.Region)
	m.RiverRLE = encodeRLE8(m.RiverMap)
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// RLE format: base64 of (value, run) pairs; 8-bit layers use 1 byte for the
// value, 16-bit layers 2 bytes (little endian); run is 1..255.

func encodeRLE8(v []uint8) string {
	out := make([]byte, 0, len(v)/8)
	for i := 0; i < len(v); {
		j := i
		for j < len(v) && v[j] == v[i] && j-i < 255 {
			j++
		}
		out = append(out, v[i], byte(j-i))
		i = j
	}
	return base64.StdEncoding.EncodeToString(out)
}

func decodeRLE8(s string, n int) ([]uint8, error) {
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, err
	}
	out := make([]uint8, 0, n)
	for i := 0; i+1 < len(b); i += 2 {
		for k := 0; k < int(b[i+1]); k++ {
			out = append(out, b[i])
		}
	}
	if len(out) != n {
		return nil, fmt.Errorf("decoded %d tiles, want %d", len(out), n)
	}
	return out, nil
}

func encodeRLE16(v []uint16) string {
	out := make([]byte, 0, len(v)/4)
	for i := 0; i < len(v); {
		j := i
		for j < len(v) && v[j] == v[i] && j-i < 255 {
			j++
		}
		out = append(out, byte(v[i]), byte(v[i]>>8), byte(j-i))
		i = j
	}
	return base64.StdEncoding.EncodeToString(out)
}

func decodeRLE16(s string, n int) ([]uint16, error) {
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, err
	}
	out := make([]uint16, 0, n)
	for i := 0; i+2 < len(b); i += 3 {
		val := uint16(b[i]) | uint16(b[i+1])<<8
		for k := 0; k < int(b[i+2]); k++ {
			out = append(out, val)
		}
	}
	if len(out) != n {
		return nil, fmt.Errorf("decoded %d tiles, want %d", len(out), n)
	}
	return out, nil
}
