// Package catalog holds the beans, grinders and brewers to choose from. They
// come from TOML files bundled into the app.
package catalog

import (
	"embed"
	"fmt"
	"io/fs"
	"slices"

	"github.com/BurntSushi/toml"
)

// BundledFiles are the catalog files inside the app.
//
//go:embed *.toml
var BundledFiles embed.FS

// Style is what a bean likes in a cup, and what a grinder or brewer suits.
type Style string

const (
	Clarity Style = "clarity"
	Body    Style = "body"
	Nothing Style = "nothing"
)

// Catalog lists everything in the order of the files.
type Catalog struct {
	Beans    []Bean
	Grinders []Grinder
	Brewers  []Brewer
}

// Bean is a coffee. Its water temperatures are in °C, and both ends of the
// range are fine.
type Bean struct {
	Name         string  `toml:"name"`
	Origin       string  `toml:"origin"`
	Hint         string  `toml:"hint"`
	CoolestWater float64 `toml:"coolest_water"`
	HottestWater float64 `toml:"hottest_water"`
	Likes        Style   `toml:"likes"`
	BestNotes    string  `toml:"best_notes"`
	VagueNotes   string  `toml:"vague_notes"`
}

// Brewer is a way to make coffee. GrindRanges has every grinder's name.
type Brewer struct {
	Name        string
	Suits       Style
	Penalties   Penalties
	Pouring     PouringRules
	GrindRanges map[string]GrindRange
}

// Penalties are the points a brewer takes off for mistakes. Grind is for
// missing the range by its whole width.
type Penalties struct {
	Grind                float64 `toml:"grind"`
	TemperaturePerDegree float64 `toml:"temperature_per_degree"`
	StrengthPerHalf      float64 `toml:"strength_per_half"`
}

// PouringRules are a brewer's limits for pouring and the points for missing
// them. Bloom weights are multiples of the dose, seconds are on the brew clock,
// and both ends of a range are fine.
type PouringRules struct {
	BloomPenalty         float64 `toml:"bloom_penalty"`
	LightestBloom        float64 `toml:"lightest_bloom"`
	HeaviestBloom        float64 `toml:"heaviest_bloom"`
	ShortestBloomSeconds float64 `toml:"shortest_bloom_seconds"`
	LongestBloomSeconds  float64 `toml:"longest_bloom_seconds"`
	LatestEndSeconds     float64 `toml:"latest_end_seconds"`
	SecondsLatePerPoint  float64 `toml:"seconds_late_per_point"`
	LargestLatePenalty   float64 `toml:"largest_late_penalty"`
}

// GrindRange is the settings that suit a brewer. Both ends are fine.
type GrindRange struct {
	Finest, Coarsest Clicks
}

// Load reads beans.toml, grinders.toml and brewers.toml. It refuses missing,
// unknown and impossible values with an error that names the file and field.
func Load(files fs.FS) (Catalog, error) {
	beans, err := loadBeans(files)
	if err != nil {
		return Catalog{}, fmt.Errorf("beans.toml: %w", err)
	}
	grinders, err := loadGrinders(files)
	if err != nil {
		return Catalog{}, fmt.Errorf("grinders.toml: %w", err)
	}
	brewers, err := loadBrewers(files, grinders)
	if err != nil {
		return Catalog{}, fmt.Errorf("brewers.toml: %w", err)
	}
	return Catalog{Beans: beans, Grinders: grinders, Brewers: brewers}, nil
}

func loadBeans(files fs.FS) ([]Bean, error) {
	var file struct {
		Beans []Bean `toml:"bean"`
	}
	if err := decode(files, "beans.toml", &file); err != nil {
		return nil, err
	}
	if len(file.Beans) == 0 {
		return nil, missingFieldError("bean")
	}
	for i, bean := range file.Beans {
		if err := bean.check(); err != nil {
			return nil, fmt.Errorf("bean %d %q: %w", i+1, bean.Name, err)
		}
	}
	return file.Beans, nil
}

