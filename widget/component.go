package widget

import (
	"image"
	"image/color"
	"math"

	"github.com/arandu-io/ayra"
	"github.com/arandu-io/ayra/engine/font"
	"github.com/arandu-io/ayra/engine/layout"
	"github.com/arandu-io/ayra/engine/op"
	"github.com/arandu-io/ayra/engine/op/clip"
	"github.com/arandu-io/ayra/engine/op/paint"
	"github.com/arandu-io/ayra/engine/text"
	"github.com/arandu-io/ayra/engine/unit"
	engine "github.com/arandu-io/ayra/engine/widget"

	"github.com/arandu-io/ayra/theme"
)

// ComponentProps is what every restylable widget takes besides its own data: a
// variant of the product's own, and the style of each named part of this one
// instance. It is the counterpart of Kyse's ComponentProps and is embedded in
// the same way.
//
//	widget.ButtonProps{
//		Label: "Pagar",
//		ComponentProps: widget.ComponentProps{
//			Custom: "brand",
//			Parts:  theme.Parts{"root": {Radius: theme.Pt(999)}},
//		},
//	}
//
// A widget that takes it publishes the parts it draws through PartNames, by the
// names the web component publishes in data-part, and a test compares that list
// with what the widget resolves. The theme holds the same thing for the whole
// application -- [theme.Theme.Look] -- and a variant the product names is
// registered in [theme.Theme.Variants]; the instance beats both.
//
// Kyse's Theme field, which writes data-theme on one element, has a smaller
// counterpart here: the theme is a value on the context, so a subtree drawn in
// another one is drawn with another Context.
type ComponentProps = theme.Component

// Everything below is the set of primitives the widgets of this package are
// written from, exported so that a widget of the product's own -- a licence
// plate, a camera card -- is written from the same ones and looks like the other
// fifty-nine instead of a copy of them. A primitive here takes a resolved
// [theme.Style]; asking the theme for one is [theme.Theme.Resolve].

// Surface draws the shape a [theme.Style] describes behind a widget and answers
// the room the widget took: its background, its border and the width of it, its
// radius, and the padding around the content.
//
// It lays the content out first, without drawing, to learn how much there is to
// cover, and paints the background underneath afterwards. Written per widget,
// one of them eventually paints the fill over its own text.
//
// A radius or a border width the style leaves unset is the control's: the
// theme's radius and a hairline.
func Surface(c ayra.Context, s theme.Style, content ayra.Widget) ayra.Dimensions {
	radius := controlRadius(c)
	if s.Radius.IsSet() {
		radius = c.Dp(unit.Dp(s.Radius.Points()))
	}
	width := hairline(c)
	if s.BorderWidth.IsSet() {
		width = c.Dp(unit.Dp(s.BorderWidth.Points()))
	}

	inner := content
	if s.Padding.IsSet() {
		inner = func(c ayra.Context) ayra.Dimensions {
			return insetOf(s.Padding).Layout(c.Context, func(gtx layout.Context) layout.Dimensions {
				return content(c.With(gtx))
			})
		}
	}
	return surfaceWidth(c, s.Background.NRGBA(), s.Border.NRGBA(), radius, width, inner)
}

// Hairline is one point, and never less than one pixel: the width a border has
// when nobody asked for another. At one pixel per point a rounded hairline is
// zero, and zero is not a thin line, it is no line.
func Hairline(c ayra.Context) int { return hairline(c) }

// ControlRadius is the corner every control shares, in pixels.
func ControlRadius(c ayra.Context) int { return controlRadius(c) }

// TextOptions are the choices about a line of text that are not its look.
type TextOptions struct {
	// MaxLines caps the height. Zero is as many as the text needs.
	MaxLines int
	// Align is where the text sits in the room it was given.
	Align text.Alignment
	// Monospace sets it in the theme's monospace face.
	Monospace bool
}

// DrawText is the one place text is put on screen: the content in the font and
// ink a [theme.Style] says. An unset size is the theme's body size and an unset
// foreground is the theme's foreground, and the face and weight go through the
// theme's scale, so a product's own fonts reach the widgets written from this.
func DrawText(c ayra.Context, content string, s theme.Style, o TextOptions) ayra.Dimensions {
	if !s.Foreground.IsSet() {
		s.Foreground = theme.Colour(c.Theme.Colours.Foreground)
	}
	base := font.Font{}
	if o.Monospace {
		base.Typeface = theme.MonoTypeface
	}
	return drawPart(c, content, s, unit.Sp(c.Theme.Type.Body), o.MaxLines, o.Align, base)
}

