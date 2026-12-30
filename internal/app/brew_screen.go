package app

import (
	"fmt"
	"time"

	"charm.land/lipgloss/v2"
)

const readyArt = `
      ____
     /____\ __
    |      |  \
    |      |__/
    |______|

             \           /
              \ . . . . /_
               \ . . . /  )
                \ . . /__/
               __\___/__
              |         |
              |         |
              '---------'`

const pouringBloomArt = `
     .-------.
    /         \____
   |  ~ ~ ~ ~   __ \
    \__________/  \ \
                   '.
                  :
             \    :      /
              \ . : . . /_
               \ . . . /  )
                \ . . /__/
               __\___/__
              |         |
              |         |
              '---------'`

const bloomingArt = `
                 )  )
                (  (
                 )  )

                .-'-.
              .' o O '.
             \ O  o  o  /
              \ o . O . /_
               \ . . . /  )
                \ . . /__/
               __\___/__
              |    .    |
              |    .    |
              '---------'`

const pouringRestArt = `
     .-------.
    /         \____
   |  ~ ~ ~ ~   __ \
    \__________/  \ \
                   '.
                  :
             \~~~~:~~~~~~/
              \~~~:~~~~/_
               \ . . . /  )
                \ . . /__/
               __\___/__
              |    :    |
              |~~~~~~~~~|
              '---------'`

const restingArt = `
      ____
     /____\ __
    |~~~~~~|  \
    |      |__/
    |______|

             \           /
              \~~~~~~~~~/_
               \ . . . /  )
                \ . . /__/
               __\___/__
              |    :    |
              |~~~~~~~~~|
              '---------'`

const drawingDownArt = `



                 (  (
                  )  )
             \           /
              \         /_
               \~~~~~~~/  )
                \ . . /__/
               __\___/__
              |    :    |
              |~~~~:~~~~|
              '---------'`

const decantingArt = `

          .-------.
         /  ~ ~ ~ /\__
        /~ ~ ~ ~ /   _)
       '-------./
                :
                :
              ( : (
           .----:----.
           |~~~~~~~~~|]
           |         |
           '---------'
          '-----------'`

const servingArt = `

                         ) )
                        ( (
     .-----------.    .------.
     |  --   --  |    |~~~~~~|]
     |     o     | <- |      |
     |           |    '------'
     '-----------'
    / . . . . . . \
   / . . [__] . .  \
  '-----------------'

`

// phaseScreen is what stays the same during a phase.
type phaseScreen struct {
	title, art, advice, keys string
}

var phaseScreens = [phaseCount]phaseScreen{
	readyToPour: {
		"Ready to pour", readyArt,
		"Wet the grounds first. They need a moment to bloom.",
		"space  start pouring    up/down  flow    esc  back    q  quit",
	},
	pouringBloom: {
		"Pouring the bloom", pouringBloomArt,
		"Enough to wet all of it. Not a bath.",
		"space  stop pouring    up/down  flow    esc  throw it away    q  quit",
	},
	blooming: {
		"Blooming", bloomingArt,
		"It bubbles. Let it, but not forever.",
		"space  pour the rest    enter  done pouring    esc  throw it away    q  quit",
	},
	pouringRest: {
		"Pouring the rest", pouringRestArt,
		"Watch the scale.",
		"space  stop pouring    up/down  flow    esc  throw it away    q  quit",
	},
	resting: {
		"Taking a break", restingArt,
		"Pour more, or call it done.",
		"space  pour more    enter  done pouring    esc  throw it away    q  quit",
	},
	drawingDown: {
		"Drawing down", drawingDownArt,
		"Nothing to do but watch it drip.",
		"q  quit",
	},
	readyToDecant: {
		"Ready to decant", decantingArt,
		"The dripper is empty. Into the good cup.",
		"space  decant    q  quit",
	},
	readyToServe: {
		"Ready to serve", servingArt,
		"The mac can smell it.",
		"enter  pour for the mac    q  quit",
	},
}

func brewScreen(brew brew, clock time.Duration, macStatus string) string {
	phase := brew.phase(clock)
	screen := phaseScreens[phase]
	// One size for every phase stops the screen from jumping between them.
	art := lipgloss.NewStyle().Width(32).Height(15).Render(screen.art)
	return lipgloss.JoinVertical(lipgloss.Center,
		loud.Render(screen.title),
		art,
		"",
		loud.Render(readings(brew, clock)),
		"",
		screen.advice,
		"",
		macStatus,
		quiet.Render(screen.keys),
	)
}

// readings shows the clock only until the coffee has drawn down.
func readings(brew brew, clock time.Duration) string {
	scale := fmt.Sprintf("Scale %3.0f g of %g g", brew.scaleReading(clock), brew.recipe.Water)
	if brew.phase(clock) >= readyToDecant {
		return scale
	}
	return fmt.Sprintf("Coffee %g g    %s    Clock %s    Flow %2.0f g/s",
		brew.recipe.Dose, scale, formatBrewClock(clock), brew.flow)
}

// formatBrewClock rounds down, like a stopwatch.
func formatBrewClock(clock time.Duration) string {
	seconds := int(clock.Seconds())
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}
