package app

import (
	"fmt"
	"time"

	"charm.land/lipgloss/v2"
)

const readyArt = `







 \           /                 _=_
  \ . . . . /_       _      .-------.
   \ . . . /  )       \     |       |---.
    \ . . /__/         \    /       \    \
   __\___/__            \  /         \    \
  |         |            \/           \
  |         |            /_____________\
  '---------'           [__________(o)__]`

const pouringBloomArt = `
                        _=.
                   _.-''  _\  .---.
                   \__.-''  \-'    \
                   |         \      \
       .--._        \         \
     .-:-.  '-._     \         \
    .' o O '.   '-.___\     _.-'
 \ O  o  o O /        \_.-''
  \ o . O . /_
   \ . . . /  )
    \ . . /__/
   __\___/__
  |         |
  |         |
  '---------'           [__________(o)__]`

const bloomingArt = `

     )  )
      (  (
     )  )

     .-'-.
    .' o O '.
 \ O  o  o O /                 _=_
  \ o . O . /_       _      .-------.
   \ . . . /  )       \     |       |---.
    \ . . /__/         \    /       \    \
   __\___/__            \  /         \    \
  |    .    |            \/           \
  |    .    |            /_____________\
  '---------'           [__________(o)__]`

const settledBloomArt = `







 \ _.-'''-._ /                 _=_
  \ . o . . /_       _      .-------.
   \ . . . /  )       \     |       |---.
    \ . . /__/         \    /       \    \
   __\___/__            \  /         \    \
  |    .    |            \/           \
  |    .    |            /_____________\
  '---------'           [__________(o)__]`

const pouringRestArt = `
                        _=.
                   _.-''  _\  .---.
                   \__.-''  \-'    \
                   |         \      \
       .--._        \         \
       :    '-._     \         \
       :        '-.___\     _.-'
 \~~~~~:~~~~~/        \_.-''
  \~~~~:~~~~/_
   \ . . . /  )
    \ . . /__/
   __\___/__
  |    :    |
  |~~~~~~~~~|
  '---------'           [__________(o)__]`

const drawingDownArt = `




      (  (
       )  )

 \           /                 _=_
  \         /_       _      .-------.
   \~~~~~~~/  )       \     |       |---.
    \ . . /__/         \    /       \    \
   __\___/__            \  /         \    \
  |    :    |            \/           \
  |~~~~:~~~~|            /_____________\
  '---------'           [__________(o)__]`

const drawdownFinishedArt = `







 \           /                 _=_
  \         /_       _      .-------.
   \       /  )       \     |       |---.
    \.:.:./__/         \    /       \    \
   __\___/__            \  /         \    \
  |~~~~~~~~~|            \/           \
  |         |            /_____________\
  '---------'           [__________(o)__]`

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
		"space  pour the rest    up/down  flow    esc  throw it away    q  quit",
	},
	pouringRest: {
		"Pouring the rest", pouringRestArt,
		"Watch the scale.",
		"space  stop pouring    up/down  flow    esc  throw it away    q  quit",
	},
	drawingDown: {
		"Drawing down", drawingDownArt,
		"Watch it drip, or pour more.",
		"space  pour more    up/down  flow    esc  throw it away    q  quit",
	},
	drawdownFinished: {
		"Draw down finished", drawdownFinishedArt,
		"The dripper is empty.",
		"enter  take it off    space  pour more    esc  throw it away    q  quit",
	},
	readyToDecant: {
		"Ready to decant", decantingArt,
		"Into the good cup.",
		"enter  decant    esc  throw it away    q  quit",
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
	if phase == blooming && clock.Seconds() >= brew.recipe.Brewer.Pouring.ShortestBloomSeconds {
		screen.art = settledBloomArt
	}
	if phase == blooming && brew.drawnDown(clock) {
		screen.keys = "space  pour the rest    enter  take it off    esc  throw it away    q  quit"
	}
	// One size for every phase stops the screen from jumping between them.
	art := lipgloss.NewStyle().Width(44).Height(15).Render(screen.art)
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

// readings shows only the scale once the dripper is off.
func readings(brew brew, clock time.Duration) string {
	scale := fmt.Sprintf("Scale %3.0f g", brew.scaleReading(clock))
	if brew.dripperOff {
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
