package widget_test

import (
	"bytes"
	"image"
	"testing"

	"github.com/arandu-io/ayra"
	"github.com/arandu-io/ayra/engine/font/gofont"
	drawn "github.com/arandu-io/ayra/frame"
	"github.com/arandu-io/ayra/theme"
	"github.com/arandu-io/ayra/widget"
)

// contentPicture draws one widget at the top left of a small canvas, at two
// pixels to the point, and returns the picture: the only artefact in which a
// notched corner or a faint wash can be told from a right one. The canvas is
// the width given and as tall as it needs.
func contentPicture(t *testing.T, scheme theme.Scheme, width, height int, w ayra.Widget) *image.RGBA {
	t.Helper()
	img, err := drawn.Draw(drawn.Options{
		Width: width, Height: height, Density: 2, Scheme: scheme, Fonts: gofont.Collection(),
	}, func(c ayra.Context) ayra.Dimensions {
		c.Constraints.Min = image.Point{}
		return w(c)
	})
	if err != nil {
		t.Fatalf("drawing: %v", err)
	}
	return img
}

// samePicture reports whether two pictures are the same pixels.
func samePicture(a, b *image.RGBA) bool {
	return a.Rect == b.Rect && bytes.Equal(a.Pix, b.Pix)
}

// radiusOf is a part set to a corner, for the widgets whose corner is a part's.
func radiusOf(points float32) widget.ComponentProps {
	return widget.ComponentProps{Parts: theme.Parts{"root": {Radius: theme.Pt(points)}}}
}

// TestASkeletonShorterThanItsCornerIsAPillAndNotANotch is the third line of the
// catalogue's skeleton, twelve points high under a corner made for a control:
// its ends were drawn as a notch, two arcs crossing before they met.
func TestASkeletonShorterThanItsCornerIsAPillAndNotANotch(t *testing.T) {
	for name, scheme := range map[string]theme.Scheme{"light": theme.Light, "dark": theme.Dark} {
		line := func(c ayra.Context) ayra.Dimensions {
			return widget.SkeletonProps{Width: 100, Height: 12}.Layout(c)
		}
		pill := func(c ayra.Context) ayra.Dimensions {
			return widget.SkeletonProps{Width: 100, Height: 12, ComponentProps: radiusOf(6)}.Layout(c)
		}
		if got, want := contentPicture(t, scheme, 120, 20, line), contentPicture(t, scheme, 120, 20, pill); !samePicture(got, want) {
			t.Errorf("%s: a skeleton line twelve points high is not the pill its height allows", name)
		}
	}
}

// TestACornerLargerThanTheShapeIsTheLargestItCanHave: a product that writes a
// radius of 999 for "as round as it goes" gets the pill and not a notch, on the
// track of a progress bar, on its fill and on an avatar.
func TestACornerLargerThanTheShapeIsTheLargestItCanHave(t *testing.T) {
	huge := radiusOf(999)
	parts := widget.ComponentProps{Parts: theme.Parts{"root": {Radius: theme.Pt(999)}, "fill": {Radius: theme.Pt(999)}}}

	cases := map[string][2]ayra.Widget{
		"a progress bar": {
			func(c ayra.Context) ayra.Dimensions { return widget.ProgressProps{Fraction: 0.5}.Layout(c) },
			func(c ayra.Context) ayra.Dimensions {
				return widget.ProgressProps{Fraction: 0.5, ComponentProps: parts}.Layout(c)
			},
		},
		"an avatar": {
			func(c ayra.Context) ayra.Dimensions { return widget.AvatarProps{Initials: "PL", Size: 40}.Layout(c) },
			func(c ayra.Context) ayra.Dimensions {
				return widget.AvatarProps{Initials: "PL", Size: 40, ComponentProps: huge}.Layout(c)
			},
		},
		"a skeleton": {
			func(c ayra.Context) ayra.Dimensions {
				return widget.SkeletonProps{Width: 100, Height: 12, Round: true}.Layout(c)
			},
			func(c ayra.Context) ayra.Dimensions {
				return widget.SkeletonProps{Width: 100, Height: 12, ComponentProps: huge}.Layout(c)
			},
		},
	}
	for name, pair := range cases {
		if !samePicture(contentPicture(t, theme.Light, 220, 50, pair[0]), contentPicture(t, theme.Light, 220, 50, pair[1])) {
			t.Errorf("%s with a corner of 999 points is not the pill it was asked to be", name)
		}
	}
}
