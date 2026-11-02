package widget

import (
	"image/color"
	"testing"

	"github.com/arandu-io/ayra/theme"
)

// TestAWashOnAnOutlineIsTheColourOfItsInk is the hover mark that went missing in
// the dark scheme.
//
// The wash a control with no fill draws while the pointer is on it was black in
// both schemes, which is a wash on a white page and nothing at all on a black one:
// every ghost and outline button, and every cell of a group, gave no sign that the
// pointer had landed.
func TestAWashOnAnOutlineIsTheColourOfItsInk(t *testing.T) {
	for name, scheme := range map[string]theme.Scheme{"light": theme.Light, "dark": theme.Dark} {
		colours := theme.New(scheme).Colours
		ink := colours.Foreground

		for _, held := range []bool{false, true} {
			wash := feedback(theme.Style{}, color.NRGBA{}, ink, held)
			if wash.A == 0 {
				t.Errorf("in the %s scheme a hovered control with no fill draws no wash (held %v)", name, held)
			}
			if wash.R != ink.R || wash.G != ink.G || wash.B != ink.B {
				t.Errorf("in the %s scheme the wash is %v, want the colour of the ink %v: any other is invisible on one of the two grounds", name, wash, ink)
			}
		}
		if held, hovered := inkWash(ink, true), inkWash(ink, false); held.A <= hovered.A {
			t.Errorf("in the %s scheme a press washes %d and a hover %d, so the two cannot be told apart", name, held.A, hovered.A)
		}
	}
}

// TestAFilledButtonIsDarkenedAndAStyleStillWins keeps what the wash must not
// change: a fill with something to darken is darkened, and what the style says
// for the state is what is drawn.
func TestAFilledButtonIsDarkenedAndAStyleStillWins(t *testing.T) {
	fill := color.NRGBA{R: 200, G: 200, B: 200, A: 255}
	ink := color.NRGBA{A: 255}

	if got := feedback(theme.Style{}, fill, ink, false); got != press(fill, false) {
		t.Errorf("a hovered filled button is %v, want it darkened to %v", got, press(fill, false))
	}

	chosen := color.NRGBA{R: 1, G: 2, B: 3, A: 255}
	style := theme.Style{HoverBackground: theme.Colour(chosen)}
	if got := feedback(style, color.NRGBA{}, ink, false); got != chosen {
		t.Errorf("the style's own hover fill was overridden: got %v, want %v", got, chosen)
	}
}
