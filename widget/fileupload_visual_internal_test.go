package widget

import (
	"image/color"
	"testing"

	"github.com/arandu-io/ayra/theme"
)

// TestTheDropZoneHasAnEdge fixes that the area files are chosen in or dropped on
// can be seen. It was resolved from the theme with nothing under it, so a product
// that styled no "zone" part drew it with no edge at all: "Drop files here" floated
// above the list as a caption and there was nothing to say where a file could go.
func TestTheDropZoneHasAnEdge(t *testing.T) {
	for _, scheme := range []theme.Scheme{theme.Light, theme.Dark} {
		c, _ := field(t, scheme, 400)

		zone := FileUploadProps{}.zone(c)

		if zone.Border.NRGBA() != c.Theme.Colours.Input {
			t.Errorf("%v: the drop zone is outlined in %v, want the input colour %v", scheme, zone.Border.NRGBA(), c.Theme.Colours.Input)
		}
	}
}

// TestADisabledDropZoneFadesItsEdge keeps an unavailable field from drawing the
// edge of a live one.
func TestADisabledDropZoneFadesItsEdge(t *testing.T) {
	c, _ := field(t, theme.Light, 400)

	live := FileUploadProps{}.zone(c).Border.NRGBA()
	off := FileUploadProps{Disabled: true}.zone(c).Border.NRGBA()

	page := c.Theme.Colours.Background
	if strength(page, off) >= strength(page, live) {
		t.Errorf("a disabled drop zone is outlined at %.2f to 1 against the page, of %.2f when live", strength(page, off), strength(page, live))
	}
}

// TestAProductsOwnZoneStyleStillWins keeps the default from being a ceiling: what
// the caller says about the "zone" part is what is drawn.
func TestAProductsOwnZoneStyleStillWins(t *testing.T) {
	c, _ := field(t, theme.Light, 400)
	mine := color.NRGBA{R: 200, G: 30, B: 30, A: 255}
	props := FileUploadProps{ComponentProps: ComponentProps{Parts: map[string]theme.Style{"zone": {Border: theme.Colour(mine)}}}}

	if got := props.zone(c).Border.NRGBA(); got != mine {
		t.Errorf("the zone is outlined in %v, the product asked for %v", got, mine)
	}
}
