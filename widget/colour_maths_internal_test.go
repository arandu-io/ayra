package widget

import (
	"image/color"

	"github.com/arandu-io/ayra/theme"
)

// luminance is the WCAG relative luminance of a colour, from 0 to 1, which is
// what a contrast ratio is taken from. It is the one the tests of this package
// share: a test that wants to know how far apart two colours are asks [contrast],
// and one that wants a number for a single colour asks this.
func luminance(c color.NRGBA) float64 {
	return 0.2126*linearLight(c.R) + 0.7152*linearLight(c.G) + 0.0722*linearLight(c.B)
}

// contrast is the WCAG ratio between two colours, from 1 for the same to 21 for
// black on white.
func contrast(a, b color.NRGBA) float64 {
	hi, lo := luminance(a), luminance(b)
	if lo > hi {
		hi, lo = lo, hi
	}
	return (hi + 0.05) / (lo + 0.05)
}

// brightness is a rough brightness of an opaque colour in the encoded values,
// enough to tell two colours apart by eye and no more. It is not [luminance]:
// it is the number a person comparing two swatches on a screen would reach, and
// it is what a test that only needs "visibly different" asks.
func brightness(c color.NRGBA) int {
	return (299*int(c.R) + 587*int(c.G) + 114*int(c.B)) / 1000
}

// onThePage is a colour as it is seen over the page, mixed in the encoded values:
// what is under a translucent one counts, because the dark scheme's input colour
// is white at a sixth of its strength.
func onThePage(page, c color.NRGBA) color.NRGBA {
	mix := func(over, under uint8) uint8 {
		return uint8((int(over)*int(c.A) + int(under)*(255-int(c.A))) / 255)
	}
	return color.NRGBA{R: mix(c.R, page.R), G: mix(c.G, page.G), B: mix(c.B, page.B), A: 255}
}

// pageOf is a light theme whose page is the colour given, for a test that wants
// to say what a colour comes to over one particular ground.
func pageOf(page color.NRGBA) theme.Theme {
	th := theme.New(theme.Light)
	th.Colours.Background = page
	return th
}

// strength is how strongly a colour stands out of the page it is drawn on, as a
// contrast ratio. A disabled colour is an opaque one halfway to the page, so its
// alpha says nothing about how strong it is and this does.
func strength(page, c color.NRGBA) float64 {
	return contrast(onThePage(page, c), page)
}
