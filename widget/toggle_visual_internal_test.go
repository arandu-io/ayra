package widget

import (
	"image/color"
	"testing"

	"github.com/arandu-io/ayra/theme"
)

// luminance is a rough brightness of an opaque colour, enough to tell two colours
// apart by eye and no more.
func luminance(c color.NRGBA) int {
	return (299*int(c.R) + 587*int(c.G) + 114*int(c.B)) / 1000
}

// onThePage is a colour as it is seen over the page: what is under a translucent
// one counts, because the dark scheme's input colour is white at a sixth of its
// strength.
func onThePage(page, c color.NRGBA) color.NRGBA {
	mix := func(over, under uint8) uint8 {
		return uint8((int(over)*int(c.A) + int(under)*(255-int(c.A))) / 255)
	}
	return color.NRGBA{R: mix(c.R, page.R), G: mix(c.G, page.G), B: mix(c.B, page.B), A: 255}
}

// TestASwitchThatIsOffHasAKnobYouCanSee fixes the picture of the off state. The
// knob took the mark colour that a checkbox's tick has, and the tick of an
// unticked box is nothing, so an off switch was a bare rounded rectangle with
// nothing on it -- which is not a switch.
func TestASwitchThatIsOffHasAKnobYouCanSee(t *testing.T) {
	for _, scheme := range []theme.Scheme{theme.Light, theme.Dark} {
		for _, disabled := range []bool{false, true} {
			for _, on := range []bool{false, true} {
				c, _ := field(t, scheme, 200)
				page := c.Theme.Colours.Background

				track, knob := switchColours(c, on, disabled)

				if knob.A == 0 {
					t.Errorf("%v on=%v disabled=%v: the knob has no colour", scheme, on, disabled)
					continue
				}
				gap := luminance(onThePage(page, knob)) - luminance(onThePage(page, track))
				if gap < 0 {
					gap = -gap
				}
				// An unavailable switch is half way to the page on purpose, and its
				// knob and track come closer together by as much.
				least := 20
				if disabled {
					least = 10
				}
				if gap < least {
					t.Errorf("%v on=%v disabled=%v: the knob is %d from its track in brightness, so it cannot be seen", scheme, on, disabled, gap)
				}
			}
		}
	}
}

// TestAnUnavailableSwitchIsDrawnOpaque keeps the knob from showing the track
// through it. At half of the alpha the knob over the track is two translucent
// shapes, and the track is what the knob is drawn over.
func TestAnUnavailableSwitchIsDrawnOpaque(t *testing.T) {
	for _, scheme := range []theme.Scheme{theme.Light, theme.Dark} {
		c, _ := field(t, scheme, 200)
		for _, on := range []bool{false, true} {
			track, knob := switchColours(c, on, true)
			if track.A != 255 || knob.A != 255 {
				t.Errorf("%v on=%v: an unavailable switch draws its track at %d and its knob at %d, and one shows through the other", scheme, on, track.A, knob.A)
			}
		}
	}
}

// TestUnavailableIsHalfWayToThePage fixes what the helper means: a colour half
// way to the page, opaque, and nothing where there was nothing.
func TestUnavailableIsHalfWayToThePage(t *testing.T) {
	c, _ := field(t, theme.Light, 200)

	black := unavailable(c, color.NRGBA{A: 255})
	if black.A != 255 || black.R < 120 || black.R > 135 {
		t.Errorf("black on a white page came out as %v, want a mid grey", black)
	}
	if got := unavailable(c, color.NRGBA{}); got != (color.NRGBA{}) {
		t.Errorf("nothing came out as %v", got)
	}
}

// TestACheckboxHasTheBorderOfAField fixes whose outline it is. The input colour is
// the field's, and Kyse's checkbox and radio use it; the border colour is weaker
// in the dark scheme, and a box whose outline was fainter than the field above it
// was the odd one out of every form.
func TestACheckboxHasTheBorderOfAField(t *testing.T) {
	for _, scheme := range []theme.Scheme{theme.Light, theme.Dark} {
		c, _ := field(t, scheme, 200)

		_, border, _ := toggleColours(c, false, false)

		if border != c.Theme.Colours.Input {
			t.Errorf("%v: the unticked box is outlined in %v, the field's is %v", scheme, border, c.Theme.Colours.Input)
		}
	}
}

// TestATickedBoxKeepsItsFillWhenItIsUnavailable keeps the opaque fade from
// dropping the mark: the tick is drawn over the fill, and both must stay seen.
func TestATickedBoxKeepsItsFillWhenItIsUnavailable(t *testing.T) {
	for _, scheme := range []theme.Scheme{theme.Light, theme.Dark} {
		c, _ := field(t, scheme, 200)

		fill, _, tick := toggleColours(c, true, true)

		if fill.A != 255 || tick.A != 255 {
			t.Errorf("%v: an unavailable ticked box is %v with a tick of %v", scheme, fill, tick)
		}
		if luminance(fill) == luminance(tick) {
			t.Errorf("%v: the tick of an unavailable box is the colour of the box", scheme)
		}
	}
}
