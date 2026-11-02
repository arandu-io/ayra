package widget

import (
	"image"
	"image/color"
	"testing"

	"github.com/arandu-io/ayra"
	"github.com/arandu-io/ayra/theme"
)

// TestTheChosenCellOfAGroupIsFlushAgainstItsDivider is the chosen segment that
// looked bitten.
//
// Every cell rounded its own four corners, so the chosen one, filled, had its
// inner corners cut away beside the divider -- two small notches of the page's
// colour at the top and bottom of every rule next to it. The corners that are
// round belong to the group.
func TestTheChosenCellOfAGroupIsFlushAgainstItsDivider(t *testing.T) {
	colours := theme.New(theme.Dark).Colours

	var state Group
	var size image.Point
	picture := shoot(t, theme.Dark, 200, 60, func(c ayra.Context) ayra.Dimensions {
		c.Constraints.Min = image.Point{}
		dims := ButtonGroupProps{Labels: []string{"Off", "On"}, Selected: 1}.Layout(c, &state)
		size = dims.Size
		return dims
	})

	// The chosen cell is the one filled with the secondary colour, and in the
	// middle row it starts where that colour first appears past the group's own
	// edge. The rule beside it is nearly the same grey, so the colour is matched
	// to the digit and not to within a shade.
	exactly := func(p, q color.NRGBA) bool { return p.R == q.R && p.G == q.G && p.B == q.B }
	start := -1
	for x := 3; x < size.X-3; x++ {
		if exactly(pixelAt(picture, x, size.Y/2), colours.Secondary) {
			start = x
			break
		}
	}
	if start < 0 {
		t.Fatalf("the chosen cell was not filled in a %v group", size)
	}

	// Just inside the group's top and bottom edges, in the first column of the
	// chosen cell: its two corners beside the divider.
	for _, y := range []int{1, size.Y - 2} {
		if corner := pixelAt(picture, start, y); !exactly(corner, colours.Secondary) {
			t.Errorf("the corner of the chosen cell beside its divider, at row %d, is %v, want the cell's own fill %v: it was rounded away", y, corner, colours.Secondary)
		}
	}
}

// TestTheCellsOfAGroupAreOneHeight is the cell whose box was shorter than its
// neighbours'. Two labels of different heights in one row each drew a box of
// their own height, with the slack of the row under the shorter.
func TestTheCellsOfAGroupAreOneHeight(t *testing.T) {
	colours := theme.New(theme.Dark).Colours

	var state Group
	var size image.Point
	picture := shoot(t, theme.Dark, 200, 120, func(c ayra.Context) ayra.Dimensions {
		c.Constraints.Min = image.Point{}
		// At the icon size each cell is a square of its own side, and a short
		// label is a smaller square than a long one.
		dims := ButtonGroupProps{Labels: []string{"Of", "Longer label"}, Selected: 0, Size: Icon}.Layout(c, &state)
		size = dims.Size
		return dims
	})

	// The chosen cell is the first, and it is filled: in a column near its left
	// edge the fill has to run the whole height of the group.
	filled := 0
	for y := 0; y < size.Y; y++ {
		if closeTo(pixelAt(picture, 6, y), colours.Secondary) {
			filled++
		}
	}
	if filled < size.Y-6 {
		t.Errorf("the chosen cell is filled over %d of the %d rows of its group", filled, size.Y)
	}

	// And its label is in the middle of that height rather than at the top of it.
	top, bottom := -1, -1
	for y := 0; y < size.Y; y++ {
		for x := 4; x < 90; x++ {
			if pixelAt(picture, x, y).R > 150 {
				if top < 0 {
					top = y
				}
				bottom = y
			}
		}
	}
	if top < 0 {
		t.Fatal("the label of the chosen cell was not drawn")
	}
	if above, below := top, size.Y-1-bottom; above-below > 3 || below-above > 3 {
		t.Errorf("the label of the shorter cell has %d rows above it and %d below it in a row %d tall", above, below, size.Y)
	}
}
