package caffeine_test

import (
	"math"
	"testing"
	"time"

	"github.com/templinxoxo/caffeinate-alternative/internal/caffeine"
)

func TestCaffeineTable(t *testing.T) {
	cups := []struct {
		name             string
		doseGrams        float64
		caffeinePerGram  caffeine.MilligramsPerGram
		wantMilligrams   float64
		wantMinutesAwake float64
	}{
		{"15 g", 15, caffeine.NormalCoffee, 130, 51},
		{"18 g", 18, caffeine.NormalCoffee, 156, 59},
		{"20 g", 20, caffeine.NormalCoffee, 173, 63},
		{"30 g", 30, caffeine.NormalCoffee, 259, 81},
		{"40 g", 40, caffeine.NormalCoffee, 346, 93},
		{"18 g of Jakobs Special", 18, caffeine.JakobsSpecial, 233, 76},
	}
	for _, cup := range cups {
		t.Run(cup.name, func(t *testing.T) {
			level := caffeine.InDose(cup.doseGrams, cup.caffeinePerGram)
			if got := math.Round(float64(level)); got != cup.wantMilligrams {
				t.Errorf("caffeine = %v mg, want %v mg", got, cup.wantMilligrams)
			}
			if got := math.Round(level.TimeAwake().Minutes()); got != cup.wantMinutesAwake {
				t.Errorf("awake = %v min, want %v min", got, cup.wantMinutesAwake)
			}
		})
	}
}

func TestPerfect18GramsLasts58Point8Minutes(t *testing.T) {
	assertMinutes(t, caffeine.InDose(18, caffeine.NormalCoffee).TimeAwake(), 58.8)
}

func TestRefillAddsToWhatIsLeft(t *testing.T) {
	refilled := caffeine.Milligrams(40) + caffeine.InDose(18, caffeine.NormalCoffee)
	assertMinutes(t, refilled.TimeAwake(), 68.7)
}

func TestCaffeineHalvesEvery30Minutes(t *testing.T) {
	if got := caffeine.Milligrams(160).After(30 * time.Minute); got != 80 {
		t.Errorf("after 30 min = %v mg, want 80 mg", got)
	}
	if got := caffeine.Milligrams(160).After(time.Hour); got != 40 {
		t.Errorf("after 60 min = %v mg, want 40 mg", got)
	}
}

func TestNoTimeAwakeAtOrBelow40Milligrams(t *testing.T) {
	for _, level := range []caffeine.Milligrams{0, 20, 40} {
		if got := level.TimeAwake(); got != 0 {
			t.Errorf("%v mg keeps the mac awake %v, want 0", level, got)
		}
	}
}

func assertMinutes(t *testing.T, got time.Duration, want float64) {
	t.Helper()
	if rounded := math.Round(got.Minutes()*10) / 10; rounded != want {
		t.Errorf("awake = %v min, want %v min", rounded, want)
	}
}
