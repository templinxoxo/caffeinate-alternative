// Package judging tastes a brew. The numbers that are the same for every
// brewer live here and come from docs/coffee-rules.md.
package judging

import (
	"math"
	"slices"

	"github.com/templinxoxo/caffeinate-alternative/internal/caffeine"
	"github.com/templinxoxo/caffeinate-alternative/internal/catalog"
)

// Strength is grams of coffee per 100 g of water. Both ends are fine, and
// brewers take points off for every half outside them.
const (
	weakestStrength   = 5.5
	strongestStrength = 7
	halfStrength      = 0.5
)

const (
	perfectScore = 100
	bonusFrom    = 70
	bonusPoints  = 5

	bestNotesFrom  = 90
	vagueNotesFrom = 70
	brownFrom      = 40
)

const (
	brown  = "brown"
	insult = "dishwater. Who hurt you?"
)

// Recipe is everything chosen before brewing.
type Recipe struct {
	Bean             catalog.Bean
	Brewer           catalog.Brewer
	Grinder          catalog.Grinder
	Grind            catalog.Clicks
	WaterTemperature float64 // °C
	Dose             float64 // grams
	Water            float64 // grams
}

// Mistake is what went wrong in a brew.
type Mistake string

const (
	GrindTooFine    Mistake = "grind too fine"
	GrindTooCoarse  Mistake = "grind too coarse"
	WaterTooCool    Mistake = "water too cool"
	WaterTooHot     Mistake = "water too hot"
	TooLittleCoffee Mistake = "too little coffee"
	TooMuchCoffee   Mistake = "too much coffee"
)

// Taste is how a mistake shows in the cup.
type Taste string

const (
	Sour   Taste = "sour"
	Bitter Taste = "bitter"
	Weak   Taste = "weak"
	Heavy  Taste = "heavy"
)

// Fault is one mistake and the points it costs.
type Fault struct {
	Mistake Mistake
	Taste   Taste
	Penalty float64
}

// Verdict is what the mac thinks of a cup.
type Verdict struct {
	Score        int
	TastingNotes string
	Faults       []Fault
	Caffeine     caffeine.Milligrams
}

// Judge tastes a brew of the recipe with perfect pouring.
func Judge(recipe Recipe) Verdict {
	faults := slices.Concat(grindFaults(recipe), temperatureFaults(recipe), strengthFaults(recipe))
	brewScore := scoreWithoutBonus(faults)
	score := brewScore
	if score >= bonusFrom {
		score = min(score+bonus(recipe), perfectScore)
	}
	return Verdict{
		Score:        score,
		TastingNotes: tastingNotes(recipe.Bean, brewScore),
		Faults:       faults,
		Caffeine:     caffeine.InDose(recipe.Dose, caffeine.NormalCoffee).LessSourness(sourPoints(faults)),
	}
}

// Symptoms returns each taste of the faults once.
func (verdict Verdict) Symptoms() []Taste {
	var tastes []Taste
	for _, fault := range verdict.Faults {
		if !slices.Contains(tastes, fault.Taste) {
			tastes = append(tastes, fault.Taste)
		}
	}
	return tastes
}

func grindFaults(recipe Recipe) []Fault {
	grindRange := recipe.Brewer.GrindRanges[recipe.Grinder.Name]
	penalty := func(clicksOutside catalog.Clicks) float64 {
		width := grindRange.Coarsest - grindRange.Finest
		return recipe.Brewer.Penalties.Grind * float64(clicksOutside) / float64(width)
	}
	switch {
	case recipe.Grind < grindRange.Finest:
		return []Fault{{GrindTooFine, Bitter, penalty(grindRange.Finest - recipe.Grind)}}
	case recipe.Grind > grindRange.Coarsest:
		return []Fault{{GrindTooCoarse, Sour, penalty(recipe.Grind - grindRange.Coarsest)}}
	}
	return nil
}

func temperatureFaults(recipe Recipe) []Fault {
	perDegree := recipe.Brewer.Penalties.TemperaturePerDegree
	switch {
	case recipe.WaterTemperature < recipe.Bean.CoolestWater:
		return []Fault{{WaterTooCool, Sour, perDegree * (recipe.Bean.CoolestWater - recipe.WaterTemperature)}}
	case recipe.WaterTemperature > recipe.Bean.HottestWater:
		return []Fault{{WaterTooHot, Bitter, perDegree * (recipe.WaterTemperature - recipe.Bean.HottestWater)}}
	}
	return nil
}

func strengthFaults(recipe Recipe) []Fault {
	// Multiplying first keeps a strength on a limit exact: 21 g in 300 g is 7.
	strength := recipe.Dose * 100 / recipe.Water
	perHalf := recipe.Brewer.Penalties.StrengthPerHalf
	switch {
	case strength < weakestStrength:
		return []Fault{{TooLittleCoffee, Weak, perHalf * (weakestStrength - strength) / halfStrength}}
	case strength > strongestStrength:
		return []Fault{{TooMuchCoffee, Heavy, perHalf * (strength - strongestStrength) / halfStrength}}
	}
	return nil
}

// scoreWithoutBonus rounds half a point up. It first drops the tiny errors of
// adding fractions, which would turn 39.5 into 39.
func scoreWithoutBonus(faults []Fault) int {
	score := float64(perfectScore)
	for _, fault := range faults {
		score -= fault.Penalty
	}
	exactScore := math.Round(score*1e6) / 1e6
	return int(math.Round(max(exactScore, 0)))
}

func bonus(recipe Recipe) int {
	points := 0
	for _, suits := range []catalog.Style{recipe.Grinder.Suits, recipe.Brewer.Suits} {
		if suits == recipe.Bean.Likes && suits != catalog.Nothing {
			points += bonusPoints
		}
	}
	return points
}

// tastingNotes takes the score without the bonus, because a bonus never adds
// notes.
func tastingNotes(bean catalog.Bean, score int) string {
	switch {
	case score >= bestNotesFrom:
		return bean.BestNotes
	case score >= vagueNotesFrom:
		return bean.VagueNotes
	case score >= brownFrom:
		return brown
	}
	return insult
}

func sourPoints(faults []Fault) float64 {
	points := 0.0
	for _, fault := range faults {
		if fault.Taste == Sour {
			points += fault.Penalty
		}
	}
	return points
}
