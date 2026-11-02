package widget

import (
	"image/color"
	"testing"

	"github.com/arandu-io/ayra/theme"
)

// TestAPressableRowWithNothingUnderThePointerPaintsNothing keeps the wash a
// pressable row draws under the pointer from being drawn the rest of the time: a
// row that is not the current one and has no pointer on it takes the colour of
// what it was put on.
func TestAPressableRowWithNothingUnderThePointerPaintsNothing(t *testing.T) {
	for name, scheme := range map[string]theme.Scheme{"light": theme.Light, "dark": theme.Dark} {
		c, _ := field(t, scheme, 300)
		var state Button

		if fill := (ItemProps{Title: "Members", Pressable: true}).fillWhile(c, &state); fill != (color.NRGBA{}) {
			t.Errorf("in the %s scheme a pressable row at rest paints %v", name, fill)
		}
		if fill := (ItemProps{Title: "Members"}).fillWhile(c, nil); fill != (color.NRGBA{}) {
			t.Errorf("in the %s scheme a row that is not pressable, with no state at all, paints %v", name, fill)
		}
		chosen := ItemProps{Title: "Members", Selected: true, Pressable: true}
		if fill := chosen.fillWhile(c, &state); fill != chosen.fill(c) {
			t.Errorf("in the %s scheme the chosen row paints %v, want its own fill %v", name, fill, chosen.fill(c))
		}
	}
}
