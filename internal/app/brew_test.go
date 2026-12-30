package app_test

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/templinxoxo/caffeinate-alternative/internal/app"
)

func TestBrewGoesThroughEveryPhase(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.press(enter, enter)
	session.assertShows("Ready to pour", "0 g", "0:00")
	session.press(space)
	session.assertShows("Pouring the bloom")
	session.waitBrewClock(10 * time.Second)
	session.assertShows("50 g", "0:10")
	session.press(space)
	session.assertShows("Blooming")
	session.waitBrewClock(30 * time.Second)
	session.assertShows("Blooming", "50 g", "0:40")
	session.press(space)
	session.assertShows("Pouring the rest")
	session.waitBrewClock(20 * time.Second)
	session.press(space)
	session.assertShows("Drawing down", "150 g", "1:00")
	session.press(space)
	session.assertShows("Pouring the rest")
	session.waitBrewClock(30 * time.Second)
	session.press(space)
	session.assertShows("Drawing down", "300 g")
	session.waitBrewClock(29 * time.Second)
	session.press(enter)
	session.assertShows("Drawing down")
	session.waitBrewClock(time.Second)
	session.assertShows("Draw down finished")
	session.press(enter)
	session.assertShows("Ready to decant")
	session.press(enter)
	session.assertShows("Ready to serve")
	session.assertAsleep()
	session.press(enter)
	session.assertAwake()
}

func TestAShortPourCanBeToppedUpUntilDecanting(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.press(enter, enter, space)
	session.waitBrewClock(10 * time.Second)
	session.press(space)
	session.waitBrewClock(30 * time.Second)
	session.press(space)
	session.waitBrewClock(20 * time.Second)
	session.press(space)
	session.waitBrewClock(30 * time.Second)
	session.assertShows("Draw down finished", "150 g")
	session.press(space)
	session.waitBrewClock(10 * time.Second)
	session.press(space)
	session.assertShows("Drawing down", "200 g")
}

func TestOnePourCanBeDecantedOnceItHasDrawnDown(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.press(enter, enter, space)
	session.waitBrewClock(60 * time.Second)
	session.press(space, enter)
	session.assertShows("Blooming")
	session.assertDoesNotShow("take it off")
	session.waitBrewClock(30 * time.Second)
	session.assertShows("Blooming", "enter  take it off")
	session.press(enter)
	session.assertShows("Ready to decant")
}

func TestNoWaterGoesInOnceTheDripperIsOff(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.press(enter, enter)
	session.pour()
	session.press(enter, space)
	session.assertShows("Ready to decant", "300 g")
	session.assertDoesNotShow("Clock", "Flow")
}

func TestTheBloomIsFullUntilItIsTimeToPourAgain(t *testing.T) {
	const fullDome, flatDome = ".' o O '.", "_.-'''-._"
	session := startSession(t, app.NormalSpeed)
	session.press(enter, enter, space)
	session.assertShows(fullDome)
	session.waitBrewClock(10 * time.Second)
	session.press(space)
	session.assertShows(fullDome)
	session.waitBrewClock(19 * time.Second)
	session.assertShows("0:29", fullDome)
	session.waitBrewClock(time.Second)
	session.assertShows("0:30", flatDome)
	session.assertDoesNotShow(fullDome)
}

func TestTheKettleBaseStaysRightOfTheDripper(t *testing.T) {
	const dripperAndBase = "'---------'           [__________(o)__]"
	session := startSession(t, app.NormalSpeed)
	session.press(enter, enter)
	session.assertShows(dripperAndBase)
	session.press(space)
	session.assertShows(dripperAndBase)
}

func TestTheClockWaitsForTheFirstPour(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.press(enter, enter)
	session.wait(time.Hour)
	session.assertShows("0:00", "0 g")
}

