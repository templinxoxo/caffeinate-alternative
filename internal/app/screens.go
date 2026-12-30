package app

import (
	"fmt"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/templinxoxo/caffeinate-alternative/internal/caffeine"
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

var (
	// drawing gives every line of art the same width, so centring does not skew
	// the mac or move it when it wakes.
	drawing = lipgloss.NewStyle().Width(lipgloss.Width(awakeMac))

	quiet = lipgloss.NewStyle().Faint(true)
	loud  = lipgloss.NewStyle().Bold(true)
)

// asleepScreen shows startError when it is not nil.
func asleepScreen(startError error) string {
	macSays := "mmf. coffee."
	if startError != nil {
		macSays = fmt.Sprintf("The coffee did not work: %v", startError)
	}
	return lipgloss.JoinVertical(lipgloss.Center,
		drawing.Render(asleepMac),
		"",
		macSays,
		"",
		loud.Render("The mac is asleep"),
		"",
		quiet.Render(fmt.Sprintf("space  serve %d g of Yirgacheffe Yourself    q  quit", perfectDoseGrams)),
	)
}

func awakeScreen(caffeineLeft caffeine.Milligrams, timeAwakeLeft time.Duration) string {
	return lipgloss.JoinVertical(lipgloss.Center,
		drawing.Render(awakeMac),
		"",
		`"Bergamot. Apricot. Self-doubt. Finally, someone who owns a scale."`,
		"",
		loud.Render(fmt.Sprintf("Awake for %s    Caffeine %.0f mg", formatCountdown(timeAwakeLeft), caffeineLeft)),
		"",
		quiet.Render(fmt.Sprintf("space  serve another %d g    q  quit and let the Mac sleep", perfectDoseGrams)),
	)
}
