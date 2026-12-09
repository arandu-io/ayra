package widget_test

import (
	"testing"

	"github.com/arandu-io/ayra"
	"github.com/arandu-io/ayra/theme"
	"github.com/arandu-io/ayra/widget"
)

// TestEverySegmentIsAsWideAsTheWidest is the bar of Kyse's segmented control: a
// track with the segments in it, none narrower than the others. Joined buttons
// of the widths of their words put "Seg" beside "Segunda" at two sizes.
func TestEverySegmentIsAsWideAsTheWidest(t *testing.T) {
	c, _ := frame(t, theme.Light, 360)
	var even, uneven widget.Segments

	a := widget.SegmentedProps{Options: []string{"Automático", "Claro", "Escuro"}}.Layout(c, &even).Size
	b := widget.SegmentedProps{Options: []string{"Automático", "Automático", "Automático"}}.Layout(c, &uneven).Size

	if a.X != b.X {
		t.Errorf("a bar of three words of different lengths is %d wide, and of three as long as the longest %d", a.X, b.X)
	}
	if a.Y != 33 {
		t.Errorf("the bar is %d tall, and a text field is 33", a.Y)
	}
}

// TestAWideBarFillsTheWidthItIsGiven is the Aparência card of the apps: a bar
// across the card, "Auto / Claro / Escuro" sharing it. The bar kept the width
// of its words however wide the card was; a bar that is not Wide still does.
func TestAWideBarFillsTheWidthItIsGiven(t *testing.T) {
	c, _ := frame(t, theme.Light, 360)
	var free, wide widget.Segments

	c.Constraints.Min.X = 300
	words := widget.SegmentedProps{Options: []string{"Auto", "Claro", "Escuro"}}.Layout(c, &free).Size
	across := widget.SegmentedProps{Options: []string{"Auto", "Claro", "Escuro"}, Wide: true}.Layout(c, &wide).Size

	if words.X >= 300 {
		t.Fatalf("a bar that is not Wide is %d wide, as wide as the card", words.X)
	}
	if across.X < 296 || across.X > 300 {
		t.Errorf("a Wide bar given 300 is %d wide", across.X)
	}
}

// TestTheChosenSegmentCanBeToldFromTheTrack is the bar of the Mais screen, where
// the chosen item was #e6e6e6 on #f4f4f4. The chosen segment is the page's own
// colour on the muted track, with an edge, in both schemes.
func TestTheChosenSegmentCanBeToldFromTheTrack(t *testing.T) {
	for _, scheme := range []theme.Scheme{theme.Light, theme.Dark} {
		var state widget.Segments
		state.Choose(0)
		picture := drawn(t, 360, 60, scheme, func(c ayra.Context) ayra.Dimensions {
			return widget.SegmentedProps{Options: []string{"Automático", "Claro", "Escuro"}}.Layout(c, &state)
		})

		// Inside the chosen segment, beside its label; and in the track's own
		// margin, outside every segment.
		pill, track := luminance(picture.RGBAAt(8, 16)), luminance(picture.RGBAAt(1, 16))
		if gap := pill - track; gap < 8 && gap > -8 {
			t.Errorf("%v: the chosen segment is %d and the track %d: the choice cannot be told", scheme, pill, track)
		}

		// Its edge: the pixel just inside the segment's border is not the fill.
		edge := luminance(picture.RGBAAt(3, 16))
		if edge == pill && edge == track {
			t.Errorf("%v: the chosen segment has no edge", scheme)
		}
	}
}

// TestTheChosenSegmentStaysInsideTheTrack is the heavier weight of the chosen
// label: the slot was measured in the lighter, so the chosen segment was wider than
// its slot and ran past the end of the track.
func TestTheChosenSegmentStaysInsideTheTrack(t *testing.T) {
	for _, size := range []widget.Size{widget.Small, widget.Large} {
		var state widget.Segments
		state.Choose(1)
		picture := drawn(t, 240, 80, theme.Light, func(c ayra.Context) ayra.Dimensions {
			return widget.SegmentedProps{Options: []string{"Off", "default"}, Size: size}.Layout(c, &state)
		})

		// Past the track's right end, level with its middle, nothing is drawn.
		c, _ := frame(t, theme.Light, 240)
		var again widget.Segments
		again.Choose(1)
		track := widget.SegmentedProps{Options: []string{"Off", "default"}, Size: size}.Layout(c, &again).Size
		for y := 0; y < 80; y++ {
			for x := track.X + 2; x < 240; x++ {
				if luminance(picture.RGBAAt(x, y)) < 254 {
					t.Fatalf("size %v: something is drawn past the end of the track, %d wide, at %d,%d", size, track.X, x, y)
				}
			}
		}
	}
}
