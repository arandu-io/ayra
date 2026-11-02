package widget_test

import (
	"context"
	"errors"
	"image"
	"image/color"
	"testing"

	"github.com/arandu-io/ayra"
	"github.com/arandu-io/ayra/engine/unit"
	"github.com/arandu-io/ayra/theme"
	"github.com/arandu-io/ayra/widget"
)

// TestTheAltTextOfAPictureThatFailedSitsInTheMiddleOfItsBlock: the line was
// moved down by the type size and not centred, so it sat five and a half points
// above the middle of every block, whatever its height.
func TestTheAltTextOfAPictureThatFailedSitsInTheMiddleOfItsBlock(t *testing.T) {
	for name, scheme := range map[string]theme.Scheme{"light": theme.Light, "dark": theme.Dark} {
		for _, height := range []int{60, 120, 200} {
			var state widget.Image
			props := widget.ImageProps{
				Width: 200, Height: unit.Dp(height), Alt: "Camera offline",
				Source: widget.ImageSourceFunc(func(context.Context) (image.Image, error) { return nil, errors.New("offline") }),
			}
			ctx, _ := frame(t, scheme, 200)
			props.Layout(ctx, &state)
			waitFor(t, "the failure", func() bool { return state.Err() != nil })

			th := theme.New(scheme)
			picture := contentPicture(t, scheme, 200, height, func(c ayra.Context) ayra.Dimensions { return props.Layout(c, &state) })

			// The rows that carry ink: those with a pixel far from the block's own colour.
			first, last := -1, -1
			for y := picture.Rect.Min.Y; y < picture.Rect.Max.Y; y++ {
				for x := picture.Rect.Min.X + 20; x < picture.Rect.Max.X-20; x++ {
					p := color.NRGBAModel.Convert(picture.At(x, y)).(color.NRGBA)
					if absDiff(p.R, th.Colours.Muted.R) > 60 {
						if first < 0 {
							first = y
						}
						last = y
						break
					}
				}
			}
			if first < 0 {
				t.Fatalf("%s, %d high: no text was drawn", name, height)
			}
			middle, want := (first+last)/2, height // density 2: the block is 2*height pixels, its middle is height
			if gap := middle - want; gap < -6 || gap > 6 {
				t.Errorf("%s, %d high: the text is centred on pixel %d, want the middle of the block, %d", name, height, middle, want)
			}
		}
	}
}
