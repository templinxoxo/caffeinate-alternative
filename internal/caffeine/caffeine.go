// Package caffeine works out how much caffeine a cup holds and how long it
// keeps the mac awake. The numbers come from docs/coffee-rules.md.
package caffeine

import (
	"math"
	"time"
)

// Milligrams is an amount of caffeine.
type Milligrams float64

// MilligramsPerGram is the milligrams of caffeine that one gram of coffee gives.
type MilligramsPerGram float64

const (
	NormalCoffee  MilligramsPerGram = 8.64
	JakobsSpecial MilligramsPerGram = 12.96
)

const (
	halfLife               = 30 * time.Minute
	sleepsBelow Milligrams = 40

	lossPerSourPoint = 0.005
	largestSourLoss  = 0.2
)

// InDose returns the caffeine in a perfect brew of doseGrams of coffee.
func InDose(doseGrams float64, caffeinePerGram MilligramsPerGram) Milligrams {
	return Milligrams(doseGrams * float64(caffeinePerGram))
}

// LessSourness returns the caffeine left in a new brew with this many sour
// points.
func (level Milligrams) LessSourness(sourPoints float64) Milligrams {
	return level * Milligrams(1-min(sourPoints*lossPerSourPoint, largestSourLoss))
}

// After returns the caffeine left once elapsed has passed.
func (level Milligrams) After(elapsed time.Duration) Milligrams {
	return level * Milligrams(math.Exp2(-float64(elapsed)/float64(halfLife)))
}

// TimeAwake returns how long the mac stays awake on this much caffeine. It is
// zero when there is too little to wake the mac.
func (level Milligrams) TimeAwake() time.Duration {
	if level <= sleepsBelow {
		return 0
	}
	return time.Duration(float64(halfLife) * math.Log2(float64(level/sleepsBelow)))
}
