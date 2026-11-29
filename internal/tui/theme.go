package tui

import (
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/jnaO/figlet-font-preview/internal/paint"
)

// Colour-scheme reports (DEC private mode 2031): while the mode is set, a
// terminal that supports it sends CSI ? 997 ; 1 n when its colour scheme
// turns dark and CSI ? 997 ; 2 n when it turns light.
const (
	schemeReportsOn  = "\x1b[?2031h"
	schemeReportsOff = "\x1b[?2031l"
)

// termOut is the terminal New's program writes mode changes to.
var termOut io.Writer = os.Stdout

// enableSchemeReports returns a command that sets mode 2031, or nil when the
// theme is pinned.
func (m Model) enableSchemeReports() tea.Cmd {
	if !m.liveTheme {
		return nil
	}
	return func() tea.Msg {
		io.WriteString(termOut, schemeReportsOn)
		return nil
	}
}

// ExitSequence is what to write to the terminal after the program for theme
// t has exited: the reset of mode 2031 for ThemeAuto, else nothing.
func ExitSequence(t Theme) string {
	if t == ThemeAuto {
		return schemeReportsOff
	}
	return ""
}

// schemeReport reports whether msg is a colour-scheme report and, if so,
// whether it says dark. Bubble Tea v1.3.10 delivers CSI sequences it does
// not know as its unexported unknownCSISequenceMsg, a []byte holding the
// whole sequence; TestSchemeReportThroughBubbleTea pins that.
func schemeReport(msg tea.Msg) (dark, ok bool) {
	v := reflect.ValueOf(msg)
	if !v.IsValid() || v.Kind() != reflect.Slice || v.Type().Elem().Kind() != reflect.Uint8 ||
		v.Type().PkgPath() != "github.com/charmbracelet/bubbletea" || v.Type().Name() != "unknownCSISequenceMsg" {
		return false, false
	}
	switch string(v.Bytes()) {
	case "\x1b[?997;1n":
		return true, true
	case "\x1b[?997;2n":
		return false, true
	}
	return false, false
}

// setDark switches the adaptive colours, the rainbow's contrast floor and
// sliders still at the old theme seed to the dark or light theme.
func (m *Model) setDark(dark bool) {
	oldFrom, oldTo := themeSeed()
	lipgloss.SetHasDarkBackground(dark)
	m.themePaint(oldFrom, oldTo)
	m.refreshPreview(false)
	if m.help.open {
		m.syncHelp()
	}
}

// themePaint sets the paint's theme-dependent parts for lipgloss's current
// background: From and To when they equal oldFrom and oldTo, and the floor
// (lightFloor on the tint when light, none when dark).
func (m *Model) themePaint(oldFrom, oldTo paint.RGB) {
	p := &m.state.Paint
	from, to := themeSeed()
	if p.Background.From == oldFrom && p.Background.To == oldTo {
		p.Background.From, p.Background.To = from, to
	}
	p.Floor = paint.Floor{}
	if !lipgloss.HasDarkBackground() {
		p.Floor = paint.Floor{Ratio: lightFloor, Theme: from}
	}
}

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

// applyTheme sets the default lipgloss renderer's background to t. ThemeAuto
// leaves the renderer's detection in place.
func applyTheme(t Theme) {
	switch t {
	case ThemeLight:
		lipgloss.SetHasDarkBackground(false)
	case ThemeDark:
		lipgloss.SetHasDarkBackground(true)
	}
}
