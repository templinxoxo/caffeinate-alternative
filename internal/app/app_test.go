package app_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/templinxoxo/caffeinate-alternative/internal/app"
	"github.com/templinxoxo/caffeinate-alternative/internal/catalog"
)

const (
	space = tea.KeySpace
	enter = tea.KeyEnter
	esc   = tea.KeyEscape
	up    = tea.KeyUp
	down  = tea.KeyDown
	left  = tea.KeyLeft
	right = tea.KeyRight
)

func TestMacStartsAsleep(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.assertAsleep()
}

func TestServingWakesTheMac(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.serve()
	session.assertAwake()
	session.assertShows("156 mg", "58:47")
}

func TestMacFallsAsleepWhenTheCaffeineRunsOut(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.serve()
	session.wait(58*time.Minute + 46*time.Second)
	session.assertAwake()
	session.wait(time.Second)
	session.assertAsleep()
}

func TestMacCanBeServedAgainAfterFallingAsleep(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.serve()
	session.wait(12 * time.Hour)
	session.assertAsleep()
	session.serve()
	session.assertAwake()
	session.assertShows("156 mg", "58:47")
}

func TestSecondCupAddsToTheCaffeineLeft(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.serve()
	session.wait(30 * time.Minute)
	session.assertShows("78 mg", "28:47")
	session.serve()
	session.assertShows("232 mg")
	if session.keepAwake.starts != 1 {
		t.Errorf("caffeinate started %d times, want 1", session.keepAwake.starts)
	}
}

func TestHoldingEnterServesOneCup(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.pressTimes(100, enter)
	session.assertAsleep()
	session.pour()
	session.pressTimes(100, enter)
	session.assertShows("156 mg")
}

func TestAReportedHeldEnterGoesOneStep(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.press(enter)
	session.send(tea.KeyPressMsg{Code: enter, IsRepeat: true})
	session.assertShows("Grinder")
}

func TestNothingShowsBeforeTheWindowSizeIsKnown(t *testing.T) {
	model := app.New(loadCatalog(t), &fakeKeepAwake{}, time.Now, app.NormalSpeed, app.QuickBrew)
	if screen := model.View().Content; screen != "" {
		t.Errorf("screen shows %q, want nothing", screen)
	}
}

func TestCountdownIsRightAfterTheLaptopHasSlept(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.serve()
	session.wait(50 * time.Minute)
	session.assertShows("8:47")
}

func TestWallClockCountsTimeTheLaptopSpentAsleep(t *testing.T) {
	// Go prints "m=" for times that carry the monotonic clock, which stops
	// while a Mac sleeps.
	if printedTime := app.WallClock().String(); strings.Contains(printedTime, "m=") {
		t.Errorf("wall clock %q carries a monotonic reading", printedTime)
	}
}

func TestFastForwardMakes18GramsLastAbout59Seconds(t *testing.T) {
	session := startSession(t, app.FastForwardSpeed)
	session.serve()
	session.assertShows("0:59")
	session.wait(58 * time.Second)
	session.assertAwake()
	session.wait(time.Second)
	session.assertAsleep()
}

func TestSmallWindowAsksForABiggerOne(t *testing.T) {
	for _, size := range []tea.WindowSizeMsg{{Width: 79, Height: 24}, {Width: 80, Height: 23}} {
		session := startSession(t, app.NormalSpeed)
		session.send(size)
		session.assertShows("bigger window", "80x24")
		session.serve()
		if session.keepAwake.running {
			t.Errorf("%dx%d: a cup was served in a window too small to show it", size.Width, size.Height)
		}
	}
}

func TestEveryScreenFitsIn80x24(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.assertFits()
	session.press(enter)
	for range 5 {
		session.press(right, down)
		session.assertFits()
	}
	session.press(enter)
	session.assertFits()
	session.press(space)
	session.assertFits()
	session.waitBrewClock(10 * time.Second)
	session.press(space)
	session.assertFits()
	session.waitBrewClock(20 * time.Minute)
	session.assertFits()
	session.press(space)
	session.waitBrewClock(20 * time.Minute)
	session.assertFits()
	session.press(space)
	session.assertFits()
	session.waitBrewClock(30 * time.Second)
	session.assertFits()
	session.press(enter)
	session.assertFits()
	session.press(enter)
	session.assertFits()
	session.press(enter)
	session.assertAwake()
	session.assertFits()
}

func TestMacIsDrawnStraight(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.assertStraight()
	session.serve()
	session.assertStraight()
}

func TestMacStaysAsleepWhenCaffeinateDoesNotStart(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.keepAwake.startError = errors.New("no caffeinate here")
	session.serve()
	session.assertAsleep()
	session.assertShows("no caffeinate here")
}

