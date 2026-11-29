package figfont

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

func mustParse(t *testing.T, path string) *Font {
	t.Helper()
	f, err := ParseFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestParseHeader(t *testing.T) {
	cases := []struct {
		path      string
		hardblank rune
		layout    int
		dir       int
		toilet    bool
	}{
		{"testdata/tiny.flf", '$', 0, 0, false},
		{"testdata/tiny-zipped.flf", '$', 0, 0, false},
		{"testdata/tiny.tlf", 0x7F, 0, 0, true},
		{"testdata/tiny-rtl.flf", '$', 0, 1, false},
	}
	for _, c := range cases {
		f := mustParse(t, c.path)
		if f.Hardblank != c.hardblank || f.Layout != c.layout || f.PrintDirection != c.dir || f.Toilet != c.toilet || f.Height != 2 {
			t.Errorf("%s: got %+v", c.path, f)
		}
	}
}

func TestRender(t *testing.T) {
	cases := []struct {
		path, text string
		width      int
		want       []string
	}{
		{"testdata/tiny.flf", "ab", 0, []string{"a|b|", "a|b|"}},
		{"testdata/tiny.flf", "a b", 0, []string{"a| b|", "a| b|"}},
		{"testdata/tiny-zipped.flf", "ab", 0, []string{"a|b|", "a|b|"}},
		{"testdata/tiny-rtl.flf", "ab", 0, []string{"b|a|", "b|a|"}},
		{"testdata/tiny.tlf", "a☺", 0, []string{"a█:)", "a█()"}},
		{"testdata/tiny-utf8.flf", "ab cd", 7, []string{"a█b█", "a█b█", "c█d█", "c█d█"}}, // UTF-8 flf: █ is one column
		{"testdata/tiny.flf", "aéb", 0, []string{"a|b|", "a|b|"}},                        // missing char renders empty
		{"testdata/tiny.flf", "ab cd", 5, []string{"a|b|", "a|b|", "c|d|", "c|d|"}},
		{"testdata/tiny.flf", "abcd", 5, []string{"a|b|", "a|b|", "c|d|", "c|d|"}},
		{"testdata/tiny.flf", "", 0, nil},
	}
	for _, c := range cases {
		got := mustParse(t, c.path).Render(c.text, c.width)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s %q w=%d: got %q, want %q", c.path, c.text, c.width, got, c.want)
		}
	}
}

