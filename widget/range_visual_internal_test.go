package widget

import (
	"testing"

	"github.com/arandu-io/ayra/theme"
)

// TestADisabledSliderIsDrawnOpaque fixes the handle of an unavailable slider. The
// handle is drawn over the end of the filled part, and at half of the alpha it
// let that end show through as a dark crescent inside the knob.
func TestADisabledSliderIsDrawnOpaque(t *testing.T) {
	for _, scheme := range []theme.Scheme{theme.Light, theme.Dark} {
		c, _ := field(t, scheme, 300)

		rail, ink := SliderProps{Disabled: true}.colours(c)

		if rail.A != 255 || ink.A != 255 {
			t.Errorf("%v: a disabled slider draws its rail at %d and its handle at %d", scheme, rail.A, ink.A)
		}
		liveRail, liveInk := SliderProps{}.colours(c)
		if liveRail != c.Theme.Colours.Muted || liveInk != c.Theme.Colours.Primary {
			t.Errorf("%v: a live slider was recoloured", scheme)
		}
		if ink == liveInk {
			t.Errorf("%v: a disabled slider looks like a live one", scheme)
		}
	}
}
