package widget_test

import (
	"image/color"
	"testing"

	"github.com/arandu-io/ayra"
	"github.com/arandu-io/ayra/icons"
	"github.com/arandu-io/ayra/theme"
	"github.com/arandu-io/ayra/widget"
)

// TestTheShadeOfAnIconIsAFifthOfItsInkInEitherScheme: Check's lighter half is a
// whole rounded square behind the tick. A fifth of alpha handed straight to the
// painter, which mixes in linear light, drew it as a grey tile at a half in the
// dark scheme -- every duotone icon was a solid grey disc there -- and as a
// ninth in the light one.
func TestTheShadeOfAnIconIsAFifthOfItsInkInEitherScheme(t *testing.T) {
	for name, scheme := range map[string]theme.Scheme{"light": theme.Light, "dark": theme.Dark} {
		th := theme.New(scheme)
		picture := contentPicture(t, scheme, 40, 40, func(c ayra.Context) ayra.Dimensions {
			return widget.IconProps{Icon: icons.Check(), Size: 28}.Layout(c)
		})

		// A point in the tile that the tick does not cross: the top left, a
		// little inside the corner, at 56 pixels to the side.
		got := color.NRGBAModel.Convert(picture.At(9, 12)).(color.NRGBA)
		want := int(float32(th.Colours.Foreground.R)*0.2 + float32(th.Colours.Background.R)*0.8 + 0.5)
		if gap := absDiff(got.R, uint8(want)); gap > 8 {
			t.Errorf("%s: the shade of an icon is drawn at %d, want a fifth of its ink over the page, %d", name, got.R, want)
		}
	}
}