func TestUpAndDownChangeTheFlow(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.press(enter, enter)
	session.assertShows("5 g/s")
	session.press(space)
	session.waitBrewClock(4 * time.Second)
	session.press(up, up, up)
	session.assertShows("8 g/s", "20 g")
	session.waitBrewClock(2 * time.Second)
	session.assertShows("36 g")
	session.pressTimes(20, up)
	session.assertShows("10 g/s")
	session.pressTimes(20, down)
	session.assertShows("2 g/s", "36 g")
}

func TestSameBrewClockTimesGiveTheSameCupAtBothSpeeds(t *testing.T) {
	for _, brewSpeed := range []app.BrewSpeed{app.QuickBrew, app.RealtimeBrew} {
		session := startSessionWithBrewSpeed(t, app.NormalSpeed, brewSpeed)
		session.press(enter, down, down)
		session.pressTimes(25, right)
		session.press(down)
		session.pressTimes(14, left)
		session.press(enter, space)
		session.waitBrewClock(6 * time.Second) // 30 g: too light
		session.press(space)
		session.waitBrewClock(54 * time.Second) // 1:00: too long
		session.press(space)
		session.waitBrewClock(54 * time.Second) // 270 g
		session.press(space)
		session.waitBrewClock(75 * time.Second)
		session.press(space)
		session.waitBrewClock(12 * time.Second) // 60 g, ends at 3:21: 7 points
		session.press(space)
		session.waitBrewClock(30 * time.Second)
		session.press(enter, enter, enter)
		session.assertAwake()
		// 360 g is a strength of 5: 10 points. 100 - 10 - 10 - 7 - 10, too low for a bonus.
		session.assertShows("Score 63", "weak, sour, bitter")
	}
}

func TestQuickBrewIsFourTimesFaster(t *testing.T) {
	for brewSpeed, wantClock := range map[app.BrewSpeed]string{app.QuickBrew: "0:40", app.RealtimeBrew: "0:10"} {
		session := startSessionWithBrewSpeed(t, app.NormalSpeed, brewSpeed)
		session.press(enter, enter, space)
		session.wait(10 * time.Second)
		session.assertShows(wantClock)
	}
}

func TestEnterDoesNothingWhilePouring(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.press(enter, enter, enter)
	session.assertShows("Ready to pour")
	session.press(space, enter)
	session.assertShows("Pouring the bloom")
}

func TestAHeldKeyCountsAsOneTap(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.press(enter, enter, space)
	for range 101 {
		session.send(tea.KeyPressMsg{Code: space, IsRepeat: true})
	}
	session.assertShows("Pouring the bloom")
}

func TestATapTooQuickToWeighIsNotAPour(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.press(enter, enter, space, space)
	session.assertShows("Ready to pour", "0:00")
	session.press(space)
	session.waitBrewClock(10 * time.Second)
	session.press(space, space, space)
	session.assertShows("Blooming", "50 g")
}

func TestAWindowThatGetsTooSmallStopsTheWater(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.press(enter, enter, space)
	session.waitBrewClock(10 * time.Second)
	session.send(tea.WindowSizeMsg{Width: 60, Height: 24})
	session.waitBrewClock(20 * time.Second)
	session.send(tea.WindowSizeMsg{Width: 80, Height: 24})
	session.assertShows("Blooming", "50 g", "0:30")
}

func TestEscThrowsTheBrewAwayAndKeepsTheRecipe(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.press(enter, right, enter, space)
	session.waitBrewClock(10 * time.Second)
	session.press(esc)
	session.assertShows("Legacy Monolith", "Grinder")
	session.press(enter)
	session.assertShows("Ready to pour", "0 g", "0:00")
	session.assertAsleep()
}

func TestMacCanFallAsleepWhileBrewing(t *testing.T) {
	session := startSession(t, app.FastForwardSpeed)
	session.serve()
	session.press(enter, enter)
	session.assertAwake()
	session.wait(59 * time.Second)
	session.assertAsleep()
	session.assertShows("Ready to pour")
}
