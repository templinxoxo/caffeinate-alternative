// Package app is the brewing game on screen.
package app

import (
	"fmt"
	"math"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/templinxoxo/caffeinate-alternative/internal/caffeine"
	"github.com/templinxoxo/caffeinate-alternative/internal/catalog"
	"github.com/templinxoxo/caffeinate-alternative/internal/judging"
)

const (
	minimumWidth  = 80
	minimumHeight = 24

	tickInterval = 250 * time.Millisecond
	// brewTickInterval keeps the scale moving about a gram at a time.
	brewTickInterval = 50 * time.Millisecond
)

// WearOffSpeed is how many times faster than normal caffeine wears off.
type WearOffSpeed float64

const (
	NormalSpeed      WearOffSpeed = 1
	FastForwardSpeed WearOffSpeed = 60
)

// BrewSpeed is how many times faster than normal the brew clock runs.
type BrewSpeed int

const (
	RealtimeBrew BrewSpeed = 1
	QuickBrew    BrewSpeed = 4
)

// KeepAwake holds the real Mac and its display awake between Start and Stop.
type KeepAwake interface {
	Start() error
	Stop()
}

// Tick makes the model check the clock.
type Tick struct{}

// WallClock returns the current time without Go's monotonic reading, which
// stands still while a Mac sleeps.
func WallClock() time.Time {
	return time.Now().Round(0)
}

// Model is the state of one session with the mac.
type Model struct {
	keepAwake    KeepAwake
	now          func() time.Time
	wearOffSpeed WearOffSpeed
	brewSpeed    BrewSpeed

	awake            bool
	measuredCaffeine caffeine.Milligrams
	measuredAt       time.Time
	startError       error

	setup       setup
	settingUp   bool
	brew        brew
	brewing     bool
	firstPourAt time.Time
	lastVerdict judging.Verdict

	width, height int
}

// New returns a session with a sleeping mac that has had no coffee. The
// menu is what the user can choose from.
func New(menu catalog.Catalog, keepAwake KeepAwake, now func() time.Time, wearOffSpeed WearOffSpeed, brewSpeed BrewSpeed) Model {
	return Model{
		keepAwake:    keepAwake,
		now:          now,
		wearOffSpeed: wearOffSpeed,
		brewSpeed:    brewSpeed,
		measuredAt:   now(),
		setup:        newSetup(menu),
	}
}

func (model Model) Init() tea.Cmd {
	return model.scheduleTick()
}

func (model Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		model.width, model.height = msg.Width, msg.Height
		// The keys stop working in a small window, so the water stops too.
		if clock := model.brewClock(); !model.windowFits() && model.brew.phase(clock).pouring() {
			model.brew = model.brew.stopPour(clock)
		}
	case Tick:
		return model.sleepWhenCaffeineRunsOut(), model.scheduleTick()
	case tea.KeyPressMsg:
		return model.pressKey(msg.String(), msg.IsRepeat)
	}
	return model, nil
}

// pressKey only lets the user quit while the window is too small to play in.
// A held enter or space counts as one tap on terminals that report held keys.
func (model Model) pressKey(key string, held bool) (tea.Model, tea.Cmd) {
	switch {
	case key == "q" || key == "ctrl+c":
		return model, tea.Quit
	case !model.windowFits():
		return model, nil
	case held && (key == "enter" || key == "space"):
		return model, nil
	case model.settingUp:
		return model.pressSetupKey(key), nil
	case model.brewing:
		return model.pressBrewKey(key), nil
	case key == "enter":
		model.settingUp = true
	}
	return model, nil
}

func (model Model) pressSetupKey(key string) Model {
	switch key {
	case "up":
		model.setup = model.setup.moveSelection(-1)
	case "down":
		model.setup = model.setup.moveSelection(1)
	case "left":
		model.setup = model.setup.changeSelected(-1)
	case "right":
		model.setup = model.setup.changeSelected(1)
	case "enter":
		model.settingUp = false
		model.brewing = true
		model.brew = newBrew(model.setup.recipe())
	case "esc":
		model.settingUp = false
	}
	return model
}

