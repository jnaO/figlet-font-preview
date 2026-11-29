package tui

import (
	"bytes"
	"context"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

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
		applyTheme(c.theme)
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
	light := New(cat, "ab", 0, true, ThemeLight).state.Paint.Floor
	if want := (paint.Floor{Ratio: 3, Theme: paint.RGB{R: 0xEE, G: 0xF0, B: 0xF6}}); light != want {
		t.Errorf("light: Floor = %+v, want %+v", light, want)
	}
	if dark := New(cat, "ab", 0, true, ThemeDark).state.Paint.Floor; dark != (paint.Floor{}) {
		t.Errorf("dark: Floor = %+v, want none", dark)
	}
}

// collector is a Bubble Tea model that keeps every message after Init and
// quits once it has n.
type collector struct {
	n    int
	msgs []tea.Msg
}

func (c collector) Init() tea.Cmd { return nil }
func (c collector) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	c.msgs = append(c.msgs, msg)
	if len(c.msgs) == c.n {
		return c, tea.Quit
	}
	return c, nil
}
func (c collector) View() string { return "" }

// parsed feeds input through Bubble Tea's own input reader and returns the
// first n messages it produces.
func parsed(t *testing.T, input string, n int) []tea.Msg {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	p := tea.NewProgram(collector{n: n}, tea.WithInput(strings.NewReader(input)), tea.WithOutput(io.Discard), tea.WithoutRenderer(), tea.WithContext(ctx))
	final, err := p.Run()
	if err != nil {
		t.Fatalf("program: %v", err)
	}
	return final.(collector).msgs
}

func TestSchemeReportThroughBubbleTea(t *testing.T) {
	msgs := parsed(t, "\x1b[?997;2n\x1b[?997;1nx", 3)
	for i, want := range []struct{ dark, ok bool }{{false, true}, {true, true}, {false, false}} {
		dark, ok := schemeReport(msgs[i])
		if dark != want.dark || ok != want.ok {
			t.Errorf("msg %d (%#v): schemeReport = %v, %v; want %v, %v", i, msgs[i], dark, ok, want.dark, want.ok)
		}
	}
	if k, isKey := msgs[2].(tea.KeyMsg); !isKey || k.String() != "x" {
		t.Errorf("the key after the reports arrived as %#v", msgs[2])
	}
}

func TestLiveThemeSwitch(t *testing.T) {
	prev := lipgloss.HasDarkBackground()
	t.Cleanup(func() { lipgloss.SetHasDarkBackground(prev) })
	reports := parsed(t, "\x1b[?997;2n\x1b[?997;1n", 2)
	light, dark := reports[0], reports[1]
	lightTint := paint.RGB{R: 0xEE, G: 0xF0, B: 0xF6}
	cat := testModel(t, 1).cat

	lipgloss.SetHasDarkBackground(true)
	m := New(cat, "ab", 0, true, ThemeAuto)
	next, _ := m.Update(light)
	m = next.(Model)
	if lipgloss.HasDarkBackground() {
		t.Fatal("auto: a light report should switch lipgloss to light")
	}
	if want := (paint.Floor{Ratio: lightFloor, Theme: lightTint}); m.state.Paint.Floor != want {
		t.Errorf("auto light: Floor = %+v, want %+v", m.state.Paint.Floor, want)
	}
	if bg := m.state.Paint.Background; bg.From != lightTint || bg.To != (paint.RGB{R: 255, G: 255, B: 255}) {
		t.Errorf("auto light: untouched sliders should follow the seed, got %v → %v", bg.From, bg.To)
	}
	m.state.Paint.Background.From = paint.RGB{R: 1, G: 2, B: 3}
	next, _ = m.Update(dark)
	m = next.(Model)
	if !lipgloss.HasDarkBackground() || m.state.Paint.Floor != (paint.Floor{}) {
		t.Errorf("auto dark: dark %v, Floor %+v", lipgloss.HasDarkBackground(), m.state.Paint.Floor)
	}
	if m.state.Paint.Background.From != (paint.RGB{R: 1, G: 2, B: 3}) {
		t.Error("auto dark: a slider the user moved should stay")
	}

	for _, pinned := range []Theme{ThemeDark, ThemeLight} {
		m := New(cat, "ab", 0, true, pinned)
		before := m.state.Paint
		for _, r := range []tea.Msg{light, dark} {
			next, _ := m.Update(r)
			m = next.(Model)
		}
		if lipgloss.HasDarkBackground() != (pinned == ThemeDark) || m.state.Paint != before {
			t.Errorf("%v: reports must be ignored", pinned)
		}
	}
}

func TestSchemeReportsMode(t *testing.T) {
	var out bytes.Buffer
	termOut = &out
	t.Cleanup(func() { termOut = os.Stdout })
	cat := testModel(t, 1).cat
	for _, c := range []struct {
		theme Theme
		on    string
		exit  string
	}{
		{ThemeAuto, "\x1b[?2031h", "\x1b[?2031l"},
		{ThemeLight, "", ""},
		{ThemeDark, "", ""},
	} {
		out.Reset()
		if cmd := New(cat, "ab", 0, true, c.theme).enableSchemeReports(); cmd != nil {
			cmd()
		}
		if out.String() != c.on {
			t.Errorf("%v: enable wrote %q, want %q", c.theme, out.String(), c.on)
		}
		if got := ExitSequence(c.theme); got != c.exit {
			t.Errorf("%v: ExitSequence = %q, want %q", c.theme, got, c.exit)
		}
	}
}
