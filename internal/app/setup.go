package app

import (
	"slices"

	"github.com/templinxoxo/caffeinate-alternative/internal/catalog"
	"github.com/templinxoxo/caffeinate-alternative/internal/judging"
)

// dial is a number the user turns up and down.
type dial struct {
	lowest, highest, step, start float64
}

// These come from the Setup table in docs/coffee-rules.md.
var (
	temperatureDial = dial{lowest: 60, highest: 100, step: 0.5, start: 100}
	doseDial        = dial{lowest: 10, highest: 40, step: 1, start: 18}
	waterDial       = dial{lowest: 100, highest: 800, step: 10, start: 300}
)

// turn moves a setting by steps and stops at the ends of the dial.
func (dial dial) turn(setting float64, steps int) float64 {
	return min(max(setting+float64(steps)*dial.step, dial.lowest), dial.highest)
}

// choice is one line of setup.
type choice int

const (
	chooseBean choice = iota
	chooseGrinder
	chooseGrind
	chooseTemperature
	chooseDose
	chooseWater
	choiceCount
)

// setup is the recipe being chosen. Every grinder keeps its own grind setting.
type setup struct {
	menu     catalog.Catalog
	selected choice

	bean             int
	grinder          int
	grinds           []catalog.Clicks
	waterTemperature float64
	dose             float64
	water            float64
}

func newSetup(menu catalog.Catalog) setup {
	var grinds []catalog.Clicks
	for _, grinder := range menu.Grinders {
		grinds = append(grinds, grinder.Minimum)
	}
	return setup{
		menu:             menu,
		grinds:           grinds,
		waterTemperature: temperatureDial.start,
		dose:             doseDial.start,
		water:            waterDial.start,
	}
}

func (setup setup) recipe() judging.Recipe {
	return judging.Recipe{
		Bean:             setup.menu.Beans[setup.bean],
		Brewer:           setup.menu.Brewers[0],
		Grinder:          setup.menu.Grinders[setup.grinder],
		Grind:            setup.grinds[setup.grinder],
		WaterTemperature: setup.waterTemperature,
		Dose:             setup.dose,
		Water:            setup.water,
	}
}

// moveSelection goes around from the last choice to the first.
func (setup setup) moveSelection(lines int) setup {
	setup.selected = choice(wrap(int(setup.selected)+lines, int(choiceCount)))
	return setup
}

// changeSelected moves the selected choice by steps. Coffees and grinders go around,
// and numbers stop at their limits.
func (setup setup) changeSelected(steps int) setup {
	switch setup.selected {
	case chooseBean:
		setup.bean = wrap(setup.bean+steps, len(setup.menu.Beans))
	case chooseGrinder:
		setup.grinder = wrap(setup.grinder+steps, len(setup.menu.Grinders))
	case chooseGrind:
		grinder := setup.menu.Grinders[setup.grinder]
		setup.grinds = slices.Clone(setup.grinds)
		setup.grinds[setup.grinder] = min(max(setup.grinds[setup.grinder]+catalog.Clicks(steps), grinder.Minimum), grinder.Maximum)
	case chooseTemperature:
		setup.waterTemperature = temperatureDial.turn(setup.waterTemperature, steps)
	case chooseDose:
		setup.dose = doseDial.turn(setup.dose, steps)
	case chooseWater:
		setup.water = waterDial.turn(setup.water, steps)
	}
	return setup
}

func wrap(position, count int) int {
	return (position + count) % count
}
