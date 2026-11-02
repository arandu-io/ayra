package widget_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/arandu-io/ayra"
	"github.com/arandu-io/ayra/theme"
	"github.com/arandu-io/ayra/widget"
)

// TestAGhostBadgeHasNoLineAroundIt: the stylesheet gives a ghost badge a
// transparent border and the outline one a visible one, and the first answer
// here drew both with the outline's. The left edge of the pill, at its middle,
// is the ground for one and the border for the other.
func TestAGhostBadgeHasNoLineAroundIt(t *testing.T) {
	for name, scheme := range map[string]theme.Scheme{"light": theme.Light, "dark": theme.Dark} {
		ground := theme.New(scheme).Colours.Background
		want := ground
		// edge is the leftmost pixels of the pill at its middle, where a text
		// does not reach and a border does.
		edge := func(variant widget.Variant) []color.NRGBA {
			var size image.Point
			img := contentPicture(t, scheme, 120, 30, func(c ayra.Context) ayra.Dimensions {
				d := widget.BadgeProps{Label: "ghost", Variant: variant}.Layout(c)
				size = d.Size
				return d
			})
			var pixels []color.NRGBA
			for x := 0; x < 4; x++ {
				pixels = append(pixels, color.NRGBAModel.Convert(img.At(x, size.Y/2)).(color.NRGBA))
			}
			return pixels
		}
		onGround := func(pixels []color.NRGBA) bool {
			for _, p := range pixels {
				if p != want {
					return false
				}
			}
			return true
		}

		if got := edge(widget.Ghost); !onGround(got) {
			t.Errorf("%s: the edge of a ghost badge is %v, want the ground %v: it has a border", name, got, want)
		}
		if onGround(edge(widget.Outline)) {
			t.Errorf("%s: the edge of an outline badge is the ground, so this test no longer tells a border from none", name)
		}
	}
}