func TestCenter(t *testing.T) {
	lines := []string{"ab", "abcd", "x", "x"}
	want := []string{"   ab", "   abcd", "    x", "    x"}
	if got := Center(lines, 2, 10, 0); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestRight(t *testing.T) {
	lines := []string{"ab", "abcd", "x", "x"}
	want := []string{"      ab", "      abcd", "         x", "         x"}
	if got := Right(lines, 2, 10, 0); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestAlignByInk(t *testing.T) {
	cases := []struct {
		name   string
		lines  []string
		height int
		width  int
		fill   rune
		place  func([]string, int, int, rune) []string
		want   []string
	}{
		{"center ignores a shared leading margin", []string{"  ab", "  abcd"}, 2, 10, 0, Center, []string{"   ab", "   abcd"}},
		{"center pulls left past the margin", []string{"    ab"}, 1, 4, 0, Center, []string{" ab"}},
		{"center treats the fill as blank", []string{"____ab", "____x_"}, 2, 10, '_', Center, []string{"____ab", "____x_"}},
		{"center counts the fill as ink without a fill", []string{"____ab", "____x_"}, 2, 10, 0, Center, []string{"  ____ab", "  ____x_"}},
		{"right ignores trailing blanks and keeps the width", []string{"ab  ", "x   "}, 2, 10, 0, Right, []string{"        ab", "        x "}},
		{"a blank block stays put", []string{"   ", ""}, 2, 10, 0, Center, []string{"   ", ""}},
	}
	for _, c := range cases {
		if got := c.place(c.lines, c.height, c.width, c.fill); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestFillBlocks(t *testing.T) {
	cases := []struct {
		name  string
		lines []string
		width int
		want  []string
	}{
		{"margins and padding to the width", []string{"  ab ", " x"}, 8, []string{"__ab____", "_x______"}},
		{"inner spaces stay", []string{"a b"}, 5, []string{"a b__"}},
		{"a blank row fills", []string{"   "}, 4, []string{"____"}},
		{"unbounded fills to the block's widest row", []string{"  ab ", " x", "y"}, 0, []string{"__ab_", "_x___", "y"}},
	}
	for _, c := range cases {
		if got := FillBlocks(c.lines, 2, c.width, '_'); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestFillChar(t *testing.T) {
	for path, want := range map[string]rune{
		"testdata/slant-relief.flf": '_',
		"testdata/tiny.flf":         0,
		"testdata/tiny.tlf":         0,
	} {
		if got := mustParse(t, path).Fill; got != want {
			t.Errorf("%s: Fill = %q, want %q", path, got, want)
		}
	}
	for space, want := range map[string]rune{
		"_$@\n$_@@": '_', // on every row, beside hardblanks
		"$$@\n__@@": 0,   // an underline on one row
		"_=@\n__@@": 0,   // two characters
	} {
		f, err := Parse([]byte("flf2a$ 2 1 4 -1 0\n" + space + "\n"))
		if err != nil {
			t.Fatal(err)
		}
		if f.Fill != want {
			t.Errorf("space glyph %q: Fill = %q, want %q", space, f.Fill, want)
		}
	}
}

// TestSlantReliefCentredFilled checks "jnaO herdr theme" centred and filled
// at width 97 against the owner's hand-adjusted first block.
func TestSlantReliefCentredFilled(t *testing.T) {
	f := mustParse(t, "testdata/slant-relief.flf")
	const width = 97
	got := FillBlocks(Center(f.Render("jnaO herdr theme", width), f.Height, width, f.Fill), f.Height, width, f.Fill)
	if len(got) != 3*f.Height {
		t.Fatalf("got %d rows, want %d", len(got), 3*f.Height)
	}
	for i, row := range got {
		if n := len([]rune(row)); n != width || strings.ContainsRune(row, ' ') {
			t.Errorf("row %d: %d columns, spaces %v: %q", i, n, strings.ContainsRune(row, ' '), row)
		}
	}
	data, err := os.ReadFile("testdata/slant-relief-jnaO.txt")
	if err != nil {
		t.Fatal(err)
	}
	// The owner's block splits its spare 43 columns 20/23; Center splits them 21/22.
	var want []string
	for _, row := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		want = append(want, "_"+row[:len(row)-1])
	}
	if !reflect.DeepEqual(got[:f.Height], want) {
		t.Errorf("first block:\n%s\nwant:\n%s", strings.Join(got[:f.Height], "\n"), strings.Join(want, "\n"))
	}
}

func TestParseSkipsBOM(t *testing.T) {
	data, err := os.ReadFile("testdata/tiny.flf")
	if err != nil {
		t.Fatal(err)
	}
	f, err := Parse(append([]byte("\xEF\xBB\xBF"), data...))
	if err != nil {
		t.Fatal(err)
	}
	if got := f.Render("ab", 0); !reflect.DeepEqual(got, []string{"a|b|", "a|b|"}) {
		t.Fatalf("got %q", got)
	}
}

func TestParseRejectsNonFont(t *testing.T) {
	if _, err := Parse([]byte("hello\nworld\n")); err == nil {
		t.Fatal("expected error")
	}
}

func TestStrtol(t *testing.T) {
	cases := map[string]int64{"196": 196, "0x263A x": 0x263A, "0177": 127, "-5": -5, "  42 n": 42}
	for in, want := range cases {
		if got, ok := strtol([]byte(in)); !ok || got != want {
			t.Errorf("strtol(%q) = %d, %v", in, got, ok)
		}
	}
	if _, ok := strtol([]byte("nope")); ok {
		t.Error("expected no number")
	}
}

func TestTrim(t *testing.T) {
	got := Trim([]string{"  ", "    ab  ", "", "  abcd", "   c ", ""})
	want := []string{"  ab", "", "abcd", " c"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Trim = %q, want %q", got, want)
	}
	if _, top, left := TrimBlock([]string{"  ", "    ab  ", "", "  abcd", "   c ", ""}); top != 1 || left != 2 {
		t.Fatalf("TrimBlock offsets = %d, %d, want 1, 2", top, left)
	}
}