func (bean Bean) check() error {
	switch {
	case bean.Name == "":
		return missingFieldError("name")
	case bean.Origin == "":
		return missingFieldError("origin")
	case bean.Hint == "":
		return missingFieldError("hint")
	case bean.BestNotes == "":
		return missingFieldError("best_notes")
	case bean.VagueNotes == "":
		return missingFieldError("vague_notes")
	case bean.CoolestWater <= 0:
		return notAboveZeroError("coolest_water")
	case bean.HottestWater < bean.CoolestWater:
		return fmt.Errorf("hottest_water is missing or below coolest_water")
	}
	return bean.Likes.check("likes")
}

func loadGrinders(files fs.FS) ([]Grinder, error) {
	var file struct {
		Grinders []grinderEntry `toml:"grinder"`
	}
	if err := decode(files, "grinders.toml", &file); err != nil {
		return nil, err
	}
	if len(file.Grinders) == 0 {
		return nil, missingFieldError("grinder")
	}
	var grinders []Grinder
	for i, entry := range file.Grinders {
		grinder, err := entry.grinder()
		if err != nil {
			return nil, fmt.Errorf("grinder %d %q: %w", i+1, entry.Name, err)
		}
		grinders = append(grinders, grinder)
	}
	return grinders, nil
}

// grinderEntry is a grinder as written in grinders.toml.
type grinderEntry struct {
	Name           string `toml:"name"`
	Suits          Style  `toml:"suits"`
	StepsPerNumber int    `toml:"steps_per_number"`
	Minimum        string `toml:"minimum"`
	Maximum        string `toml:"maximum"`
}

func (entry grinderEntry) grinder() (Grinder, error) {
	grinder := Grinder{Name: entry.Name, Suits: entry.Suits, StepsPerNumber: entry.StepsPerNumber}
	if grinder.Name == "" {
		return Grinder{}, missingFieldError("name")
	}
	if err := grinder.Suits.check("suits"); err != nil {
		return Grinder{}, err
	}
	if grinder.StepsPerNumber <= 0 {
		return Grinder{}, notAboveZeroError("steps_per_number")
	}
	var err error
	if grinder.Minimum, err = grinder.ParseSetting(entry.Minimum); err != nil {
		return Grinder{}, fmt.Errorf("minimum: %w", err)
	}
	if grinder.Maximum, err = grinder.ParseSetting(entry.Maximum); err != nil {
		return Grinder{}, fmt.Errorf("maximum: %w", err)
	}
	if grinder.Maximum <= grinder.Minimum {
		return Grinder{}, fmt.Errorf("maximum is not above minimum")
	}
	return grinder, nil
}

func loadBrewers(files fs.FS, grinders []Grinder) ([]Brewer, error) {
	var file struct {
		Brewers []brewerEntry `toml:"brewer"`
	}
	if err := decode(files, "brewers.toml", &file); err != nil {
		return nil, err
	}
	if len(file.Brewers) == 0 {
		return nil, missingFieldError("brewer")
	}
	var brewers []Brewer
	for i, entry := range file.Brewers {
		brewer, err := entry.brewer(grinders)
		if err != nil {
			return nil, fmt.Errorf("brewer %d %q: %w", i+1, entry.Name, err)
		}
		brewers = append(brewers, brewer)
	}
	return brewers, nil
}

// brewerEntry is a brewer as written in brewers.toml.
type brewerEntry struct {
	Name        string                     `toml:"name"`
	Suits       Style                      `toml:"suits"`
	Penalties   Penalties                  `toml:"penalties"`
	Pouring     PouringRules               `toml:"pouring"`
	GrindRanges map[string]grindRangeEntry `toml:"grind"`
}

type grindRangeEntry struct {
	Finest   string `toml:"finest"`
	Coarsest string `toml:"coarsest"`
}

