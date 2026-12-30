package judging_test

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/templinxoxo/caffeinate-alternative/internal/catalog"
	"github.com/templinxoxo/caffeinate-alternative/internal/judging"
)

func TestWorkedExample1Good(t *testing.T) {
	verdict := judging.Judge(perfectRecipe(t), []judging.Pour{
		{Water: 50, Start: 0, End: 10 * time.Second},
		{Water: 250, Start: 40 * time.Second, End: 170 * time.Second},
	})
	assertFaults(t, verdict)
	assertScore(t, verdict, 100)
	assertNotes(t, verdict, "bergamot, apricot, self-doubt")
	assertCaffeine(t, verdict, 155.5, 58.8)
}

func TestWorkedExample2SourAndBitter(t *testing.T) {
	recipe := perfectRecipe(t)
	recipe.Grinder, recipe.Grind = findGrinderSetting(t, "C40", "33")
	recipe.WaterTemperature = 97
	verdict := judging.Judge(recipe, perfectPours(recipe.Dose, recipe.Water))
	assertFaults(t, verdict,
		judging.Fault{Mistake: judging.GrindTooCoarse, Taste: judging.Sour, Penalty: 30},
		judging.Fault{Mistake: judging.WaterTooHot, Taste: judging.Bitter, Penalty: 10})
	assertScore(t, verdict, 60)
	assertNotes(t, verdict, "brown")
	assertCaffeine(t, verdict, 132.2, 51.7)
	if tastes := verdict.Symptoms(); !slices.Equal(tastes, []judging.Taste{judging.Sour, judging.Bitter}) {
		t.Errorf("symptoms = %v, want sour and bitter", tastes)
	}
}

func TestGrindLimits(t *testing.T) {
	grinds := []struct {
		grinder, setting string
		wantMistake      judging.Mistake
		wantTaste        judging.Taste
		wantPenalty      float64
	}{
		{"C40", "23", judging.GrindTooFine, judging.Bitter, 10},
		{"C40", "24", "", "", 0},
		{"C40", "30", "", "", 0},
		{"C40", "31", judging.GrindTooCoarse, judging.Sour, 10},
		{"ZP6", "4.4", judging.GrindTooFine, judging.Bitter, 3},
		{"ZP6", "4.5", "", "", 0},
		{"ZP6", "6.5", "", "", 0},
		{"ZP6", "6.6", judging.GrindTooCoarse, judging.Sour, 3},
		{"Ode 2", "5", judging.GrindTooFine, judging.Bitter, 12},
		{"Ode 2", "5.1", "", "", 0},
		{"Ode 2", "7", "", "", 0},
		{"Ode 2", "7.1", judging.GrindTooCoarse, judging.Sour, 12},
	}
	for _, grind := range grinds {
		t.Run(grind.grinder+" at "+grind.setting, func(t *testing.T) {
			recipe := perfectRecipe(t)
			recipe.Grinder, recipe.Grind = findGrinderSetting(t, grind.grinder, grind.setting)
			assertOnlyFault(t, recipe, grind.wantMistake, grind.wantTaste, grind.wantPenalty)
		})
	}
}

func TestTemperatureLimits(t *testing.T) {
	waters := []struct {
		bean        string
		temperature float64
		wantMistake judging.Mistake
		wantTaste   judging.Taste
		wantPenalty float64
	}{
		{"Yirgacheffe Yourself", 91, judging.WaterTooCool, judging.Sour, 2.5},
		{"Yirgacheffe Yourself", 91.5, "", "", 0},
		{"Yirgacheffe Yourself", 95, "", "", 0},
		{"Yirgacheffe Yourself", 95.5, judging.WaterTooHot, judging.Bitter, 2.5},
		{"Legacy Monolith", 84, judging.WaterTooCool, judging.Sour, 5},
		{"Legacy Monolith", 85, "", "", 0},
		{"Legacy Monolith", 90, "", "", 0},
		{"Legacy Monolith", 91, judging.WaterTooHot, judging.Bitter, 5},
	}
	for _, water := range waters {
		recipe := perfectRecipe(t)
		recipe.Bean = findBeanByName(t, water.bean)
		recipe.WaterTemperature = water.temperature
		assertOnlyFault(t, recipe, water.wantMistake, water.wantTaste, water.wantPenalty)
	}
}

