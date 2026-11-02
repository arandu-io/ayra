package widget

import (
	"image/color"
	"math"
	"testing"

	"github.com/arandu-io/ayra/theme"
)

// relativeLuminance is the WCAG brightness of a colour, from 0 to 1.
func relativeLuminance(c color.NRGBA) float64 {
	lin := func(channel uint8) float64 {
		v := float64(channel) / 255
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}

// contrast is the WCAG ratio between two colours, from 1 to 21.
func contrast(a, b color.NRGBA) float64 {
	la, lb := relativeLuminance(a), relativeLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// TestTheAccentToneReadsOnTheGroundItIsDrawnOn is the line "meant to be found
// first" being readable. It was the ring, a colour made for a focus outline: two
// and a half to one against white, which made the accent line the faintest text
// in the light scheme, fainter than the muted one under it.
func TestTheAccentToneReadsOnTheGroundItIsDrawnOn(t *testing.T) {
	for name, scheme := range map[string]theme.Scheme{"light": theme.Light, "dark": theme.Dark} {
		th := theme.New(scheme)
		ground := th.Colours.Background

		accent, muted := contrast(Accent.ink(th), ground), contrast(Muted.ink(th), ground)
		if accent < 4.5 {
			t.Errorf("in the %s scheme accent text is %.2f to one against the ground, under the 4.5 a line of text needs", name, accent)
		}
		if accent <= muted {
			t.Errorf("in the %s scheme accent text (%.2f) is no stronger than muted text (%.2f), so the line meant to be found first is the quieter one", name, accent, muted)
		}
	}
}

// paintedOver is what the painter makes of a colour with an alpha over an opaque
// ground: the mix done in linear light, converted back.
func paintedOver(ink, ground color.NRGBA) color.NRGBA {
	a := float64(ink.A) / 255
	channel := func(i, g uint8) uint8 {
		lin := linearLight(i)*a + linearLight(g)*(1-a)
		v := 1.055*math.Pow(lin, 1/2.4) - 0.055
		if lin <= 0.0031308 {
			v = lin * 12.92
		}
		return uint8(math.Round(v * 255))
	}
	return color.NRGBA{R: channel(ink.R, ground.R), G: channel(ink.G, ground.G), B: channel(ink.B, ground.B), A: 255}
}

// TestATranslucentColourLandsWhereTheBrowserPutsIt is the premise of every wash
// in the package: the painter mixes in linear light and the stylesheet mixes the
// numbers as they are written, so a straight tenth of alpha was a different
// colour in each scheme. Here the colour handed to the painter is mixed the way
// the painter mixes it and compared with the stylesheet's mix.
func TestATranslucentColourLandsWhereTheBrowserPutsIt(t *testing.T) {
	for name, scheme := range map[string]theme.Scheme{"light": theme.Light, "dark": theme.Dark} {
		th := theme.New(scheme)
		for what, ink := range map[string]color.NRGBA{
			"primary": th.Colours.Primary, "destructive": th.Colours.Destructive, "foreground": th.Colours.Foreground,
		} {
			for _, strength := range []float32{0.1, 0.2} {
				got := paintedOver(translucent(ink, th.Colours.Background, strength), th.Colours.Background)
				want := color.NRGBA{
					R: mixed(ink.R, th.Colours.Background.R, strength),
					G: mixed(ink.G, th.Colours.Background.G, strength),
					B: mixed(ink.B, th.Colours.Background.B, strength),
					A: 255,
				}
				if distance(got, want) > 6 {
					t.Errorf("%s %s at %.0f%% lands on %v, want the stylesheet's %v", name, what, strength*100, got, want)
				}

				// And the straight alpha it replaces does not, which is why it
				// is not used: this is what keeps the test from passing on a
				// premise that is no longer true of the painter.
				straight := ink
				straight.A = uint8(strength*255 + 0.5)
				if scheme == theme.Dark && ink == th.Colours.Foreground && distance(paintedOver(straight, th.Colours.Background), want) <= 6 {
					t.Errorf("a straight %.0f%% alpha now lands on the stylesheet's mix: the painter has changed and translucent is no longer needed", strength*100)
				}
			}
		}
	}
}
