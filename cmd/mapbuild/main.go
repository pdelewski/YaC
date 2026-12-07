// Command mapbuild generates web/campaign/data/world.json from the source
// data downloaded by scripts/fetch_mapdata.sh.
package main

import (
	"civilization/internal/worldmap"
	"flag"
	"log"
	"os"
)

func main() {
	src := flag.String("src", "mapdata", "directory with the downloaded source data")
	out := flag.String("out", "web/campaign/data/world.json", "output file")
	detailOut := flag.String("detail", "web/campaign/data/world_detail.json", "display detail layer (empty: skip)")
	factor := flag.Int("factor", 4, "detail cells per tile along each axis")
	flag.Parse()

	m, err := worldmap.Build(*src)
	if err != nil {
		log.Fatal(err)
	}
	if err := m.Save(*out); err != nil {
		log.Fatal(err)
	}
	if *detailOut != "" {
		d, err := worldmap.BuildDetail(*src, m, *factor)
		if err != nil {
			log.Fatal(err)
		}
		if err := d.Save(*detailOut); err != nil {
			log.Fatal(err)
		}
		st, _ := os.Stat(*detailOut)
		log.Printf("wrote %s: %dx%d cells, %d KB", *detailOut, d.Width, d.Height, st.Size()/1024)
	}
	st, _ := os.Stat(*out)
	log.Printf("wrote %s: %dx%d tiles, %d regions, %d rivers, %d cities, %d KB",
		*out, m.Width, m.Height, len(m.Regions)-1, len(m.Rivers), len(m.Cities), st.Size()/1024)
}