// Fade is a colour with half of its alpha: the same colour, see-through.
//
// It is not what this package's own widgets use to say "not now". The painter
// mixes alpha in linear light, so half of the alpha of black over a white page
// is a grey of about 188 and not of 128 -- about 1.9 to 1 against the page, and
// fainter than the placeholder of a field that is switched on -- and the half
// of a colour over another mark lets the mark underneath show through. A
// disabled widget of this package is drawn from an opaque colour mixed with the
// page instead ([unavailable]), which needs the theme, and this function has no
// theme to ask. Fade stays what it was, a translucent copy of a colour, for the
// caller who wants exactly that.
func Fade(c color.NRGBA) color.NRGBA {
	c.A /= 2
	return c
}

// Press is a fill as it looks while the pointer is over it or on it. A fill with
// nothing to darken answers a wash instead.
func Press(c color.NRGBA, held bool) color.NRGBA { return press(c, held) }

// Announce gives a widget a node of its own in the tree a screen reader walks,
// and describes it. The area stays open until the returned function is called,
// and the caller keeps it open across the content.
func Announce(c ayra.Context, size image.Point, a Announcement) (close func()) {
	return announce(c, size, a)
}

// Clickable is the state half of a widget that can be pressed: what a button
// remembers between frames, for a widget the product draws itself. The caller
// holds it, one per widget; one value drawn twice is one widget in two places.
type Clickable struct {
	click engine.Clickable
}

// Clicked reports a completed press, once, and consumes it. Ask before drawing,
// so that what the press changes is on the screen in the same frame.
func (p *Clickable) Clicked(c ayra.Context) bool { return p.click.Clicked(c.Context) }

// Pressed reports whether the widget is held down right now.
func (p *Clickable) Pressed() bool { return p.click.Pressed() }

// Hovered reports whether the pointer is over the widget.
func (p *Clickable) Hovered() bool { return p.click.Hovered() }

// Layout draws the content as the press target and returns the room it took.
// A disabled widget is drawn from a context that is [layout.Context.Disabled],
// which is no target for the pointer or the keyboard.
func (p *Clickable) Layout(c ayra.Context, content ayra.Widget) ayra.Dimensions {
	return p.click.Layout(c.Context, func(gtx layout.Context) layout.Dimensions {
		return content(c.With(gtx))
	})
}

// insetOf is a style's padding as the layout engine takes it.
func insetOf(i theme.Insets) layout.Inset {
	return layout.Inset{Top: unit.Dp(i.Top), Right: unit.Dp(i.Right), Bottom: unit.Dp(i.Bottom), Left: unit.Dp(i.Left)}
}

// paintShape fills and strokes the rounded rectangle of a size, under a style
// whose radius and border width are already in pixels. It is the one place the
// package draws a box: every surface, badge, skeleton, bar and avatar goes
// through it, so the two rules below are written once.
//
// The border is drawn inside the box, as a CSS border is. A stroke is centred on
// the path it follows, so one drawn along the edge puts half of its width
// outside: where nothing clips it, the border is a pixel wider than asked and
// spills over its neighbour; where the control is a press target, which clips to
// its own size, the outer half is cut off and the border is a pixel thinner. In
// the dark scheme at two pixels to the point the same hairline was two pixels on
// a field and one on an outline button, in the one form. So the shape is
// clipped to itself and stroked at twice the width, and exactly the inner half
// is left -- which holds for an odd width as well, where there is no whole pixel
// to pull the path in by.
//
// The radius is capped at half of the shorter side, the most a rounded rectangle
// can have ([fitRadius]); a product that writes 999 for a pill gets a pill.
func paintShape(c ayra.Context, size image.Point, fill, border color.NRGBA, radius, width int) {
	shape := clip.UniformRRect(image.Rectangle{Max: size}, fitRadius(radius, size))
	if fill.A > 0 {
		paint.FillShape(c.Ops, fill, shape.Op(c.Ops))
	}
	if border.A > 0 && width > 0 {
		inside := shape.Push(c.Ops)
		stroke := clip.Stroke{Path: shape.Path(c.Ops), Width: float32(2 * width)}
		paint.FillShape(c.Ops, border, stroke.Op())
		inside.Pop()
	}
}

// fitRadius is a corner no larger than half of the shorter side of the shape it
// rounds, which is the most a rounded rectangle can have. Past that the two
// arcs on one edge cross before they meet, and what is drawn is a notch where a
// curve was asked for -- which is what CSS's "rounded as far as it goes" is, and
// what a product writes as a radius of 999 when it wants a pill.
func fitRadius(radius int, size image.Point) int {
	return max(min(radius, min(size.X, size.Y)/2), 0)
}

// surfaceWidth is surface with the border width chosen.
func surfaceWidth(c ayra.Context, fill, border color.NRGBA, radius, width int, content ayra.Widget) ayra.Dimensions {
	measure := op.Record(c.Ops)
	dims := content(c)
	drawn := measure.Stop()

	paintShape(c, dims.Size, fill, border, radius, width)

	drawn.Add(c.Ops)
	return dims
}

