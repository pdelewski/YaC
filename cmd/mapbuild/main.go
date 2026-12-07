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
	flag.Parse()

	m, err := worldmap.Build(*src)
	if err != nil {
		log.Fatal(err)
	}
	if err := m.Save(*out); err != nil {
		log.Fatal(err)
	}
	st, _ := os.Stat(*out)
	log.Printf("wrote %s: %dx%d tiles, %d regions, %d rivers, %d cities, %d KB",
		*out, m.Width, m.Height, len(m.Regions)-1, len(m.Rivers), len(m.Cities), st.Size()/1024)
}
