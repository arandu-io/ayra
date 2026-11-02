package widget

import (
	"testing"

	"github.com/arandu-io/ayra"
	"github.com/arandu-io/ayra/theme"
)

// TestTheHexFieldOfADisabledPickerIsFadedOnce fixes how unavailable the field of
// an unavailable picker looks. The field fades itself, as every field does, and
// the wash over the picker was laid over it as well: its text and its outline came
// out at a quarter of their strength, nearly gone beside the other fields of the
// form. The picture of the field in a disabled picker has to be the picture of a
// disabled field.
func TestTheHexFieldOfADisabledPickerIsFadedOnce(t *testing.T) {
	var picker ColourPicker
	props := ColourPickerProps{Disabled: true}
	var height int
	pickerShot, _ := photograph(t, theme.Light, 200, 400, func(c ayra.Context) ayra.Dimensions {
		dims := props.Layout(c, &picker)
		height = dims.Size.Y
		return dims
	})

	var alone Input
	alone.SetText(picker.hex.Text())
	var fieldHeight int
	aloneShot, _ := photograph(t, theme.Light, 200, 100, func(c ayra.Context) ayra.Dimensions {
		dims := InputProps{Disabled: true, Placeholder: "#000000"}.Layout(c, &alone)
		fieldHeight = dims.Size.Y
		return dims
	})

	// The strip of the picker that is the field, left of the swatch in it.
	top := height - fieldHeight
	for y := 0; y < fieldHeight; y++ {
		for x := 0; x < 2*100; x++ {
			want, got := aloneShot.RGBAAt(x, y), pickerShot.RGBAAt(x, top+y)
			if want != got {
				t.Fatalf("pixel %d,%d of the hex field is %v in a disabled picker and %v in a disabled field", x, y, got, want)
			}
		}
	}
}

// TestTheVeilOfADisabledPickerIsHalfAsTheStylesheetMixesIt fixes how much of the
// page the veil over an unavailable picker carries. A straight half of the page
// colour is, in the painter's linear mix, far more than half over the dark
// marks of a light page: the plane and the spectrum went nearly to the page and
// the picker was gone, not unavailable. The veil is solved for instead, so what
// lies under it ends up where the stylesheet's opacity puts it.
func TestTheVeilOfADisabledPickerIsHalfAsTheStylesheetMixesIt(t *testing.T) {
	for _, scheme := range []theme.Scheme{theme.Light, theme.Dark} {
		c, _ := field(t, scheme, 320)
		page, strong := c.Theme.Colours.Background, c.Theme.Colours.Foreground

		veil, over := (ColourPickerProps{Disabled: true}).wash(c)
		if !over {
			t.Fatalf("%v: a disabled picker has no veil", scheme)
		}

		got := paintedOver(veil, strong)
		want := mixed(page.R, strong.R, 0.5)
		if d := int(got.R) - int(want); d < -3 || d > 3 {
			t.Errorf("%v: the strongest mark under the veil comes to %d, want %d: half way to the page as the stylesheet mixes it", scheme, got.R, want)
		}
	}
}
