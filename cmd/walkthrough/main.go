// Command walkthrough plays the campaign recorded in the game's walkthrough
// and prints its log and steps, to check the recording after rule changes.
// (The server records the walkthrough itself on first use.)
//
//	go run ./cmd/walkthrough [-plan careful|nuclear|barbarossa] [-steps]
package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"civilization/internal/campaign"
	"civilization/internal/worldmap"
)

func main() {
	mapPath := flag.String("map", "web/campaign/data/world.json", "world map")
	steps := flag.Bool("steps", false, "list the steps instead of the game log")
	plan := flag.String("plan", "careful", "the walkthrough: careful, nuclear or barbarossa")
	flag.Parse()
	m, err := worldmap.Load(*mapPath)
	if err != nil {
		log.Fatal(err)
	}
	story := os.Stdout
	if *steps {
		story = nil
	}
	var rec *campaign.WalkRecording
	if story != nil {
		rec, err = campaign.RecordWalkthrough(m, *plan, story)
	} else {
		rec, err = campaign.RecordWalkthrough(m, *plan, discard{})
	}
	if err != nil {
		log.Fatal(err)
	}
	if *steps {
		for _, s := range rec.Steps {
			if s.Kind == "highlight" {
				fmt.Printf("%3d  %-9s turn %3d  %s\n", s.N, s.Date, s.Turn, s.Title)
			}
		}
		fmt.Printf("%d steps, %d turns\n", len(rec.Steps), rec.Turns)
	}
}

type discard struct{}

func (discard) Write(p []byte) (int, error) { return len(p), nil }