func TestStrengthLimits(t *testing.T) {
	strengths := []struct {
		dose, water float64
		wantMistake judging.Mistake
		wantTaste   judging.Taste
		wantPenalty float64
	}{
		{10, 200, judging.TooLittleCoffee, judging.Weak, 10},
		{27, 500, judging.TooLittleCoffee, judging.Weak, 2},
		{11, 200, "", "", 0},
		{22, 400, "", "", 0},
		{18, 300, "", "", 0},
		{14, 200, "", "", 0},
		{21, 300, "", "", 0},
		{36, 500, judging.TooMuchCoffee, judging.Heavy, 4},
		{15, 200, judging.TooMuchCoffee, judging.Heavy, 10},
	}
	for _, strength := range strengths {
		recipe := perfectRecipe(t)
		recipe.Dose, recipe.Water = strength.dose, strength.water
		assertOnlyFault(t, recipe, strength.wantMistake, strength.wantTaste, strength.wantPenalty)
	}
}

func TestStrengthUsesTheWaterActuallyPoured(t *testing.T) {
	recipe := perfectRecipe(t)
	recipe.Water = 300
	assertFaults(t, judging.Judge(recipe, perfectPours(18, 400)),
		judging.Fault{Mistake: judging.TooLittleCoffee, Taste: judging.Weak, Penalty: 20})
}

func TestPouringLimits(t *testing.T) {
	brews := []struct {
		name                  string
		bloomWater            float64
		bloomTime, pouringEnd time.Duration
		wantMistake           judging.Mistake
		wantTaste             judging.Taste
		wantPenalty           float64
	}{
		{"bloom of 35 g", 35, 40 * time.Second, 170 * time.Second, judging.BloomTooLight, judging.Sour, 10},
		{"bloom of 36 g", 36, 40 * time.Second, 170 * time.Second, "", "", 0},
		{"bloom of 72 g", 72, 40 * time.Second, 170 * time.Second, "", "", 0},
		{"bloom of 73 g", 73, 40 * time.Second, 170 * time.Second, judging.BloomTooHeavy, judging.Weak, 10},
		{"bloom for 0:29", 50, 29 * time.Second, 170 * time.Second, judging.BloomTooShort, judging.Sour, 10},
		{"bloom for 0:30", 50, 30 * time.Second, 170 * time.Second, "", "", 0},
		{"bloom for 0:55", 50, 55 * time.Second, 170 * time.Second, "", "", 0},
		{"bloom for 0:56", 50, 56 * time.Second, 170 * time.Second, judging.BloomTooLong, judging.Bitter, 10},
		{"done at 3:00", 50, 40 * time.Second, 180 * time.Second, "", "", 0},
		{"done at 3:03", 50, 40 * time.Second, 183 * time.Second, judging.PouringTooSlow, judging.Bitter, 1},
		{"done at 4:27", 50, 40 * time.Second, 267 * time.Second, judging.PouringTooSlow, judging.Bitter, 29},
		{"done at 4:30", 50, 40 * time.Second, 270 * time.Second, judging.PouringTooSlow, judging.Bitter, 30},
		{"done at 4:33", 50, 40 * time.Second, 273 * time.Second, judging.PouringTooSlow, judging.Bitter, 30},
	}
	for _, brew := range brews {
		t.Run(brew.name, func(t *testing.T) {
			verdict := judging.Judge(perfectRecipe(t), []judging.Pour{
				{Water: brew.bloomWater, Start: 0, End: 10 * time.Second},
				{Water: 300 - brew.bloomWater, Start: brew.bloomTime, End: brew.pouringEnd},
			})
			if brew.wantMistake == "" {
				assertFaults(t, verdict)
				return
			}
			assertFaults(t, verdict, judging.Fault{Mistake: brew.wantMistake, Taste: brew.wantTaste, Penalty: brew.wantPenalty})
		})
	}
}

