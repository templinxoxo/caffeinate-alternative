package app

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/templinxoxo/caffeinate-alternative/internal/catalog"
	"github.com/templinxoxo/caffeinate-alternative/internal/judging"
)

const asleepMac = `
                              Z
                          z
                       z
      .--------------------------.
      |                          |
      |                          |
      |      ----       ----     |
      |                          |
      |             o            |
      |                          |
      '--------------------------'
     /  . . . . . . . . . . . . . \
    /  . . . . . [______] . . . .  \
   '--------------------------------'`

const awakeMac = `
                                 ( (
                                  ) )
      .--------------------------. .------.
      |      ____       ____     | |      |]
      |     ( o  )     ( o  )    | \      /
      |      ''''       ''''     |  '----'
      |                          |
      |          \______/        |
      |                          |
      '--------------------------'
     /  . . . . . . . . . . . . . \
    /  . . . . . [______] . . . .  \
   '--------------------------------'`

const dripper = `
     \           /
      \  ~ ~ ~  /_
       \       /  )
        \     /_/
      ___\___/___
          :`

var (
	// drawing gives every line of art the same width, so centring does not skew
	// the mac or move it when it wakes.
	drawing = lipgloss.NewStyle().Width(lipgloss.Width(awakeMac))

	quiet = lipgloss.NewStyle().Faint(true)
	loud  = lipgloss.NewStyle().Bold(true)
)

// asleepScreen shows startError when it is not nil.
func asleepScreen(startError error, macStatus string) string {
	macSays := "mmf. coffee."
	if startError != nil {
		macSays = fmt.Sprintf("The coffee did not work: %v", startError)
	}
	return lipgloss.JoinVertical(lipgloss.Center,
		drawing.Render(asleepMac),
		"",
		macSays,
		"",
		loud.Render(macStatus),
		"",
		quiet.Render("space  brew a coffee    q  quit"),
	)
}

func setupScreen(setup setup, macStatus string) string {
	recipe := setup.recipe()
	return lipgloss.JoinVertical(lipgloss.Center,
		loud.Render("Brewing on the "+recipe.Brewer.Name),
		lipgloss.NewStyle().Width(lipgloss.Width(dripper)).Render(dripper),
		"",
		choiceLines(recipe, setup.selected),
		"",
		fmt.Sprintf("%s: %s.", recipe.Bean.Name, recipe.Bean.Origin),
		recipe.Bean.Hint,
		grinderHint(recipe.Grinder),
		"",
		loud.Render(macStatus),
		quiet.Render("up/down  choose    left/right  change    enter  serve    esc  back    q  quit"),
	)
}

func choiceLines(recipe judging.Recipe, selected choice) string {
	choices := [choiceCount]struct{ label, value string }{
		chooseBean:        {"Coffee", recipe.Bean.Name},
		chooseGrinder:     {"Grinder", recipe.Grinder.Name},
		chooseGrind:       {"Grind", formatGrind(recipe.Grinder, recipe.Grind)},
		chooseTemperature: {"Water temperature", fmt.Sprintf("%g°C", recipe.WaterTemperature)},
		chooseDose:        {"Dose", fmt.Sprintf("%g g", recipe.Dose)},
		chooseWater:       {"Water", fmt.Sprintf("%g g", recipe.Water)},
	}
	var lines []string
	for i, line := range choices {
		if choice(i) == selected {
			lines = append(lines, loud.Render(fmt.Sprintf("> %-18s ‹ %s ›", line.label, line.value)))
		} else {
			lines = append(lines, fmt.Sprintf("  %-18s   %s", line.label, line.value))
		}
	}
	// A fixed width stops the lines from moving as values change.
	return lipgloss.NewStyle().Width(46).Render(strings.Join(lines, "\n"))
}

func formatGrind(grinder catalog.Grinder, grind catalog.Clicks) string {
	setting := grinder.FormatSetting(grind)
	switch {
	case grinder.StepsPerNumber > 1:
		return setting
	case grind == 1:
		return setting + " click"
	}
	return setting + " clicks"
}

func grinderHint(grinder catalog.Grinder) string {
	if grinder.Suits == catalog.Nothing {
		return fmt.Sprintf("%s: Suits nothing in particular.", grinder.Name)
	}
	return fmt.Sprintf("%s: Suits %s.", grinder.Name, grinder.Suits)
}

func awakeScreen(verdict judging.Verdict, macStatus string) string {
	return lipgloss.JoinVertical(lipgloss.Center,
		drawing.Render(awakeMac),
		"",
		loud.Render(fmt.Sprintf("Score %d", verdict.Score)),
		"Tasting notes: "+verdict.TastingNotes,
		complaint(verdict.Symptoms()),
		"",
		loud.Render(macStatus),
		"",
		quiet.Render("space  brew another    q  quit and let the Mac sleep"),
	)
}

func complaint(symptoms []judging.Taste) string {
	if len(symptoms) == 0 {
		return "Nothing to complain about. I looked."
	}
	var tastes []string
	for _, symptom := range symptoms {
		tastes = append(tastes, string(symptom))
	}
	return "Something went wrong: " + strings.Join(tastes, ", ")
}