// withRoot draws a widget inside its root part: the outermost shape it draws,
// restyled from the theme's look, the registered variant and the instance. A
// widget that has nothing registered for its root is drawn as it always was, and
// the check that says so is a comparison of two values, so the common case costs
// nothing.
func withRoot(c ayra.Context, name, variant string, inst ComponentProps, content ayra.Widget) ayra.Dimensions {
	root := c.Theme.Resolve(name, "root", inst.VariantName(variant), theme.Style{}, inst)
	if root == (theme.Style{}) {
		return content(c)
	}
	return Surface(c, root, content)
}

// unavailable is a colour as it reads at half opacity over the theme's page: the
// opaque colour halfway between it and the page, mixed in the encoded values the
// way a stylesheet's opacity does. It is the one way a widget of this package
// says "not now", without the palette naming a grey for it.
//
// A colour with no alpha draws nothing and stays that way, and one that is partly
// transparent -- a hairline, the dark scheme's input colour -- is first taken to
// what it already comes to over the page.
//
// Opaque on purpose, and not half of the alpha ([Fade]). The painter mixes in
// linear light, so half the alpha of black over white is a grey of about 188 and
// not of 128, under two to one against the page. And half of the alpha is wrong
// for a mark that sits on another mark -- the knob on its track, the thumb on the
// filled part of a slider, the tick in its box -- because the one underneath
// shows through the one on top. Kyse's stylesheet fades the whole control as one,
// which is each colour mixed with the page and then laid over each other, and
// that is what this answers.
func unavailable(t theme.Theme, c color.NRGBA) color.NRGBA {
	if c.A == 0 {
		return c
	}
	page := t.Colours.Background
	alpha := float32(c.A) / 255
	mix := func(ink, ground uint8) uint8 {
		over := float32(ink)*alpha + float32(ground)*(1-alpha)
		return uint8((over+float32(ground))/2 + 0.5)
	}
	return color.NRGBA{R: mix(c.R, page.R), G: mix(c.G, page.G), B: mix(c.B, page.B), A: 255}
}

// disabledAlpha is the opacity a whole picture is drawn at to come out as half of
// itself over the theme's page: [unavailable] for a layer that is too many marks
// to colour one by one. A layer is mixed in linear light, where the half that
// reads as half is about four fifths of black over a light page and about a fifth
// of white over a dark one.
func disabledAlpha(t theme.Theme) float32 {
	page := t.Colours.Background
	if 0.2126*float32(page.R)+0.7152*float32(page.G)+0.0722*float32(page.B) > 127 {
		return 0.786
	}
	return 0.216
}

// translucent answers ink as it has to be handed to the painter to land where
// the browser puts it when it is mixed over the ground at the given strength.
// It is the one way a widget of this package draws a tint of a colour.
//
// The browser mixes the colours as they are written, so "10 percent of this
// over that" is a tenth of one added to nine tenths of the other, channel by
// channel. The painter does not: it converts both to linear light, mixes there
// and converts back. Handing it a straight alpha of 10 percent therefore draws
// a wash that is far too strong on a dark ground -- a tenth of near-white over
// near-black comes out at a third of the way up -- and far too weak on a light
// one, where the same tenth of near-black barely marks the white. That is why
// the shade of every icon, the tint of a failure and the mark behind a search
// hit were heavy in one scheme and invisible in the other.
//
// So the alpha is solved for instead of written: the one that, mixed the way
// the painter mixes, lands on what the browser's mix lands on. The ground is
// what the colour is drawn over, which for a thing on a page is the page.
func translucent(ink, ground color.NRGBA, strength float32) color.NRGBA {
	in := [3]float64{linearLight(ink.R), linearLight(ink.G), linearLight(ink.B)}
	under := [3]float64{linearLight(ground.R), linearLight(ground.G), linearLight(ground.B)}
	wanted := [3]uint8{
		mixed(ink.R, ground.R, strength), mixed(ink.G, ground.G, strength), mixed(ink.B, ground.B, strength),
	}

	// Three channels and one alpha: the least-squares one, which is exact when
	// the ink and the ground are greys and as close as one number gets when they
	// are not.
	var along, across float64
	for i := range in {
		span := in[i] - under[i]
		along += (linearLight(wanted[i]) - under[i]) * span
		across += span * span
	}
	alpha := float64(strength)
	if across > 0 {
		alpha = along / across
	}
	ink.A = uint8(min(max(alpha, 1.0/255), 1)*255 + 0.5)
	return ink
}

// mixed is the browser's mix of two channels: strength of the first and the rest
// of the second.
func mixed(ink, ground uint8, strength float32) uint8 {
	return uint8(float32(ink)*strength + float32(ground)*(1-strength) + 0.5)
}

// linearLight is a channel as the painter mixes it: the brightness the number
// stands for, from 0 to 1, and not the number.
func linearLight(channel uint8) float64 {
	v := float64(channel) / 255
	if v <= 0.04045 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}
