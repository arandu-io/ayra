package widget_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/arandu-io/ayra"
	"github.com/arandu-io/ayra/theme"
	"github.com/arandu-io/ayra/widget"
)

// inkGroups answers, for each run of columns that carry ink and are less than
// gap pixels from one another, the first and last row that carry ink in it.
func inkGroups(img *image.RGBA, ground color.NRGBA, gap int) [][2]int {
	var groups [][2]int
	var open bool
	quiet := gap
	first, last := 0, 0
	for x := img.Rect.Min.X; x < img.Rect.Max.X; x++ {
		colFirst, colLast := -1, -1
		for y := img.Rect.Min.Y; y < img.Rect.Max.Y; y++ {
			p := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			if absDiff(p.R, ground.R) > 80 {
				if colFirst < 0 {
					colFirst = y
				}
				colLast = y
			}
		}
		if colFirst >= 0 {
			if !open {
				open, first, last = true, colFirst, colLast
			} else {
				first, last = min(first, colFirst), max(last, colLast)
			}
			quiet = 0
			continue
		}
		quiet++
		if open && quiet >= gap {
			groups, open = append(groups, [2]int{first, last}), false
		}
	}
	if open {
		groups = append(groups, [2]int{first, last})
	}
	return groups
}

// TestTheEditWordSitsOnTheLineOfTheTextBesideIt: it is set smaller than the text
// and was centred beside it, so it floated above the line the text stood on.
func TestTheEditWordSitsOnTheLineOfTheTextBesideIt(t *testing.T) {
	for name, scheme := range map[string]theme.Scheme{"light": theme.Light, "dark": theme.Dark} {
		var state widget.EditInPlace
		picture := contentPicture(t, scheme, 200, 40, func(c ayra.Context) ayra.Dimensions {
			return widget.EditInPlaceProps{Value: "Gate", EditLabel: "Edit"}.Layout(c, &state)
		})

		// Two words with no descender, a spacer of six points (twelve pixels)
		// between them: the bottom of their ink is the baseline of each.
		groups := inkGroups(picture, theme.New(scheme).Colours.Background, 10)
		if len(groups) != 2 {
			t.Fatalf("%s: found %d runs of ink, want the two words: %v", name, len(groups), groups)
		}
		if gap := groups[0][1] - groups[1][1]; gap < -1 || gap > 1 {
			t.Errorf("%s: the text ends on row %d and the edit word on row %d: not the same baseline", name, groups[0][1], groups[1][1])
		}
	}
}