func TestSplittingTheWaterAfterTheBloomChangesNothing(t *testing.T) {
	splits := map[string][]judging.Pour{
		"two pours": {
			{Water: 50, Start: 0, End: 10 * time.Second},
			{Water: 100, Start: 40 * time.Second, End: 60 * time.Second},
			{Water: 150, Start: 100 * time.Second, End: 170 * time.Second},
		},
		"four uneven pours": {
			{Water: 50, Start: 0, End: 10 * time.Second},
			{Water: 5, Start: 40 * time.Second, End: 41 * time.Second},
			{Water: 200, Start: 50 * time.Second, End: 90 * time.Second},
			{Water: 1, Start: 100 * time.Second, End: 101 * time.Second},
			{Water: 44, Start: 160 * time.Second, End: 170 * time.Second},
		},
	}
	for name, pours := range splits {
		verdict := judging.Judge(perfectRecipe(t), pours)
		assertFaults(t, verdict)
		if verdict.Score != 100 {
			t.Errorf("%s: score = %d, want 100", name, verdict.Score)
		}
	}
}

func TestOnePourWithoutABloomIsSourAndWeak(t *testing.T) {
	verdict := judging.Judge(perfectRecipe(t), []judging.Pour{{Water: 300, Start: 0, End: 60 * time.Second}})
	assertFaults(t, verdict,
		judging.Fault{Mistake: judging.BloomTooHeavy, Taste: judging.Weak, Penalty: 10},
		judging.Fault{Mistake: judging.BloomTooShort, Taste: judging.Sour, Penalty: 10})
}

func TestBonusesForWhatTheBeanLikes(t *testing.T) {
	cups := []struct {
		name, bean, grinder, setting string
		temperature                  float64
		wantScore                    int
	}{
		{"nothing suits", "Legacy Monolith", "C40", "31", 88, 90},
		{"only the grinder suits", "Legacy Monolith", "Ode 2", "7.1", 88, 93},
		{"only the brewer suits", "Yirgacheffe Yourself", "C40", "31", 93, 95},
		{"both suit", "Yirgacheffe Yourself", "ZP6", "7", 93, 95},
		{"stops at 100", "Yirgacheffe Yourself", "ZP6", "6.6", 93, 100},
		{"score of 70", "Yirgacheffe Yourself", "C40", "33", 93, 75},
		{"score of 69", "Yirgacheffe Yourself", "ZP6", "7.2", 89.5, 69},
	}
	for _, cup := range cups {
		t.Run(cup.name, func(t *testing.T) {
			recipe := perfectRecipe(t)
			recipe.Bean = findBeanByName(t, cup.bean)
			recipe.Grinder, recipe.Grind = findGrinderSetting(t, cup.grinder, cup.setting)
			recipe.WaterTemperature = cup.temperature
			assertScore(t, judging.Judge(recipe, perfectPours(recipe.Dose, recipe.Water)), cup.wantScore)
		})
	}
}

