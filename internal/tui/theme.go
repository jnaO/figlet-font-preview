package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Theme selects which variant of the adaptive colours in styles.go is used.
type Theme int

const (
	ThemeAuto  Theme = iota // lipgloss's detection: the OSC 11 reply, then COLORFGBG, else dark
	ThemeLight              // the Light variants
	ThemeDark               // the Dark variants
)

var themeNames = [...]string{"auto", "light", "dark"}

func (t Theme) String() string { return themeNames[t] }

// ParseTheme parses auto, light or dark, ignoring case; "" is auto.
func ParseTheme(s string) (Theme, error) {
	if s == "" {
		return ThemeAuto, nil
	}
	for i, n := range themeNames {
		if strings.EqualFold(s, n) {
			return Theme(i), nil
		}
	}
	return ThemeAuto, fmt.Errorf("theme %q: want auto, light or dark", s)
}

// ApplyTheme sets the default lipgloss renderer's background to t. Call it
// before New, which reads the background for themeSeed. ThemeAuto leaves the
// renderer's detection in place.
func ApplyTheme(t Theme) {
	switch t {
	case ThemeLight:
		lipgloss.SetHasDarkBackground(false)
	case ThemeDark:
		lipgloss.SetHasDarkBackground(true)
	}
}
