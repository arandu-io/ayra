package widget_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/arandu-io/ayra"
	"github.com/arandu-io/ayra/theme"
	"github.com/arandu-io/ayra/widget"
)

// markedPixels counts the pixels of a picture that are within tolerance of a
// colour on every channel.
func markedPixels(img *image.RGBA, want color.NRGBA, tolerance int) int {
	n := 0
	for y := img.Rect.Min.Y; y < img.Rect.Max.Y; y++ {
		for x := img.Rect.Min.X; x < img.Rect.Max.X; x++ {
			p := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			if absDiff(p.R, want.R) <= tolerance && absDiff(p.G, want.G) <= tolerance && absDiff(p.B, want.B) <= tolerance {
				n++
			}
		}
	}
	return n
}

// TestTheMarkBehindAMatchIsAFifthOfTheInkInEitherScheme: a tenth of alpha handed
// to the painter, which mixes in linear light, left the mark at a ninth of the
// way off white and, in the dark scheme, at a third of the way up from black.
func TestTheMarkBehindAMatchIsAFifthOfTheInkInEitherScheme(t *testing.T) {
	for name, scheme := range map[string]theme.Scheme{"light": theme.Light, "dark": theme.Dark} {
		th := theme.New(scheme)
		picture := contentPicture(t, scheme, 200, 30, func(c ayra.Context) ayra.Dimensions {
			return widget.HighlightProps{Text: "Amsterdam", Match: "dam"}.Layout(c)
		})

		ink, ground := th.Colours.Primary, th.Colours.Background
		want := color.NRGBA{
			R: uint8(float32(ink.R)*0.2 + float32(ground.R)*0.8 + 0.5),
			G: uint8(float32(ink.G)*0.2 + float32(ground.G)*0.8 + 0.5),
			B: uint8(float32(ink.B)*0.2 + float32(ground.B)*0.8 + 0.5),
		}
		if n := markedPixels(picture, want, 8); n < 200 {
			t.Errorf("%s: only %d pixels of the match are the stylesheet's fifth of the ink, %v", name, n, want)
		}
	}
}