func (model Model) pressBrewKey(key string) Model {
	clock := model.brewClock()
	phase := model.brew.phase(clock)
	switch {
	case key == "up" && phase <= drawdownFinished:
		model.brew = model.brew.changeFlow(1, clock)
	case key == "down" && phase <= drawdownFinished:
		model.brew = model.brew.changeFlow(-1, clock)
	case key == "space" && phase == readyToPour:
		model.firstPourAt = model.now()
		model.brew = model.brew.startPour(0)
	case key == "space" && phase.waitingForWater():
		model.brew = model.brew.startPour(clock)
	case key == "space" && phase.pouring():
		model.brew = model.brew.stopPour(clock)
	case key == "enter" && phase <= drawdownFinished && model.brew.drawnDown(clock):
		model.brew.dripperOff = true
	case key == "enter" && phase == readyToDecant:
		model.brew.decanted = true
	case key == "enter" && phase == readyToServe:
		model.brewing = false
		return model.serve(model.brew.recipe, model.brew.pours)
	case key == "esc" && phase <= readyToDecant:
		model.brewing = false
		model.settingUp = true
	}
	return model
}

// brewClock is zero until the first pour.
func (model Model) brewClock() time.Duration {
	if len(model.brew.pours) == 0 {
		return 0
	}
	return model.now().Sub(model.firstPourAt) * time.Duration(model.brewSpeed)
}

func (model Model) View() tea.View {
	view := tea.NewView(lipgloss.Place(model.width, model.height, lipgloss.Center, lipgloss.Center, model.screen()))
	view.AltScreen = true
	// Terminals only tell a held space from a new tap when they report both.
	view.KeyboardEnhancements.ReportEventTypes = true
	view.KeyboardEnhancements.ReportAllKeysAsEscapeCodes = true
	view.WindowTitle = "caffeinate-alternative"
	return view
}

// screen is empty until the window size is known.
func (model Model) screen() string {
	if model.width == 0 {
		return ""
	}
	if !model.windowFits() {
		return fmt.Sprintf("I need a bigger window.\n%dx%d or more. This is %dx%d.",
			minimumWidth, minimumHeight, model.width, model.height)
	}
	if model.settingUp {
		return setupScreen(model.setup, model.macStatus())
	}
	if model.brewing {
		return brewScreen(model.brew, model.brewClock(), model.macStatus())
	}
	if model.awake {
		return awakeScreen(model.lastVerdict, model.macStatus())
	}
	return asleepScreen(model.startError, model.macStatus())
}

func (model Model) macStatus() string {
	if model.awake {
		return fmt.Sprintf("Awake for %s    Caffeine %.0f mg", formatCountdown(model.timeAwakeLeft()), model.caffeineLeft())
	}
	return "The mac is asleep"
}

func (model Model) windowFits() bool {
	return model.width >= minimumWidth && model.height >= minimumHeight
}

// serve gives the mac a cup on top of the caffeine it has left. The mac
// stays as it was when caffeinate does not start.
func (model Model) serve(recipe judging.Recipe, pours []judging.Pour) Model {
	if !model.awake {
		model.startError = model.keepAwake.Start()
		if model.startError != nil {
			return model
		}
	}
	model.lastVerdict = judging.Judge(recipe, pours)
	model.measuredCaffeine = model.caffeineLeft() + model.lastVerdict.Caffeine
	model.measuredAt = model.now()
	model.awake = true
	return model
}

func (model Model) sleepWhenCaffeineRunsOut() Model {
	if model.awake && model.timeAwakeLeft() == 0 {
		model.keepAwake.Stop()
		model.awake = false
	}
	return model
}

func (model Model) caffeineLeft() caffeine.Milligrams {
	elapsed := model.now().Sub(model.measuredAt)
	return model.measuredCaffeine.After(time.Duration(float64(elapsed) * float64(model.wearOffSpeed)))
}

// timeAwakeLeft returns real time, so it is shorter when caffeine wears off
// faster.
func (model Model) timeAwakeLeft() time.Duration {
	return time.Duration(float64(model.caffeineLeft().TimeAwake()) / float64(model.wearOffSpeed))
}

func (model Model) scheduleTick() tea.Cmd {
	interval := tickInterval
	if model.brewing {
		interval = brewTickInterval
	}
	return tea.Tick(interval, func(time.Time) tea.Msg { return Tick{} })
}

// formatCountdown rounds up, so 0:00 never shows while time is left.
func formatCountdown(timeLeft time.Duration) string {
	seconds := int(math.Ceil(timeLeft.Seconds()))
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}