func TestVerdictLimits(t *testing.T) {
	notes := []struct {
		grinder, setting string
		temperature      float64
		wantScore        int
		wantNotes        string
	}{
		{"C40", "30", 92, 90, "chocolate, hazelnut, no surprises"},
		{"ZP6", "5.5", 92.2, 89, "chocolate?"},
		{"C40", "33", 88, 70, "chocolate?"},
		{"ZP6", "7.5", 90.2, 69, "brown"},
		{"C40", "36", 88, 40, "brown"},
		{"ZP6", "8.5", 90.2, 39, "dishwater. Who hurt you?"},
		{"C40", "40", 88, 0, "dishwater. Who hurt you?"},
	}
	for _, cup := range notes {
		recipe := perfectRecipe(t)
		recipe.Bean = findBeanByName(t, "Legacy Monolith")
		recipe.Grinder, recipe.Grind = findGrinderSetting(t, cup.grinder, cup.setting)
		recipe.WaterTemperature = cup.temperature
		verdict := judging.Judge(recipe, perfectPours(recipe.Dose, recipe.Water))
		assertScore(t, verdict, cup.wantScore)
		assertNotes(t, verdict, cup.wantNotes)
	}
}

func TestABonusNeverSharpensTheTastingNotes(t *testing.T) {
	recipe := perfectRecipe(t)
	recipe.Grinder, recipe.Grind = findGrinderSetting(t, "ZP6", "7")
	verdict := judging.Judge(recipe, perfectPours(recipe.Dose, recipe.Water))
	assertScore(t, verdict, 95)
	assertNotes(t, verdict, "fruit?")
}

func TestHalfAPointRoundsUp(t *testing.T) {
	recipe := perfectRecipe(t)
	recipe.Grinder, recipe.Grind = findGrinderSetting(t, "C40", "19")
	recipe.WaterTemperature = 91
	recipe.Dose, recipe.Water = 37, 500
	verdict := judging.Judge(recipe, perfectPours(recipe.Dose, recipe.Water))
	assertScore(t, verdict, 40)
	assertNotes(t, verdict, "brown")

	recipe = perfectRecipe(t)
	recipe.Grinder, recipe.Grind = findGrinderSetting(t, "C40", "24")
	recipe.Bean = findBeanByName(t, "Legacy Monolith")
	recipe.WaterTemperature = 90.5
	assertScore(t, judging.Judge(recipe, perfectPours(recipe.Dose, recipe.Water)), 98)
}

func TestScoreNeverGoesBelowZero(t *testing.T) {
	recipe := perfectRecipe(t)
	recipe.Grinder, recipe.Grind = findGrinderSetting(t, "C40", "40")
	recipe.WaterTemperature = 60
	assertScore(t, judging.Judge(recipe, perfectPours(recipe.Dose, recipe.Water)), 0)
}

func TestASymptomIsNamedOnce(t *testing.T) {
	recipe := perfectRecipe(t)
	recipe.Grinder, recipe.Grind = findGrinderSetting(t, "C40", "31")
	recipe.WaterTemperature = 90
	if tastes := judging.Judge(recipe, perfectPours(recipe.Dose, recipe.Water)).Symptoms(); !slices.Equal(tastes, []judging.Taste{judging.Sour}) {
		t.Errorf("symptoms = %v, want sour once", tastes)
	}
}

func TestSournessTakesCaffeineUpTo20Percent(t *testing.T) {
	cups := []struct {
		setting        string
		temperature    float64
		wantMilligrams float64
	}{
		{"20", 93, 155.5},
		{"31", 93, 147.7},
		{"34", 93, 124.4},
		{"40", 93, 124.4},
		{"31", 87.5, 132.2},
	}
	for _, cup := range cups {
		recipe := perfectRecipe(t)
		recipe.Grinder, recipe.Grind = findGrinderSetting(t, "C40", cup.setting)
		recipe.WaterTemperature = cup.temperature
		if got := roundToTenth(float64(judging.Judge(recipe, perfectPours(recipe.Dose, recipe.Water)).Caffeine)); got != cup.wantMilligrams {
			t.Errorf("C40 at %s, %v°C: caffeine = %v mg, want %v mg", cup.setting, cup.temperature, got, cup.wantMilligrams)
		}
	}
}

