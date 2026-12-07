// Command mappreview renders world.json to a PNG for checking the generated map.
package main

import (
	"civilization/internal/worldmap"
	"flag"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"
	"strconv"
)

func main() {
	in := flag.String("in", "web/campaign/data/world.json", "map file")
	out := flag.String("out", "preview.png", "output PNG")
	x0 := flag.Int("x0", 0, "left tile")
	y0 := flag.Int("y0", 0, "top tile")
	w := flag.Int("w", 900, "width in tiles")
	h := flag.Int("h", 540, "height in tiles")
	scale := flag.Int("scale", 2, "pixels per tile")
	political := flag.Bool("political", false, "colour by owner")
	flag.Parse()
	m, err := worldmap.Load(*in)
	if err != nil {
		log.Fatal(err)
	}
	pal := []color.RGBA{{40, 70, 120, 255}, {60, 100, 150, 255}, {110, 160, 70, 255}, {170, 170, 90, 255},
		{220, 200, 130, 255}, {140, 120, 80, 255}, {110, 100, 100, 255}, {40, 100, 45, 255},
		{150, 160, 150, 255}, {240, 245, 250, 255}, {20, 80, 30, 255}, {80, 110, 90, 255}}
	img := image.NewRGBA(image.Rect(0, 0, *w**scale, *h**scale))
	for y := 0; y < *h; y++ {
		for x := 0; x < *w; x++ {
			k := m.Index(*x0+x, *y0+y)
			if k < 0 {
				continue
			}
			c := pal[m.Terrain[k]]
			if *political && m.Owner[k] != 0 {
				hex := m.Owners[m.Owner[k]].Color
				r, _ := strconv.ParseUint(hex[1:3], 16, 8)
				g, _ := strconv.ParseUint(hex[3:5], 16, 8)
				b, _ := strconv.ParseUint(hex[5:7], 16, 8)
				c = color.RGBA{uint8((uint32(c.R) + 2*uint32(r)) / 3), uint8((uint32(c.G) + 2*uint32(g)) / 3), uint8((uint32(c.B) + 2*uint32(b)) / 3), 255}
			}
			if m.RiverMap[k] == 1 && m.Terrain[k] != worldmap.Lake {
				c = color.RGBA{70, 130, 200, 255}
			}
			// borders between regions (dark) and owners (black)
			if r := m.Index(*x0+x+1, *y0+y); r >= 0 && m.Region[r] != m.Region[k] && m.Owner[k] != 0 {
				if m.Owner[r] != m.Owner[k] {
					c = color.RGBA{0, 0, 0, 255}
				} else {
					c = color.RGBA{c.R / 2, c.G / 2, c.B / 2, 255}
				}
			}
			if d := m.Index(*x0+x, *y0+y+1); d >= 0 && m.Region[d] != m.Region[k] && m.Owner[k] != 0 {
				if m.Owner[d] != m.Owner[k] {
					c = color.RGBA{0, 0, 0, 255}
				} else {
					c = color.RGBA{c.R / 2, c.G / 2, c.B / 2, 255}
				}
			}
			for dy := 0; dy < *scale; dy++ {
				for dx := 0; dx < *scale; dx++ {
					img.Set(x**scale+dx, y**scale+dy, c)
				}
			}
		}
	}
	for _, c := range m.Cities {
		cx, cy := int((c.X-float64(*x0))*float64(*scale)), int((c.Y-float64(*y0))*float64(*scale))
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				img.Set(cx+dx, cy+dy, color.RGBA{255, 255, 255, 255})
			}
		}
	}
	f, err := os.Create(*out)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	png.Encode(f, img)
}
