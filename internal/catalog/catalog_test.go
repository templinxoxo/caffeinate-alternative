package catalog_test

import (
	"io/fs"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/templinxoxo/caffeinate-alternative/internal/catalog"
)

func TestBundledBeansMatchTheCoffeeRules(t *testing.T) {
	beans := []struct {
		name             string
		coolest, hottest float64
		likes            catalog.Style
		bestNotes        string
		vagueNotes       string
	}{
		{"Yirgacheffe Yourself", 91.5, 95, catalog.Clarity, "bergamot, apricot, self-doubt", "fruit?"},
		{"Legacy Monolith", 85, 90, catalog.Body, "chocolate, hazelnut, no surprises", "chocolate?"},
	}
	bundled := loadBundled(t)
	if len(bundled.Beans) != len(beans) {
		t.Fatalf("%d beans, want %d", len(bundled.Beans), len(beans))
	}
	for i, want := range beans {
		bean := bundled.Beans[i]
		if bean.Name != want.name || bean.CoolestWater != want.coolest || bean.HottestWater != want.hottest ||
			bean.Likes != want.likes || bean.BestNotes != want.bestNotes || bean.VagueNotes != want.vagueNotes {
			t.Errorf("bean = %+v, want %+v", bean, want)
		}
	}
}

func TestBundledGrindersMatchTheCoffeeRules(t *testing.T) {
	grinders := []struct {
		name             string
		suits            catalog.Style
		minimum, maximum string
		finest, coarsest string
	}{
		{"C40", catalog.Nothing, "1", "40", "24", "30"},
		{"ZP6", catalog.Clarity, "0.1", "12.6", "4.5", "6.5"},
		{"Ode 2", catalog.Body, "1", "11", "5.1", "7"},
	}
	bundled := loadBundled(t)
	if len(bundled.Grinders) != len(grinders) {
		t.Fatalf("%d grinders, want %d", len(bundled.Grinders), len(grinders))
	}
	for i, want := range grinders {
		grinder := bundled.Grinders[i]
		if grinder.Name != want.name || grinder.Suits != want.suits {
			t.Errorf("grinder = %s suiting %s, want %s suiting %s", grinder.Name, grinder.Suits, want.name, want.suits)
		}
		grindRange := bundled.Brewers[0].GrindRanges[grinder.Name]
		for _, setting := range []struct {
			name string
			got  catalog.Clicks
			want string
		}{
			{"minimum", grinder.Minimum, want.minimum},
			{"maximum", grinder.Maximum, want.maximum},
			{"V60 finest", grindRange.Finest, want.finest},
			{"V60 coarsest", grindRange.Coarsest, want.coarsest},
		} {
			if got := grinder.FormatSetting(setting.got); got != setting.want {
				t.Errorf("%s %s = %s, want %s", grinder.Name, setting.name, got, setting.want)
			}
		}
	}
}

func TestBundledV60MatchesTheCoffeeRules(t *testing.T) {
	bundled := loadBundled(t)
	if len(bundled.Brewers) != 1 {
		t.Fatalf("%d brewers, want only the V60", len(bundled.Brewers))
	}
	v60 := bundled.Brewers[0]
	if v60.Name != "V60" || v60.Suits != catalog.Clarity {
		t.Errorf("brewer = %s suiting %s, want V60 suiting clarity", v60.Name, v60.Suits)
	}
	if want := (catalog.Penalties{Grind: 60, TemperaturePerDegree: 5, StrengthPerHalf: 10}); v60.Penalties != want {
		t.Errorf("penalties = %+v, want %+v", v60.Penalties, want)
	}
	wantPouring := catalog.PouringRules{
		BloomPenalty:         10,
		LightestBloom:        2,
		HeaviestBloom:        4,
		ShortestBloomSeconds: 30,
		LongestBloomSeconds:  55,
		LatestEndSeconds:     180,
		SecondsLatePerPoint:  3,
		LargestLatePenalty:   30,
	}
	if v60.Pouring != wantPouring {
		t.Errorf("pouring = %+v, want %+v", v60.Pouring, wantPouring)
	}
}

func TestSettingsFollowEachGrindersSteps(t *testing.T) {
	sequences := map[string][]string{
		"C40":   {"24", "25", "26"},
		"ZP6":   {"5.8", "5.9", "6", "6.1"},
		"Ode 2": {"5", "5.1", "5.2", "6"},
	}
	for _, grinder := range loadBundled(t).Grinders {
		settings := sequences[grinder.Name]
		first, err := grinder.ParseSetting(settings[0])
		if err != nil {
			t.Fatal(err)
		}
		for i, want := range settings {
			if got := grinder.FormatSetting(first + catalog.Clicks(i)); got != want {
				t.Errorf("%s: %d clicks after %s is %s, want %s", grinder.Name, i, settings[0], got, want)
			}
		}
	}
}

func TestSettingsThatAGrinderDoesNotHave(t *testing.T) {
	settings := map[string][]string{
		"C40":   {"24.1", "", "coarse", "-1"},
		"ZP6":   {"5.10", "5.", ".5"},
		"Ode 2": {"5.3", "5.-1"},
	}
	for _, grinder := range loadBundled(t).Grinders {
		for _, setting := range settings[grinder.Name] {
			if clicks, err := grinder.ParseSetting(setting); err == nil {
				t.Errorf("%s accepts %q as %d clicks", grinder.Name, setting, clicks)
			}
		}
	}
}