func (entry brewerEntry) brewer(grinders []Grinder) (Brewer, error) {
	if entry.Name == "" {
		return Brewer{}, missingFieldError("name")
	}
	if err := entry.Suits.check("suits"); err != nil {
		return Brewer{}, err
	}
	if err := entry.Penalties.check(); err != nil {
		return Brewer{}, err
	}
	if err := entry.Pouring.check(); err != nil {
		return Brewer{}, err
	}
	for name := range entry.GrindRanges {
		if !slices.ContainsFunc(grinders, func(grinder Grinder) bool { return grinder.Name == name }) {
			return Brewer{}, fmt.Errorf("grind.%s is not a grinder in grinders.toml", name)
		}
	}
	grindRanges := map[string]GrindRange{}
	for _, grinder := range grinders {
		grindRange, err := entry.GrindRanges[grinder.Name].grindRange(grinder)
		if err != nil {
			return Brewer{}, fmt.Errorf("grind.%s.%w", grinder.Name, err)
		}
		grindRanges[grinder.Name] = grindRange
	}
	return Brewer{
		Name:        entry.Name,
		Suits:       entry.Suits,
		Penalties:   entry.Penalties,
		Pouring:     entry.Pouring,
		GrindRanges: grindRanges,
	}, nil
}

func (penalties Penalties) check() error {
	switch {
	case penalties.Grind <= 0:
		return notAboveZeroError("penalties.grind")
	case penalties.TemperaturePerDegree <= 0:
		return notAboveZeroError("penalties.temperature_per_degree")
	case penalties.StrengthPerHalf <= 0:
		return notAboveZeroError("penalties.strength_per_half")
	}
	return nil
}

func (rules PouringRules) check() error {
	switch {
	case rules.BloomPenalty <= 0:
		return notAboveZeroError("pouring.bloom_penalty")
	case rules.LightestBloom <= 0:
		return notAboveZeroError("pouring.lightest_bloom")
	case rules.HeaviestBloom <= rules.LightestBloom:
		return fmt.Errorf("pouring.heaviest_bloom is missing or not above lightest_bloom")
	case rules.ShortestBloomSeconds <= 0:
		return notAboveZeroError("pouring.shortest_bloom_seconds")
	case rules.LongestBloomSeconds <= rules.ShortestBloomSeconds:
		return fmt.Errorf("pouring.longest_bloom_seconds is missing or not above shortest_bloom_seconds")
	case rules.LatestEndSeconds <= 0:
		return notAboveZeroError("pouring.latest_end_seconds")
	case rules.SecondsLatePerPoint <= 0:
		return notAboveZeroError("pouring.seconds_late_per_point")
	case rules.LargestLatePenalty <= 0:
		return notAboveZeroError("pouring.largest_late_penalty")
	}
	return nil
}

func (entry grindRangeEntry) grindRange(grinder Grinder) (GrindRange, error) {
	finest, err := grinder.ParseSetting(entry.Finest)
	if err != nil {
		return GrindRange{}, fmt.Errorf("finest: %w", err)
	}
	coarsest, err := grinder.ParseSetting(entry.Coarsest)
	if err != nil {
		return GrindRange{}, fmt.Errorf("coarsest: %w", err)
	}
	switch {
	case finest < grinder.Minimum:
		return GrindRange{}, fmt.Errorf("finest is below the grinder's minimum")
	case coarsest <= finest:
		return GrindRange{}, fmt.Errorf("coarsest is not above finest")
	case coarsest > grinder.Maximum:
		return GrindRange{}, fmt.Errorf("coarsest is above the grinder's maximum")
	}
	return GrindRange{Finest: finest, Coarsest: coarsest}, nil
}

// decode refuses fields that the destination does not have.
func decode(files fs.FS, name string, destination any) error {
	metadata, err := toml.DecodeFS(files, name, destination)
	if err != nil {
		return err
	}
	if unknownFields := metadata.Undecoded(); len(unknownFields) > 0 {
		return fmt.Errorf("unknown field %s", unknownFields[0])
	}
	return nil
}

func (style Style) check(field string) error {
	if style != Clarity && style != Body && style != Nothing {
		return fmt.Errorf("%s is %q, want clarity, body or nothing", field, string(style))
	}
	return nil
}

func missingFieldError(field string) error {
	return fmt.Errorf("%s is missing", field)
}

func notAboveZeroError(field string) error {
	return fmt.Errorf("%s is missing or not above zero", field)
}