func TestQuitKeys(t *testing.T) {
	for _, key := range []tea.KeyPressMsg{{Code: 'q', Text: "q"}, {Code: 'c', Mod: tea.ModCtrl}} {
		session := startSession(t, app.NormalSpeed)
		cmd := session.send(key)
		if cmd == nil {
			t.Fatalf("%s does nothing, want quit", key)
		}
		if _, quits := cmd().(tea.QuitMsg); !quits {
			t.Errorf("%s does not quit", key)
		}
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

// fakeKeepAwake stands in for caffeinate.
type fakeKeepAwake struct {
	running    bool
	starts     int
	startError error
}

func (keepAwake *fakeKeepAwake) Start() error {
	if keepAwake.startError != nil {
		return keepAwake.startError
	}
	keepAwake.running = true
	keepAwake.starts++
	return nil
}

func (keepAwake *fakeKeepAwake) Stop() { keepAwake.running = false }

// session plays the app in an 80x24 window on a clock the test controls.
type session struct {
	t         *testing.T
	model     tea.Model
	keepAwake *fakeKeepAwake
	brewSpeed app.BrewSpeed
	now       time.Time
}

func startSession(t *testing.T, wearOffSpeed app.WearOffSpeed) *session {
	return startSessionWithBrewSpeed(t, wearOffSpeed, app.QuickBrew)
}

func startSessionWithBrewSpeed(t *testing.T, wearOffSpeed app.WearOffSpeed, brewSpeed app.BrewSpeed) *session {
	session := &session{t: t, keepAwake: &fakeKeepAwake{}, brewSpeed: brewSpeed, now: time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)}
	session.model = app.New(loadCatalog(t), session.keepAwake, func() time.Time { return session.now }, wearOffSpeed, brewSpeed)
	session.send(tea.WindowSizeMsg{Width: 80, Height: 24})
	return session
}

func (session *session) send(msg tea.Msg) tea.Cmd {
	model, cmd := session.model.Update(msg)
	session.model = model
	return cmd
}

func (session *session) press(keys ...rune) {
	for _, key := range keys {
		session.send(tea.KeyPressMsg{Code: key})
	}
}

// pressTimes presses one key again and again.
func (session *session) pressTimes(times int, key rune) {
	for range times {
		session.press(key)
	}
}

// serve brews the recipe that setup opens with, without pouring faults.
func (session *session) serve() {
	session.press(enter, enter)
	session.pourAndServe()
}

// pour pours 50 g for 18 g of coffee, waits, pours 250 g more and lets it draw
// down.
func (session *session) pour() {
	session.press(space)
	session.waitBrewClock(10 * time.Second)
	session.press(space)
	session.waitBrewClock(30 * time.Second)
	session.press(space)
	session.waitBrewClock(50 * time.Second)
	session.press(space)
	session.waitBrewClock(30 * time.Second)
}

func (session *session) pourAndServe() {
	session.pour()
	session.press(enter, enter, enter)
}

// waitBrewClock waits until the brew clock has moved by elapsed.
func (session *session) waitBrewClock(elapsed time.Duration) {
	session.wait(elapsed / time.Duration(session.brewSpeed))
}

func (session *session) wait(elapsed time.Duration) {
	session.now = session.now.Add(elapsed)
	session.send(app.Tick{})
}

func (session *session) assertShows(texts ...string) {
	session.t.Helper()
	screen := session.model.View().Content
	for _, text := range texts {
		if !strings.Contains(screen, text) {
			session.t.Errorf("screen does not show %q:\n%s", text, screen)
		}
	}
}

func (session *session) assertDoesNotShow(texts ...string) {
	session.t.Helper()
	screen := session.model.View().Content
	for _, text := range texts {
		if strings.Contains(screen, text) {
			session.t.Errorf("screen shows %q:\n%s", text, screen)
		}
	}
}

func (session *session) assertAwake() {
	session.t.Helper()
	session.assertShows("Awake for")
	if !session.keepAwake.running {
		session.t.Error("the mac is awake but caffeinate is not running")
	}
}

func (session *session) assertAsleep() {
	session.t.Helper()
	session.assertShows("asleep")
	if session.keepAwake.running {
		session.t.Error("the mac is asleep but caffeinate is still running")
	}
}

func (session *session) assertFits() {
	session.t.Helper()
	lines := strings.Split(session.model.View().Content, "\n")
	if len(lines) > 24 {
		session.t.Errorf("screen is %d lines tall, want at most 24", len(lines))
	}
	for _, line := range lines {
		if width := lipgloss.Width(line); width > 80 {
			session.t.Errorf("line is %d wide, want at most 80: %q", width, line)
		}
	}
}

// assertStraight checks that the left edge of the mac's display is one
// vertical line.
func (session *session) assertStraight() {
	session.t.Helper()
	edgeColumns := map[int]bool{}
	for line := range strings.Lines(session.model.View().Content) {
		if column := strings.Index(line, "|"); column >= 0 {
			edgeColumns[column] = true
		}
	}
	if len(edgeColumns) != 1 {
		session.t.Errorf("the left edge is in columns %v, want one column", edgeColumns)
	}
}
