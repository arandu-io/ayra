package widget

import (
	"image"
	"testing"

	"github.com/arandu-io/ayra"
	"github.com/arandu-io/ayra/theme"
)

// TestAToolbarKeepsItsTwoEndsApart is the field that ended on the first pixel of
// the button beside it. The leading half takes the room that is left, and with
// nothing between the two it took all of it.
func TestAToolbarKeepsItsTwoEndsApart(t *testing.T) {
	c, _ := field(t, theme.Light, 400)

	var room int
	ToolbarProps{}.Layout(c,
		func(c ayra.Context) ayra.Dimensions {
			room = c.Constraints.Max.X
			return ayra.Dimensions{Size: image.Pt(room, 20)}
		},
		func(c ayra.Context) ayra.Dimensions {
			return ayra.Dimensions{Size: image.Pt(50, 20)}
		},
	)

	// Room is left between the two, and not a great deal of it.
	if room >= 400-50 || room < 400-50-40 {
		t.Errorf("the leading half was offered %d across, want a little under %d: the trailing half's width and a gap", room, 400-50)
	}
}

// TestAToolbarWithNothingOnTheRightLeavesTheLeadingHalfEverything keeps the gap
// from being taken out of a toolbar that has no trailing half to keep apart.
func TestAToolbarWithNothingOnTheRightLeavesTheLeadingHalfEverything(t *testing.T) {
	c, _ := field(t, theme.Light, 400)

	var room int
	ToolbarProps{}.Layout(c, func(c ayra.Context) ayra.Dimensions {
		room = c.Constraints.Max.X
		return ayra.Dimensions{Size: image.Pt(room, 20)}
	}, nil)

	if room != 400 {
		t.Errorf("the leading half of a toolbar with nothing after it was offered %d of 400", room)
	}
}
