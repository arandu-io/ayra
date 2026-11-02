package widget

import (
	"image"
	"testing"

	"github.com/arandu-io/ayra"
	"github.com/arandu-io/ayra/theme"
)

// TestADisabledTreeIsDrawnAsUnavailable is the tree that stopped answering and
// said nothing. Disabled took the press away and left the picture as it was, so a
// tree that was off looked like one waiting to be used.
func TestADisabledTreeIsDrawnAsUnavailable(t *testing.T) {
	roots := []TreeNode{{Label: "Controllers", Detail: "4 files"}, {Label: "go.mod"}}

	// The darkest the picture gets: ink on a white page, and fading it moves it
	// towards the page.
	darkest := func(disabled bool) uint8 {
		var state Tree
		picture := shoot(t, theme.Light, 240, 100, func(c ayra.Context) ayra.Dimensions {
			c.Constraints.Min = image.Point{}
			return TreeProps{Roots: roots, Disabled: disabled}.Layout(c, &state)
		})

		low := uint8(255)
		for y := 0; y < 100; y++ {
			for x := 0; x < 240; x++ {
				low = min(low, pixelAt(picture, x, y).R)
			}
		}
		return low
	}

	on, off := darkest(false), darkest(true)
	if on > 80 {
		t.Fatalf("an enabled tree has no dark ink at all (darkest %d): nothing was drawn to compare with", on)
	}
	if off < on+60 {
		t.Errorf("a disabled tree's ink is as dark as an enabled one's (%d against %d), so nothing says it is off", off, on)
	}
}
