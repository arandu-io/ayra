package widget

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/arandu-io/ayra"
	"github.com/arandu-io/ayra/theme"
)

// luminance is the relative luminance of a colour, which is what a contrast ratio
// is taken from.
func luminance(c color.NRGBA) float64 {
	linear := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
}

// contrast is the ratio between two colours, from 1 for the same to 21 for black
// on white.
func contrast(a, b color.NRGBA) float64 {
	hi, lo := luminance(a), luminance(b)
	if lo > hi {
		hi, lo = lo, hi
	}
	return (hi + 0.05) / (lo + 0.05)
}

// TestUnavailableMeetsTheBrowsersHalf is the disabled ink that came out too pale.
//
// The engine mixes in linear light, so half the alpha of black over white is a
// grey of 188 and not of 128: about 1.9 to 1 against the page, fainter than the
// placeholder of a field that is on. A colour that is off is the opaque one
// halfway to the page.
func TestUnavailableMeetsTheBrowsersHalf(t *testing.T) {
	white, black := color.NRGBA{R: 255, G: 255, B: 255, A: 255}, color.NRGBA{A: 255}

	if got := unavailable(black, white); got.R < 126 || got.R > 130 || got.A != 255 {
		t.Errorf("black over white, off, is %v, want an opaque grey of about 128", got)
	}
	if got := unavailable(white, black); got.R < 126 || got.R > 130 || got.A != 255 {
		t.Errorf("white over black, off, is %v, want an opaque grey of about 128", got)
	}
	if got := unavailable(color.NRGBA{}, white); got != (color.NRGBA{}) {
		t.Errorf("a colour that draws nothing became %v: a ghost has no fill to give one", got)
	}

	// A hairline is taken to what it already comes to over the page, and then
	// halfway: white at a tenth over black is 26, and halfway to black from there
	// is 13.
	if got := unavailable(color.NRGBA{R: 255, G: 255, B: 255, A: 26}, black); got.R < 11 || got.R > 15 || got.A != 255 {
		t.Errorf("a translucent border, off, is %v, want an opaque 13 or so", got)
	}
}

// TestADisabledButtonCanStillBeRead is the label that vanished into its own fill.
//
// Faded mark by mark, a filled button's label and its fill both went to half
// strength and came to within a shade of each other. The label of a button that is
// off is the one thing a person reads to learn why.
func TestADisabledButtonCanStillBeRead(t *testing.T) {
	for name, scheme := range map[string]theme.Scheme{"light": theme.Light, "dark": theme.Dark} {
		colours := theme.New(scheme).Colours
		ground := colours.Background

		for _, variant := range []Variant{Default, Secondary, Destructive} {
			var state Button
			picture := shoot(t, scheme, 160, 60, func(c ayra.Context) ayra.Dimensions {
				c.Constraints.Min = image.Point{}
				return ButtonProps{Label: "Unavailable", Variant: variant, Disabled: true}.Layout(c, &state)
			})

			// The fill is the pixel inside the left edge; the label is the pixel
			// of the button that is furthest from it.
			fill := pixelAt(picture, 6, 14)
			ink, far := fill, 0.0
			for y := 6; y < 26; y++ {
				for x := 8; x < 100; x++ {
					if d := math.Abs(luminance(pixelAt(picture, x, y)) - luminance(fill)); d > far {
						far, ink = d, pixelAt(picture, x, y)
					}
				}
			}

			switch {
			case variant == Secondary:
				// A fill a shade off the page: what has to hold is the label on
				// the page, and it is the label alone that is looked at.
				if got := contrast(ink, ground); got < 2.5 {
					t.Errorf("in the %s scheme a disabled secondary button's label is %.1f to 1 against the page, want at least 2.5", name, got)
				}
			default:
				// The browser's own half of a label on the red is 2.6 to 1 in the
				// light scheme and 2.2 in the dark, and that is the floor: what it
				// was before was under 1.5 for the primary and the red alike.
				if got := contrast(ink, fill); got < 2.0 {
					t.Errorf("in the %s scheme a disabled %v button's label is %.1f to 1 against its fill (%v on %v), want at least 2", name, variant, got, ink, fill)
				}
			}
		}

		var ghost Button
		picture := shoot(t, scheme, 160, 60, func(c ayra.Context) ayra.Dimensions {
			c.Constraints.Min = image.Point{}
			return ButtonProps{Label: "Unavailable", Variant: Ghost, Disabled: true}.Layout(c, &ghost)
		})
		ink, far := ground, 0.0
		for y := 0; y < 40; y++ {
			for x := 0; x < 150; x++ {
				if d := math.Abs(luminance(pixelAt(picture, x, y)) - luminance(ground)); d > far {
					far, ink = d, pixelAt(picture, x, y)
				}
			}
		}
		if got := contrast(ink, ground); got < 2.5 {
			t.Errorf("in the %s scheme a disabled ghost button's label is %.1f to 1 against the page, want at least 2.5", name, got)
		}
	}
}

// TestADestructiveButtonHoldsItsLabelInBothSchemes keeps the label of the button
// that deletes readable on its red: the dark scheme's red is a light one, and the
// label on it is the dark ink, which is 6 to 1 and has to stay at least 4.5.
func TestADestructiveButtonHoldsItsLabelInBothSchemes(t *testing.T) {
	for name, scheme := range map[string]theme.Scheme{"light": theme.Light, "dark": theme.Dark} {
		fill, ink, _ := ButtonProps{Variant: Destructive}.colours(theme.New(scheme))
		if got := contrast(ink, fill); got < 4.5 {
			t.Errorf("in the %s scheme a destructive button's label is %.1f to 1 against its fill, want at least 4.5", name, got)
		}
	}
}