func TestHintsNeverGiveAnExactAnswer(t *testing.T) {
	for _, bean := range loadBundled(t).Beans {
		if bean.Hint == "" || strings.ContainsAny(bean.Hint, "0123456789") {
			t.Errorf("%s: hint %q is empty or has a number", bean.Name, bean.Hint)
		}
	}
}

func TestABrokenFileNamesTheFileAndField(t *testing.T) {
	breakages := []struct {
		name, file, old, new string
		wantField            string
	}{
		{"missing number", "beans.toml", "coolest_water = 91.5\n", "", "coolest_water"},
		{"missing text", "beans.toml", `hint = "`, `# hint = "`, "hint"},
		{"wrong type", "beans.toml", "hottest_water = 95", `hottest_water = "hot"`, "hottest_water"},
		{"misspelled field", "beans.toml", "vague_notes", "vage_notes", "vage_notes"},
		{"swapped temperatures", "beans.toml", "hottest_water = 95", "hottest_water = 80", "hottest_water"},
		{"unknown style", "beans.toml", `likes = "clarity"`, `likes = "milk"`, "likes"},
		{"not TOML", "beans.toml", "coolest_water = 91.5", "coolest_water =", "coolest_water"},
		{"missing steps", "grinders.toml", "steps_per_number = 1\n", "", "steps_per_number"},
		{"impossible setting", "grinders.toml", `maximum = "11"`, `maximum = "11.3"`, "maximum"},
		{"swapped limits", "grinders.toml", `maximum = "40"`, `maximum = "0"`, "maximum"},
		{"missing penalty", "brewers.toml", "strength_per_half = 10\n", "", "penalties.strength_per_half"},
		{"missing pouring rule", "brewers.toml", "latest_end_seconds = 180\n", "", "pouring.latest_end_seconds"},
		{"swapped bloom weights", "brewers.toml", "heaviest_bloom = 4", "heaviest_bloom = 1", "pouring.heaviest_bloom"},
		{"swapped bloom times", "brewers.toml", "longest_bloom_seconds = 55", "longest_bloom_seconds = 20", "pouring.longest_bloom_seconds"},
		{"impossible range", "brewers.toml", `finest = "5.1"`, `finest = "5.3"`, "grind.Ode 2.finest"},
		{"swapped range", "brewers.toml", `finest = "24"`, `finest = "31"`, "grind.C40.coarsest"},
		{"range outside the grinder", "brewers.toml", `coarsest = "30"`, `coarsest = "41"`, "grind.C40.coarsest"},
		{"unknown grinder", "brewers.toml", `[brewer.grind."C40"]`, "[brewer.grind.\"C41\"]\nfinest = \"24\"\n[brewer.grind.\"C40\"]", "grind.C41"},
		{"no range for a grinder", "brewers.toml", "[brewer.grind.\"C40\"]\nfinest = \"24\"\ncoarsest = \"30\"\n", "", "grind.C40"},
		{"misspelled grinder", "brewers.toml", `[brewer.grind."C40"]`, `[brewer.grind."C41"]`, "grind.C41"},
	}
	for _, breakage := range breakages {
		t.Run(breakage.name, func(t *testing.T) {
			files := copyBundledFiles(t)
			original := string(files[breakage.file].Data)
			if !strings.Contains(original, breakage.old) {
				t.Fatalf("%s does not contain %q", breakage.file, breakage.old)
			}
			files[breakage.file].Data = []byte(strings.Replace(original, breakage.old, breakage.new, 1))

			_, err := catalog.Load(files)
			if err == nil {
				t.Fatal("the broken file loads")
			}
			for _, want := range []string{breakage.file, breakage.wantField} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not name %q", err, want)
				}
			}
		})
	}
}

func TestAFileWithoutEntriesDoesNotLoad(t *testing.T) {
	fields := map[string]string{"beans.toml": "bean", "grinders.toml": "grinder", "brewers.toml": "brewer"}
	for file, field := range fields {
		files := copyBundledFiles(t)
		files[file].Data = nil
		_, err := catalog.Load(files)
		if err == nil || !slices.Contains(strings.Fields(err.Error()), field) || !strings.Contains(err.Error(), file) {
			t.Errorf("empty %s: error %v does not name the file and %q", file, err, field)
		}
	}
}

func loadBundled(t *testing.T) catalog.Catalog {
	t.Helper()
	bundled, err := catalog.Load(catalog.BundledFiles)
	if err != nil {
		t.Fatal(err)
	}
	return bundled
}

func copyBundledFiles(t *testing.T) fstest.MapFS {
	t.Helper()
	files := fstest.MapFS{}
	for _, name := range []string{"beans.toml", "grinders.toml", "brewers.toml"} {
		contents, err := fs.ReadFile(catalog.BundledFiles, name)
		if err != nil {
			t.Fatal(err)
		}
		files[name] = &fstest.MapFile{Data: contents}
	}
	return files
}
