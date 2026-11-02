package widget_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/arandu-io/ayra"
	"github.com/arandu-io/ayra/theme"
	"github.com/arandu-io/ayra/widget"
)

// TestTheTitleOfANoteIsReadInTheInkOfThePage: only the sentence under it is
// muted. A note whose title was as grey as its detail had no first line.
func TestTheTitleOfANoteIsReadInTheInkOfThePage(t *testing.T) {
	for name, scheme := range map[string]theme.Scheme{"light": theme.Light, "dark": theme.Dark} {
		th := theme.New(scheme)
		picture := contentPicture(t, scheme, 220, 60, func(c ayra.Context) ayra.Dimensions {
			return widget.AlertProps{Title: "Saved"}.Layout(c)
		})
		// The band is the muted fill, so the ink is what is furthest from it.
		got := strongestInk(picture, th.Colours.Muted)
		if gap := absDiff(got.R, th.Colours.Foreground.R); gap > 40 {
			t.Errorf("%s: the title of a note is drawn at %v, %d from the page's ink %v", name, got, gap, th.Colours.Foreground)
		}
	}
}

// TestTheTintOfAFailureIsTheStylesheetsTenthAndFifth: a tenth of the red over the
// page in the light scheme and a fifth in the dark one. Handed to the painter as
// a straight alpha the dark band was a heavy brown-red at a third of the way up.
func TestTheTintOfAFailureIsTheStylesheetsTenthAndFifth(t *testing.T) {
	for name, scheme := range map[string]theme.Scheme{"light": theme.Light, "dark": theme.Dark} {
		th := theme.New(scheme)
		strength := float32(0.1)
		if scheme == theme.Dark {
			strength = 0.2
		}
		var size image.Point
		picture := contentPicture(t, scheme, 220, 60, func(c ayra.Context) ayra.Dimensions {
			d := widget.AlertProps{Title: "Failed", Severity: widget.Failure}.Layout(c)
			size = d.Size
			return d
		})

		// Inside the border and left of the text.
		got := color.NRGBAModel.Convert(picture.At(10, size.Y/2)).(color.NRGBA)
		red, ground := th.Colours.Destructive, th.Colours.Background
		want := color.NRGBA{
			R: uint8(float32(red.R)*strength + float32(ground.R)*(1-strength) + 0.5),
			G: uint8(float32(red.G)*strength + float32(ground.G)*(1-strength) + 0.5),
			B: uint8(float32(red.B)*strength + float32(ground.B)*(1-strength) + 0.5),
		}
		for _, pair := range [][2]uint8{{got.R, want.R}, {got.G, want.G}, {got.B, want.B}} {
			if absDiff(pair[0], pair[1]) > 8 {
				t.Errorf("%s: the band of a failure is %v, want the stylesheet's mix %v", name, got, want)
				break
			}
		}
	}
}
