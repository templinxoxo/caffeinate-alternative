package app_test

import (
	"testing"
	"time"

	"github.com/templinxoxo/caffeinate-alternative/internal/app"
)

func TestSetupOffersTheCoffeesAndGrinders(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.press(enter)
	session.assertShows("V60", "Yirgacheffe Yourself", "washed Ethiopian", "C40")
	session.press(right)
	session.assertShows("Legacy Monolith", "natural Brazilian")
	session.press(right)
	session.assertShows("Yirgacheffe Yourself")
	session.press(left)
	session.assertShows("Legacy Monolith")
	session.press(down, right)
	session.assertShows("ZP6", "Suits clarity")
	session.press(right)
	session.assertShows("Ode 2", "Suits body")
}

func TestSetupDoesNotAskForWater(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.press(enter)
	session.assertDoesNotShow("300 g")
	session.press(up)
	session.assertShows("‹ 18 g ›")
}

func TestOde2DialGoesFrom5Point2To6(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.press(enter, down, right, right, down)
	session.pressTimes(12, right)
	for _, setting := range []string{"‹ 5 ›", "‹ 5.1 ›", "‹ 5.2 ›", "‹ 6 ›"} {
		session.assertShows(setting)
		session.press(right)
	}
}

func TestEachGrinderKeepsItsSetting(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.press(enter, down, down)
	session.pressTimes(25, right)
	session.assertShows("26 clicks")
	session.press(up, right)
	session.assertDoesNotShow("26 clicks")
	session.press(left)
	session.assertShows("26 clicks")
}

func TestChoicesStopAtTheirLimits(t *testing.T) {
	choices := []struct {
		name                         string
		rowsDown                     int
		wantStart, wantLow, wantHigh string
	}{
		{"grind", 2, "‹ 1 click ›", "‹ 1 click ›", "‹ 40 clicks ›"},
		{"temperature", 3, "‹ 100°C ›", "‹ 60°C ›", "‹ 100°C ›"},
		{"dose", 4, "‹ 18 g ›", "‹ 10 g ›", "‹ 40 g ›"},
	}
	for _, choice := range choices {
		t.Run(choice.name, func(t *testing.T) {
			session := startSession(t, app.NormalSpeed)
			session.press(enter)
			session.pressTimes(choice.rowsDown, down)
			session.assertShows(choice.wantStart)
			session.pressTimes(100, left)
			session.assertShows(choice.wantLow)
			session.pressTimes(100, right)
			session.assertShows(choice.wantHigh)
		})
	}
}

func TestTemperatureMovesByHalfADegree(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.press(enter, down, down, down, left)
	session.assertShows("99.5°C")
}

func TestWorkedExample2OnScreen(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.press(enter, down, down)
	session.pressTimes(32, right)
	session.press(down)
	session.pressTimes(6, left)
	session.assertShows("33 clicks", "97°C")
	session.press(enter)
	session.pourAndServe()
	session.assertAwake()
	session.assertShows("Score 60", "brown", "sour, bitter", "132 mg", "51:45")
}

func TestAPerfectCupHasNoSymptoms(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.press(enter, down, down)
	session.pressTimes(25, right)
	session.press(down)
	session.pressTimes(14, left)
	session.press(enter)
	session.pourAndServe()
	session.assertShows("Score 100", "bergamot, apricot, self-doubt")
	session.assertDoesNotShow("sour", "bitter", "weak", "heavy")
}

func TestEscLeavesSetupWithoutServing(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.press(enter, esc)
	session.assertAsleep()
	session.assertShows("mmf. coffee.")
}

func TestSetupRemembersTheLastRecipe(t *testing.T) {
	session := startSession(t, app.NormalSpeed)
	session.press(enter, right, enter)
	session.pourAndServe()
	session.press(enter)
	session.assertShows("Legacy Monolith")
}

func TestSetupShowsTheMacFallingAsleep(t *testing.T) {
	session := startSession(t, app.FastForwardSpeed)
	session.serve()
	session.press(enter)
	session.assertAwake()
	session.wait(59 * time.Second)
	session.assertAsleep()
	session.assertShows("Grinder")
}