// perfectRecipe is worked example 1.
func perfectRecipe(t *testing.T) judging.Recipe {
	t.Helper()
	zp6, setting := findGrinderSetting(t, "ZP6", "5.5")
	return judging.Recipe{
		Bean:             findBeanByName(t, "Yirgacheffe Yourself"),
		Brewer:           loadCatalog(t).Brewers[0],
		Grinder:          zp6,
		Grind:            setting,
		WaterTemperature: 93,
		Dose:             18,
		Water:            300,
	}
}

// perfectPours blooms with three times the dose.
func perfectPours(dose, water float64) []judging.Pour {
	return []judging.Pour{
		{Water: 3 * dose, Start: 0, End: 10 * time.Second},
		{Water: water - 3*dose, Start: 40 * time.Second, End: 170 * time.Second},
	}
}

func loadCatalog(t *testing.T) catalog.Catalog {
	t.Helper()
	bundled, err := catalog.Load(catalog.BundledFiles)
	if err != nil {
		t.Fatal(err)
	}
	return bundled
}

func findBeanByName(t *testing.T, name string) catalog.Bean {
	t.Helper()
	beans := loadCatalog(t).Beans
	i := slices.IndexFunc(beans, func(bean catalog.Bean) bool { return bean.Name == name })
	if i < 0 {
		t.Fatalf("no bean called %s", name)
	}
	return beans[i]
}

func findGrinderSetting(t *testing.T, name, setting string) (catalog.Grinder, catalog.Clicks) {
	t.Helper()
	grinders := loadCatalog(t).Grinders
	i := slices.IndexFunc(grinders, func(grinder catalog.Grinder) bool { return grinder.Name == name })
	if i < 0 {
		t.Fatalf("no grinder called %s", name)
	}
	clicks, err := grinders[i].ParseSetting(setting)
	if err != nil {
		t.Fatal(err)
	}
	return grinders[i], clicks
}

// assertOnlyFault expects no faults when the mistake is empty.
func assertOnlyFault(t *testing.T, recipe judging.Recipe, mistake judging.Mistake, taste judging.Taste, penalty float64) {
	t.Helper()
	if mistake == "" {
		assertFaults(t, judging.Judge(recipe, perfectPours(recipe.Dose, recipe.Water)))
		return
	}
	assertFaults(t, judging.Judge(recipe, perfectPours(recipe.Dose, recipe.Water)), judging.Fault{Mistake: mistake, Taste: taste, Penalty: penalty})
}

func assertFaults(t *testing.T, verdict judging.Verdict, want ...judging.Fault) {
	t.Helper()
	same := slices.EqualFunc(verdict.Faults, want, func(got, want judging.Fault) bool {
		return got.Mistake == want.Mistake && got.Taste == want.Taste && math.Abs(got.Penalty-want.Penalty) < 1e-9
	})
	if !same {
		t.Errorf("faults = %+v, want %+v", verdict.Faults, want)
	}
}

func assertScore(t *testing.T, verdict judging.Verdict, want int) {
	t.Helper()
	if verdict.Score != want {
		t.Errorf("score = %d, want %d, with faults %+v", verdict.Score, want, verdict.Faults)
	}
}

func assertNotes(t *testing.T, verdict judging.Verdict, want string) {
	t.Helper()
	if verdict.TastingNotes != want {
		t.Errorf("tasting notes = %q, want %q", verdict.TastingNotes, want)
	}
}

func assertCaffeine(t *testing.T, verdict judging.Verdict, wantMilligrams, wantMinutes float64) {
	t.Helper()
	if got := roundToTenth(float64(verdict.Caffeine)); got != wantMilligrams {
		t.Errorf("caffeine = %v mg, want %v mg", got, wantMilligrams)
	}
	if got := roundToTenth(verdict.Caffeine.TimeAwake().Minutes()); got != wantMinutes {
		t.Errorf("awake = %v min, want %v min", got, wantMinutes)
	}
}

func roundToTenth(number float64) float64 { return math.Round(number*10) / 10 }
