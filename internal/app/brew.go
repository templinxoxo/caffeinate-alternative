package app

import (
	"math"
	"slices"
	"time"

	"github.com/templinxoxo/caffeinate-alternative/internal/judging"
)

// These come from "Pouring the V60" in docs/coffee-rules.md.
var flowDial = dial{lowest: 2, highest: 10, step: 1, start: 5}

const drawdownTime = 30 * time.Second

// phase is a step of brewing on the V60, in order.
type phase int

const (
	readyToPour phase = iota
	pouringBloom
	blooming
	pouringRest
	drawingDown
	drawdownFinished
	readyToDecant
	readyToServe
	phaseCount
)

func (phase phase) pouring() bool {
	return phase == pouringBloom || phase == pouringRest
}

// waitingForWater is true when a new pour can follow an earlier one.
func (phase phase) waitingForWater() bool {
	return phase == blooming || phase == drawingDown || phase == drawdownFinished
}

// brew is one V60 on the scale. Its methods take the time on the brew clock,
// which starts with the first pour.
type brew struct {
	recipe judging.Recipe
	flow   float64 // grams per second

	// pours has the water and end of a pour once it stops.
	pours   []judging.Pour
	flowing bool

	// waterBefore was on the scale at measuredAt, when the flow last changed.
	waterBefore float64
	measuredAt  time.Duration

	dripperOff bool
	decanted   bool
}

func newBrew(recipe judging.Recipe) brew {
	return brew{recipe: recipe, flow: flowDial.start}
}

func (brew brew) phase(clock time.Duration) phase {
	switch {
	case len(brew.pours) == 0:
		return readyToPour
	case brew.flowing && len(brew.pours) == 1:
		return pouringBloom
	case brew.flowing:
		return pouringRest
	case brew.decanted:
		return readyToServe
	case brew.dripperOff:
		return readyToDecant
	case len(brew.pours) == 1:
		return blooming
	case brew.drawnDown(clock):
		return drawdownFinished
	}
	return drawingDown
}

// drawnDown is true once the water of the last pour has run through.
func (brew brew) drawnDown(clock time.Duration) bool {
	return len(brew.pours) > 0 && !brew.flowing && clock >= brew.lastPour().End+drawdownTime
}

func (brew brew) startPour(clock time.Duration) brew {
	brew.pours = append(slices.Clone(brew.pours), judging.Pour{Start: clockReading(clock)})
	brew.flowing = true
	brew.measuredAt = clock
	return brew
}

// stopPour records the pour in whole grams and whole seconds. A pour too small
// to show on the scale does not count.
func (brew brew) stopPour(clock time.Duration) brew {
	waterInEarlierPours := 0.0
	for _, pour := range brew.pours {
		waterInEarlierPours += pour.Water
	}
	stoppedPour := judging.Pour{
		Water: brew.scaleReading(clock) - waterInEarlierPours,
		Start: brew.lastPour().Start,
		End:   clockReading(clock),
	}
	brew.pours = slices.Clone(brew.pours[:len(brew.pours)-1])
	if stoppedPour.Water > 0 {
		brew.pours = append(brew.pours, stoppedPour)
	}
	brew.waterBefore, brew.measuredAt = brew.water(clock), clock
	brew.flowing = false
	return brew
}

func (brew brew) changeFlow(steps int, clock time.Duration) brew {
	brew.waterBefore, brew.measuredAt = brew.water(clock), clock
	brew.flow = flowDial.turn(brew.flow, steps)
	return brew
}

func (brew brew) lastPour() judging.Pour {
	return brew.pours[len(brew.pours)-1]
}

// water is the grams poured so far.
func (brew brew) water(clock time.Duration) float64 {
	if !brew.flowing {
		return brew.waterBefore
	}
	return brew.waterBefore + brew.flow*(clock-brew.measuredAt).Seconds()
}

// scaleReading is the water in whole grams.
func (brew brew) scaleReading(clock time.Duration) float64 {
	return math.Round(brew.water(clock))
}

// clockReading is the time in whole seconds.
func clockReading(clock time.Duration) time.Duration {
	return clock.Truncate(time.Second)
}
