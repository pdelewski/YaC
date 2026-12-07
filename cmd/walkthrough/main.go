// Command walkthrough records the guided campaign played in the walkthrough.
//
//	go run ./cmd/walkthrough [-story story.txt]
package main

import (
	"flag"
	"io"
	"log"
	"os"

	"civilization/internal/campaign"
	"civilization/internal/worldmap"
)

func main() {
	mapPath := flag.String("map", "web/campaign/data/world.json", "world map")
	out := flag.String("out", "web/campaign/data/walkthrough", "output directory")
	storyPath := flag.String("story", "", "write the game log here")
	flag.Parse()
	m, err := worldmap.Load(*mapPath)
	if err != nil {
		log.Fatal(err)
	}
	var story io.Writer = io.Discard
	if *storyPath != "" {
		f, err := os.Create(*storyPath)
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		story = f
	}
	if err := campaign.RecordWalkthrough(m, *out, story); err != nil {
		log.Fatal(err)
	}
}
