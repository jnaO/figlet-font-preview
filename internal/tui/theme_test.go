package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"

	"github.com/jnaO/figlet-font-preview/internal/paint"
)

func TestParseTheme(t *testing.T) {
	for s, want := range map[string]Theme{"auto": ThemeAuto, "": ThemeAuto, "light": ThemeLight, "Dark": ThemeDark} {
		got, err := ParseTheme(s)
		if err != nil || got != want {
			t.Errorf("%q: got %v, %v; want %v", s, got, err, want)
		}
		if s != "" && !strings.EqualFold(got.String(), s) {
			t.Errorf("%v.String() = %q, want %q", got, got.String(), s)
		}
	}
	if _, err := ParseTheme("blue"); err == nil {
		t.Error("blue should not parse")
	}
}

func TestApplyTheme(t *testing.T) {
	prev := lipgloss.HasDarkBackground()
	t.Cleanup(func() { lipgloss.SetHasDarkBackground(prev) })
	trueColour(t)
	for _, c := range []struct {
		theme    Theme
		tint     string
		to       paint.RGB
		matchRGB string
	}{
		{ThemeLight, "#EEF0F6", paint.RGB{R: 255, G: 255, B: 255}, "38;2;210;15;"},
		{ThemeDark, "#323846", paint.RGB{}, "38;2;249;226;"},
	} {
		ApplyTheme(c.theme)
		from, to := themeSeed()
		if want, _ := paint.ParseHex(c.tint); from != want || to != c.to {
			t.Errorf("%v: themeSeed = %v, %v; want %v, %v", c.theme, from, to, want, c.to)
		}
		if got := styles.match.Render("x"); !strings.Contains(got, c.matchRGB) {
			t.Errorf("%v: match renders %q, want colour %s", c.theme, got, c.matchRGB)
		}
	}
}

func TestThemeSetsFloor(t *testing.T) {
	prev := lipgloss.HasDarkBackground()
	t.Cleanup(func() { lipgloss.SetHasDarkBackground(prev) })
	cat := testModel(t, 1).cat
	ApplyTheme(ThemeLight)
	light := New(cat, "ab", 0, true).state.Paint.Floor
	if want := (paint.Floor{Ratio: 3, Theme: paint.RGB{R: 0xEE, G: 0xF0, B: 0xF6}}); light != want {
		t.Errorf("light: Floor = %+v, want %+v", light, want)
	}
	ApplyTheme(ThemeDark)
	if dark := New(cat, "ab", 0, true).state.Paint.Floor; dark != (paint.Floor{}) {
		t.Errorf("dark: Floor = %+v, want none", dark)
	}
}
