package widget

import (
	"image"
	"image/color"
	"testing"

	"github.com/arandu-io/ayra"
	"github.com/arandu-io/ayra/engine/layout"
	"github.com/arandu-io/ayra/theme"
)

// boxOf draws a surface of a size whose content is nothing but the room, the way
// every box of the package is drawn: through [Surface], which is paintShape.
func boxOf(size image.Point, style theme.Style) ayra.Widget {
	return func(c ayra.Context) ayra.Dimensions {
		c.Constraints = layout.Exact(size)
		return Surface(c, style, func(c ayra.Context) ayra.Dimensions {
			return ayra.Dimensions{Size: size}
		})
	}
}

// TestABorderIsDrawnInsideTheBoxAtAnyWidth fixes where a border lies. A stroke is
// centred on the edge it follows, so one of an odd width straddled the edge: half
// a pixel inside, half outside, which a press target then clipped to a blur. The
// border is inside the box at the width it was asked for, whole pixels, and the
// pixel just beyond the box is the page.
func TestABorderIsDrawnInsideTheBoxAtAnyWidth(t *testing.T) {
	red, blue := color.NRGBA{R: 255, A: 255}, color.NRGBA{B: 255, A: 255}
	for _, width := range []float32{1, 2, 3} {
		style := theme.Style{
			Background: theme.Colour(blue), Border: theme.Colour(red), BorderWidth: theme.Pt(width),
			Radius: theme.Pt(0), Padding: theme.Insets{},
		}
		size := image.Pt(40, 30)
		picture := shoot(t, theme.Light, 60, 50, boxOf(size, style))
		page := theme.New(theme.Light).Colours.Background

		w := int(width)
		for _, row := range []int{0, w - 1} {
			if got := pixelAt(picture, 20, row); !closeTo(got, red) {
				t.Errorf("width %d: row %d of the border is %v, want the border colour", w, row, got)
			}
		}
		if got := pixelAt(picture, 20, w); !closeTo(got, blue) {
			t.Errorf("width %d: the row after the border is %v, want the fill: the border is wider than asked", w, got)
		}
		if got := pixelAt(picture, 20, size.Y-1); !closeTo(got, red) {
			t.Errorf("width %d: the last row of the box is %v, want the border: it was drawn outside", w, got)
		}
		if got := pixelAt(picture, 20, size.Y); !closeTo(got, page) {
			t.Errorf("width %d: the row beyond the box is %v, want the page: the border spilled", w, got)
		}
		if got := pixelAt(picture, size.X, 15); !closeTo(got, page) {
			t.Errorf("width %d: the column beyond the box is %v, want the page: the border spilled", w, got)
		}
	}
}

// TestACornerAskedForPastTheLimitIsAPill fixes the cap on a radius. A product
// that writes 999 points for "as round as it goes" handed the painter a corner
// larger than the box, the two arcs of one edge crossed before they met, and the
// edge was a notch. The corner is capped at half of the shorter side for every
// box the package draws.
func TestACornerAskedForPastTheLimitIsAPill(t *testing.T) {
	ink := color.NRGBA{R: 255, A: 255}
	style := theme.Style{Background: theme.Colour(ink), Radius: theme.Pt(999)}
	size := image.Pt(80, 20)
	picture := shoot(t, theme.Light, 100, 40, boxOf(size, style))

	for _, at := range []image.Point{{40, 0}, {40, 19}, {0, 10}, {79, 10}, {40, 10}} {
		if got := pixelAt(picture, at.X, at.Y); !closeTo(got, ink) {
			t.Errorf("(%d,%d) is %v, want the fill: the long edge of a pill is not notched", at.X, at.Y, got)
		}
	}
	page := theme.New(theme.Light).Colours.Background
	if got := pixelAt(picture, 0, 0); !closeTo(got, page) {
		t.Errorf("the corner is %v, want the page: a pill has round ends", got)
	}
}

// TestAnOutlineButtonHasTheBorderOfAField fixes that the border of a button is
// drawn the way a field's is. A button is a press target and clips to its own
// size, and its border was stroked on the edge, so half of it was cut: one pixel
// where the field beside it had two.
func TestAnOutlineButtonHasTheBorderOfAField(t *testing.T) {
	scheme := theme.Dark
	var entry Input
	picture, _ := photograph(t, scheme, 200, 80, func(c ayra.Context) ayra.Dimensions {
		return InputProps{}.Layout(c, &entry)
	})
	fieldRows := borderRows(picture, picture.Bounds().Dx()/4, edgeOf(picture, picture.Bounds().Dx()/4))

	var state Button
	picture, _ = photograph(t, scheme, 200, 80, func(c ayra.Context) ayra.Dimensions {
		c.Constraints.Min.X = 0
		return ButtonProps{Label: "Save", Variant: Outline}.Layout(c, &state)
	})
	if got := borderRows(picture, 2*20, edgeOf(picture, 2*20)); got != fieldRows {
		t.Errorf("the outline button's border is %d pixels where the field's is %d", got, fieldRows)
	}
}

// edgeOf is the colour of the outermost line of a control, read down the column
// x from the top of the picture: what a border comes out as on the page is the
// picture's to say and not the palette's, because the dark scheme's is
// translucent.
func edgeOf(picture *image.RGBA, x int) color.NRGBA {
	middle := picture.RGBAAt(x, picture.Bounds().Dy()/4)
	for y := 0; y < 8; y++ {
		if got := picture.RGBAAt(x, y); got != middle {
			return color.NRGBA{R: got.R, G: got.G, B: got.B}
		}
	}
	return color.NRGBA{}
}
