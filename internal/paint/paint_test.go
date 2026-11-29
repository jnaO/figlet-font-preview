package paint

import (
	"math"
	"testing"
)

func TestHexRoundTrip(t *testing.T) {
	c := RGB{0x32, 0x38, 0x46}
	if c.Hex() != "#323846" {
		t.Fatalf("Hex = %s", c.Hex())
	}
	got, err := ParseHex("#323846")
	if err != nil || got != c {
		t.Fatalf("ParseHex = %v, %v", got, err)
	}
	if _, err := ParseHex("#12345"); err == nil {
		t.Fatal("short hex accepted")
	}
}

func TestLerpClamps(t *testing.T) {
	a, b := RGB{0, 0, 0}, RGB{255, 100, 10}
	if Lerp(a, b, -1) != a || Lerp(a, b, 2) != b {
		t.Fatal("Lerp does not clamp t")
	}
	if got := Lerp(a, b, .5); got != (RGB{128, 50, 5}) {
		t.Fatalf("Lerp(.5) = %v", got)
	}
}

// sin(0.05·20) = 0.841 → R 234; the other channels are phase-shifted by 2π/3.
func TestDefaultRainbow(t *testing.T) {
	r := DefaultRainbow
	if got := r.At(0, 0).Hex(); got != "#ea850f" {
		t.Fatalf("At(0,0) = %s", got)
	}
	if r.At(0, 0) == r.At(1, 0) {
		t.Fatal("adjacent rows share a colour")
	}
	if r.At(0, 7) != r.At(1, 0) {
		t.Fatal("Spread runes along a row should equal one row down")
	}
}

func TestBackgroundModes(t *testing.T) {
	from, to := RGB{0, 0, 0}, RGB{200, 200, 200}
	if _, ok := (Background{Mode: Theme}).At(0, 0, 10, 4); ok {
		t.Fatal("Theme should defer to the front-end")
	}
	if c, _ := (Background{Mode: Solid, From: from, To: to}).At(9, 3, 10, 4); c != from {
		t.Fatalf("Solid = %v", c)
	}

	lin := Background{Mode: Linear, From: from, To: to}
	l, _ := lin.At(0, 0, 10, 4)
	r, _ := lin.At(9, 0, 10, 4)
	d, _ := lin.At(0, 3, 10, 4)
	if !(l.R < r.R) || d != l {
		t.Fatalf("angle 0 should run left to right only: %v %v %v", l, r, d)
	}
	lin.Angle = 90
	top, _ := lin.At(0, 0, 10, 4)
	bottom, _ := lin.At(0, 3, 10, 4)
	if !(top.R < bottom.R) {
		t.Fatalf("angle 90 should run top to bottom: %v %v", top, bottom)
	}

	rad := Background{Mode: Radial, From: from, To: to}
	centre, _ := rad.At(5, 2, 11, 5)
	corner, _ := rad.At(0, 0, 11, 5)
	if centre != from || corner != to {
		t.Fatalf("radial centre %v corner %v", centre, corner)
	}
}

// LinearVector's endpoints are where At's Linear formula gives t = 0 and 1.
func TestLinearVectorMatchesAt(t *testing.T) {
	for _, a := range []int{0, 45, 90, 135, 270} {
		b := Background{Angle: a}
		x1, y1, x2, y2 := b.LinearVector()
		dx, dy := x2-x1, y2-y1
		if l := dx*dx + dy*dy; l < .999 || l > 1.001 {
			t.Fatalf("angle %d: vector length² %v", a, l)
		}
		t0 := (x1-.5)*dx + (y1-.5)*dy + .5
		if t0 > 1e-9 || t0 < -1e-9 {
			t.Fatalf("angle %d: start point t = %v", a, t0)
		}
	}
}

func TestContrast(t *testing.T) {
	if got := Contrast(RGB{255, 255, 255}, RGB{}); math.Abs(got-21) > 1e-9 {
		t.Fatalf("white on black = %v, want 21", got)
	}
	if got := Contrast(RGB{}, RGB{255, 255, 255}); math.Abs(got-21) > 1e-9 {
		t.Fatalf("Contrast is not symmetric: %v", got)
	}
}

// hue returns c's HSV hue in degrees.
func hue(c RGB) float64 {
	r, g, b := float64(c.R), float64(c.G), float64(c.B)
	mx, mn := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	if mx == mn {
		return 0
	}
	var h float64
	switch mx {
	case r:
		h = math.Mod((g-b)/(mx-mn), 6)
	case g:
		h = (b-r)/(mx-mn) + 2
	default:
		h = (r-g)/(mx-mn) + 4
	}
	return math.Mod(h*60+360, 360)
}

func TestLegibleOnLight(t *testing.T) {
	for _, bg := range []RGB{{0xEE, 0xF0, 0xF6}, {255, 255, 255}} {
		for i := range 200 {
			c := Rainbow{Spread: 1, Freq: 2 * math.Pi / 200}.At(0, i)
			got := Legible(c, bg, 3)
			if r := Contrast(got, bg); r < 3 {
				t.Errorf("%s on %s: contrast %.2f < 3", got.Hex(), bg.Hex(), r)
			}
			if d := math.Abs(hue(got) - hue(c)); math.Min(d, 360-d) > 3 {
				t.Errorf("%s → %s: hue moved %.1f°", c.Hex(), got.Hex(), d)
			}
			if Contrast(c, bg) >= 3 && got != c {
				t.Errorf("%s already legible on %s, got %s", c.Hex(), bg.Hex(), got.Hex())
			}
		}
	}
	if c := (RGB{255, 255, 0}); Legible(c, RGB{0x32, 0x38, 0x46}, 3) != c {
		t.Error("a background darker than the colour must leave it alone")
	}
}

func TestStyleInk(t *testing.T) {
	tint := RGB{0xEE, 0xF0, 0xF6}
	off := Default()
	on := Default()
	on.Floor = Floor{Ratio: 3, Theme: tint}
	darkened := 0
	for row := range 10 {
		for col := range 60 {
			want := off.Rainbow.At(row, col)
			if got := off.Ink(row, col, RGB{255, 255, 255}, true); got != want {
				t.Fatalf("floor off: Ink(%d, %d) = %s, want %s", row, col, got.Hex(), want.Hex())
			}
			if r := Contrast(on.Ink(row, col, RGB{}, false), tint); r < 3 {
				t.Errorf("theme cell (%d, %d): contrast %.2f against the floor's Theme", row, col, r)
			}
			if r := Contrast(on.Ink(row, col, RGB{255, 255, 255}, true), RGB{255, 255, 255}); r < 3 {
				t.Errorf("white cell (%d, %d): contrast %.2f", row, col, r)
			}
			if on.Ink(row, col, RGB{}, false) != want {
				darkened++
			}
		}
	}
	if darkened == 0 {
		t.Error("the floor darkened nothing on the light tint")
	}
}
