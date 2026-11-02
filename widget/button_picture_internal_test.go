package widget

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/arandu-io/ayra"
	"github.com/arandu-io/ayra/engine/font/gofont"
	"github.com/arandu-io/ayra/frame"
	"github.com/arandu-io/ayra/theme"
)

// shoot draws a screen the way a window would and answers the picture, at one
// pixel to the point. A machine with no drawing surface skips the test that
// asked, as the golden pictures do: what these tests look at is what a person
// sees, and that cannot be asked of a list of operations.
func shoot(t *testing.T, scheme theme.Scheme, width, height int, screen ayra.Widget) *image.RGBA {
	t.Helper()

	got, err := frame.Draw(frame.Options{
		Width: width, Height: height, Density: 1, Scheme: scheme, Fonts: gofont.Collection(),
	}, screen)
	if err != nil {
		if strings.Contains(err.Error(), "no drawing surface") {
			t.Skipf("no drawing surface on this machine: %v", err)
		}
		t.Fatalf("the screen did not draw: %v", err)
	}
	return got
}

// close reports whether two colours are the same to within what antialiasing
// and rounding can account for.
func closeTo(a, b color.NRGBA) bool {
	d := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return d(a.R, b.R) <= 6 && d(a.G, b.G) <= 6 && d(a.B, b.B) <= 6
}

// pixelAt is the colour of a pixel.
func pixelAt(img *image.RGBA, x, y int) color.NRGBA {
	return color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
}

// TestAnIconSizedButtonCentresWhatItHolds is the label set against the top edge
// of its own square.
//
// The size is a square taken from the longer side, and the content was left where
// it was laid out: a label wider than it is tall drew with its top at the top of
// the button and all of the slack beneath it.
func TestAnIconSizedButtonCentresWhatItHolds(t *testing.T) {
	var state Button
	picture := shoot(t, theme.Light, 200, 120, func(c ayra.Context) ayra.Dimensions {
		c.Constraints.Min = image.Point{}
		return ButtonProps{Label: "Wide label", Size: Icon}.Layout(c, &state)
	})

	// The fill is dark and the label is light on it, so the button is the rows
	// that have a dark pixel in them, and the label is the light pixels inside.
	first, last := -1, -1
	for y := 0; y < 120; y++ {
		for x := 0; x < 100; x++ {
			if pixelAt(picture, x, y).R < 100 {
				if first < 0 {
					first = y
				}
				last = y
				break
			}
		}
	}
	if first < 0 {
		t.Fatal("no button was drawn")
	}

	// The button's width, from the middle row of it: the page beside it is as
	// light as the label is, and must not be read as one.
	from, to := -1, -1
	for x := 0; x < 200; x++ {
		if pixelAt(picture, x, (first+last)/2).R < 100 {
			if from < 0 {
				from = x
			}
			to = x
		}
	}

	top, bottom := -1, -1
	for y := first; y <= last; y++ {
		for x := from + 12; x < to-12; x++ {
			if pixelAt(picture, x, y).R > 160 {
				if top < 0 {
					top = y
				}
				bottom = y
			}
		}
	}
	if top < 0 {
		t.Fatal("no label was drawn on the button")
	}

	above, below := top-first, last-bottom
	if above-below > 2 || below-above > 2 {
		t.Errorf("the label has %d rows above it and %d below it inside its own button", above, below)
	}
}
