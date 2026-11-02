package widget

import (
	"image"
	"testing"

	"github.com/arandu-io/ayra"
	"github.com/arandu-io/ayra/theme"
)

// TestTheTwoHalvesOfASplitAreOneHeight is the pair that stood on a step.
//
// The caret is a glyph and the main half is a line of text, and a glyph is the
// shorter: the second half was drawn a few points short of the first, at every
// variant and every size, so the two bottom edges did not meet.
func TestTheTwoHalvesOfASplitAreOneHeight(t *testing.T) {
	colours := theme.New(theme.Dark).Colours

	var state Split
	var size image.Point
	picture := shoot(t, theme.Dark, 240, 80, func(c ayra.Context) ayra.Dimensions {
		c.Constraints.Min = image.Point{}
		dims := SplitProps{Label: "Invite"}.Layout(c, &state)
		size = dims.Size
		return dims
	})

	// How many rows of a column are the button's fill: one column well inside
	// each half, away from the text and the caret.
	filledRows := func(x int) int {
		rows := 0
		for y := 0; y < 80; y++ {
			if closeTo(pixelAt(picture, x, y), colours.Primary) {
				rows++
			}
		}
		return rows
	}

	main, more := filledRows(5), filledRows(size.X-5)
	if main == 0 || more == 0 {
		t.Fatalf("a half of the split was not drawn: %d and %d rows of fill", main, more)
	}
	if diff := main - more; diff > 1 || diff < -1 {
		t.Errorf("the main half is %d rows tall and the second half %d: the pair is not one object", main, more)
	}
}
