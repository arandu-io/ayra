package widget

import (
	"testing"

	"github.com/arandu-io/ayra/theme"
)

// TestASelectIsOutlinedLikeAField fixes the colour of its border. It was the
// border colour and not the input colour, and in the dark scheme the two are
// different strengths: the select was the faintest outline in the form.
func TestASelectIsOutlinedLikeAField(t *testing.T) {
	for _, scheme := range []theme.Scheme{theme.Light, theme.Dark} {
		c, _ := field(t, scheme, 300)

		_, border, _ := SelectProps{}.colours(c, false)

		if border != c.Theme.Colours.Input {
			t.Errorf("%v: the select is outlined in %v, the field in %v", scheme, border, c.Theme.Colours.Input)
		}
		_, rejected, _ := SelectProps{Invalid: true}.colours(c, false)
		if rejected != c.Theme.Colours.Destructive {
			t.Errorf("%v: a rejected select is outlined in %v", scheme, rejected)
		}
	}
}

// TestADisabledSelectFadesEverything fixes that it says so in more than its text.
// Only the text was faded, so in the dark scheme -- where the text is a pale grey
// either way -- a disabled select was drawn as an enabled one.
func TestADisabledSelectFadesEverything(t *testing.T) {
	for _, scheme := range []theme.Scheme{theme.Light, theme.Dark} {
		c, _ := field(t, scheme, 300)
		liveInk, liveBorder, liveCaret := SelectProps{}.colours(c, true)

		ink, border, caret := SelectProps{Disabled: true}.colours(c, true)

		if ink.A >= liveInk.A || border.A >= liveBorder.A || caret.A >= liveCaret.A {
			t.Errorf("%v: a disabled select is ink %d, border %d, caret %d of %d, %d, %d",
				scheme, ink.A, border.A, caret.A, liveInk.A, liveBorder.A, liveCaret.A)
		}
	}
}
