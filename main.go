// Command caffeinate-alternative keeps a Mac awake for as long as the coffee
// you serve it lasts.
package main

import (
	"flag"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/templinxoxo/caffeinate-alternative/internal/app"
	"github.com/templinxoxo/caffeinate-alternative/internal/caffeinate"
	"github.com/templinxoxo/caffeinate-alternative/internal/catalog"
)

func main() {
	// The default usage text would list the hidden flag.
	flag.Usage = func() {}
	fastForward := flag.Bool("fast-forward", false, "caffeine wears off 60x faster")
	flag.Parse()

	wearOffSpeed := app.NormalSpeed
	if *fastForward {
		wearOffSpeed = app.FastForwardSpeed
	}
	if err := play(wearOffSpeed); err != nil {
		fmt.Fprintln(os.Stderr, "caffeinate-alternative:", err)
		os.Exit(1)
	}
}

func play(wearOffSpeed app.WearOffSpeed) error {
	menu, err := catalog.Load(catalog.BundledFiles)
	if err != nil {
		return err
	}

	keepAwake := &caffeinate.Process{}
	defer keepAwake.Stop()

	_, err = tea.NewProgram(app.New(menu, keepAwake, app.WallClock, wearOffSpeed)).Run()
	return err
}
