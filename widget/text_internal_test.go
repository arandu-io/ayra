package widget

import (
	"image/color"
	"math"
	"testing"

	"github.com/arandu-io/ayra/theme"
)

// relativeLuminance is the WCAG brightness of a colour, from 0 to 1.
func relativeLuminance(c color.NRGBA) float64 {
	lin := func(channel uint8) float64 {
		v := float64(channel) / 255
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}

// contrast is the WCAG ratio between two colours, from 1 to 21.
func contrast(a, b color.NRGBA) float64 {
	la, lb := relativeLuminance(a), relativeLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// TestTheAccentToneReadsOnTheGroundItIsDrawnOn is the line "meant to be found
// first" being readable. It was the ring, a colour made for a focus outline: two
// and a half to one against white, which made the accent line the faintest text
// in the light scheme, fainter than the muted one under it.
func TestTheAccentToneReadsOnTheGroundItIsDrawnOn(t *testing.T) {
	for name, scheme := range map[string]theme.Scheme{"light": theme.Light, "dark": theme.Dark} {
		th := theme.New(scheme)
		ground := th.Colours.Background

		accent, muted := contrast(Accent.ink(th), ground), contrast(Muted.ink(th), ground)
		if accent < 4.5 {
			t.Errorf("in the %s scheme accent text is %.2f to one against the ground, under the 4.5 a line of text needs", name, accent)
		}
		if accent <= muted {
			t.Errorf("in the %s scheme accent text (%.2f) is no stronger than muted text (%.2f), so the line meant to be found first is the quieter one", name, accent, muted)
		}
	}
}
