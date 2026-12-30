package catalog

import (
	"fmt"
	"strconv"
	"strings"
)

// Clicks is a grind setting counted in the grinder's smallest steps from zero.
// More clicks grind coarser.
type Clicks int

// Grinder is a grinder and the settings on its dial.
type Grinder struct {
	Name             string
	Suits            Style
	StepsPerNumber   int
	Minimum, Maximum Clicks
}

// FormatSetting writes a setting as it reads on the grinder: "5.2" is number 5,
// second step.
func (grinder Grinder) FormatSetting(setting Clicks) string {
	number, step := int(setting)/grinder.StepsPerNumber, int(setting)%grinder.StepsPerNumber
	if step == 0 {
		return strconv.Itoa(number)
	}
	return fmt.Sprintf("%d.%d", number, step)
}

// ParseSetting reads what FormatSetting writes. It refuses settings that the
// grinder does not have, such as 5.3 when it has three steps per number.
func (grinder Grinder) ParseSetting(text string) (Clicks, error) {
	numberText, stepText, hasStep := strings.Cut(text, ".")
	if !hasStep {
		stepText = "0"
	}
	number, numberErr := strconv.Atoi(numberText)
	step, stepErr := strconv.Atoi(stepText)
	setting := Clicks(number*grinder.StepsPerNumber + step)
	if numberErr != nil || stepErr != nil || setting < 0 || grinder.FormatSetting(setting) != text {
		return 0, fmt.Errorf("%q is not a setting of the %s", text, grinder.Name)
	}
	return setting, nil
}
