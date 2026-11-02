package widget

import (
	"image"
	"image/color"
	"testing"

	"github.com/arandu-io/ayra"
	"github.com/arandu-io/ayra/engine/font/gofont"
	"github.com/arandu-io/ayra/engine/layout"
	"github.com/arandu-io/ayra/frame"
	"github.com/arandu-io/ayra/theme"
)

// photograph draws a control the way the catalogue does -- at two pixels to the
// point, which is where a hairline is wider than one pixel and a border drawn on
// the wrong side of its box shows -- and hands back the picture and the room the
// control reported. It skips the test on a machine with no drawing surface,
// because the rest of this package is written so that it fails on a build
// server, and these few cannot be.
//
// The control is drawn inside a column, as every control in a form is, so that
// it is offered a minimum of nothing and takes the room its content asks for.
func photograph(t *testing.T, scheme theme.Scheme, width, height int, control ayra.Widget) (*image.RGBA, image.Point) {
	t.Helper()

	var size image.Point
	screen := func(c ayra.Context) ayra.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(c.Context, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			c := c.With(gtx)
			c.Constraints.Min.X, c.Constraints.Max.X = width*2, width*2
			dims := control(c)
			size = dims.Size
			return dims
		}))
	}
	picture, err := frame.Draw(frame.Options{Width: width, Height: height, Density: 2, Scheme: scheme, Fonts: gofont.Collection()}, screen)
	if err != nil {
		t.Skipf("no drawing surface here: %v", err)
	}
	return picture, size
}

// borderRows counts the pixels along a line that are the colour of a border,
// going down the column x from the top of the picture.
func borderRows(picture *image.RGBA, x int, want color.NRGBA) int {
	rows := 0
	for y := 0; y < picture.Bounds().Dy(); y++ {
		got := picture.RGBAAt(x, y)
		if got.R == want.R && got.G == want.G && got.B == want.B {
			rows++
		}
	}
	return rows
}

// TestADisabledFieldFadesItsPlaceholder fixes that an empty field that is
// unavailable says so in its hint as well as in its border. The hint was left at
// full strength, so in the dark scheme a disabled autocomplete, combobox or
// masked field that had not been filled in was drawn exactly as a live one.
func TestADisabledFieldFadesItsPlaceholder(t *testing.T) {
	for _, scheme := range []theme.Scheme{theme.Light, theme.Dark} {
		c, _ := field(t, scheme, 300)
		props := InputProps{Placeholder: "Where are you", Disabled: true}
		box, hint := props.styles(c, false)

		dimBox, dimHint := props.dimmed(c.Theme, box, hint)

		page := c.Theme.Colours.Background
		// Each is compared as it is seen over the page: a disabled colour is an opaque
		// one halfway to the page, so its alpha says nothing about how strong it is.
		for name, pair := range map[string][2]theme.Style{
			"placeholder": {dimHint, hint},
			"ink":         {dimBox, box},
		} {
			got, was := contrast(onThePage(page, pair[0].Foreground.NRGBA()), page), contrast(onThePage(page, pair[1].Foreground.NRGBA()), page)
			if got >= was {
				t.Errorf("%v: a disabled field's %s is %.2f to 1 against the page, no fainter than a live one's %.2f", scheme, name, got, was)
			}
		}
		if got, was := contrast(onThePage(page, dimBox.Border.NRGBA()), page), contrast(onThePage(page, box.Border.NRGBA()), page); got >= was {
			t.Errorf("%v: a disabled field's border is %.2f to 1 against the page, no fainter than a live one's %.2f", scheme, got, was)
		}

		live := InputProps{Placeholder: "Where are you"}
		liveBox, liveHint := live.dimmed(c.Theme, box, hint)
		if liveBox != box || liveHint != hint {
			t.Errorf("%v: a live field was dimmed", scheme)
		}
	}
}

// TestControlsDrawTheSameBorderWeight fixes the weight of the line round a field,
// a select and a checkbox in one form. A stroke is centred on the path it
// follows, and the select and the checkbox are press targets that clip to their
// own size: the outer half of their border was cut off, so in the dark scheme at
// two pixels to the point the field had a two pixel border and the select and the
// box beside it one.
func TestControlsDrawTheSameBorderWeight(t *testing.T) {
	scheme := theme.Dark
	// What a translucent border comes out as on the page is the picture's to say,
	// not the palette's, so the colour to count is read off the field's own edge.
	var entry Input
	picture, _ := photograph(t, scheme, 200, 80, func(c ayra.Context) ayra.Dimensions {
		return InputProps{}.Layout(c, &entry)
	})
	middle := picture.Bounds().Dx() / 4
	edge := picture.RGBAAt(middle, 0)
	for y := 0; y < 8; y++ {
		if got := picture.RGBAAt(middle, y); got != picture.RGBAAt(middle, 40) {
			edge = got
			break
		}
	}
	want := color.NRGBA{R: edge.R, G: edge.G, B: edge.B}
	page := theme.New(scheme).Colours.Background
	if edge.R == page.R && edge.G == page.G && edge.B == page.B {
		t.Fatal("the field drew no border at all")
	}
	inputRows := borderRows(picture, middle, want)
	if inputRows < 2 {
		t.Fatalf("the field's border is %d pixels, which is not a hairline at two pixels to the point", inputRows)
	}

	var sel Select
	picture, _ = photograph(t, scheme, 200, 80, func(c ayra.Context) ayra.Dimensions {
		return SelectProps{Options: []string{"One"}, Placeholder: "Pick"}.Layout(c, &sel)
	})
	if got := borderRows(picture, middle, want); got != inputRows {
		t.Errorf("the select's border is %d pixels where the field's is %d", got, inputRows)
	}

	var box Toggle
	picture, _ = photograph(t, scheme, 200, 80, func(c ayra.Context) ayra.Dimensions {
		return CheckboxProps{}.Layout(c, &box)
	})
	// Down the middle of the box, which is nine points in.
	if got := borderRows(picture, 2*9, want); got != inputRows {
		t.Errorf("the checkbox's border is %d pixels where the field's is %d", got, inputRows)
	}
}
