package widget

import (
	"image"
	"image/color"

	"github.com/arandu-io/ayra"
	"github.com/arandu-io/ayra/engine/layout"
	"github.com/arandu-io/ayra/engine/op"
	"github.com/arandu-io/ayra/engine/op/clip"
	"github.com/arandu-io/ayra/engine/op/paint"
	"github.com/arandu-io/ayra/engine/unit"
	engine "github.com/arandu-io/ayra/engine/widget"
	"github.com/arandu-io/ayra/theme"
)

// Toggle is the state half of a control that is either on or off: a checkbox,
// a switch, or one option of a radio group.
//
// One value for all three, because the state is the same state. What differs is
// the drawing.
//
// Changed flips the value whichever control it is. A radio group turns its other
// options off in the caller's own loop, because only the caller knows which
// options are in the group -- nothing here does.
type Toggle struct {
	click engine.Clickable
	on    bool
}

// On reports whether it is set.
func (t *Toggle) On() bool { return t.on }

// Set turns it on or off without a person touching it, for the state a screen
// arrives with.
func (t *Toggle) Set(on bool) { t.on = on }

// Changed reports a completed press and consumes it, having already applied the
// change.
//
// Applied here rather than by the caller because forgetting is silent: the
// control draws its old state, the press appears to do nothing, and the bug
// looks like the pointer missed.
//
// A toggle drawn disabled is no target for the pointer or the keyboard, so it
// reports nothing and its value does not move while it is drawn that way.
func (t *Toggle) Changed(c ayra.Context) bool {
	if !t.click.Clicked(c.Context) {
		return false
	}
	t.on = !t.on
	return true
}

// Hovered reports whether the pointer is over it.
func (t *Toggle) Hovered() bool { return t.click.Hovered() }

// CheckboxProps is what a box somebody ticks is drawn from.
type CheckboxProps struct {
	// ComponentProps is what the caller changes on this one instance: a variant
	// of the product's own, and the style of each named part. The widget
	// publishes "root", the outermost shape it draws, and the parts its
	// PartNames lists.
	ComponentProps
	// Label is the text beside it. A checkbox with no label is a checkbox
	// nobody can describe, so it is drawn but the caller has said something
	// about it elsewhere.
	Label string
	// Disabled draws it as unavailable and stops it answering.
	Disabled bool
}

// PartNames are the parts this widget publishes, by the names the web
// component publishes in data-part.
func (p CheckboxProps) PartNames() []string { return []string{"root"} }

// Layout draws the checkbox and its label, and returns the room they took.
func (p CheckboxProps) Layout(c ayra.Context, state *Toggle) ayra.Dimensions {
	return withRoot(c, "checkbox", "default", p.ComponentProps, func(c ayra.Context) ayra.Dimensions {
		return p.layout(c, state)
	})
}

// layout is Layout without the root part around it.
func (p CheckboxProps) layout(c ayra.Context, state *Toggle) ayra.Dimensions {
	return layoutToggle(c, state, p.Disabled, p.Label, drawBox)
}

// RadioProps is what one option of a set is drawn from.
//
// The group is the caller's: this draws one option and reports when it was
// chosen, and turning the others off is the screen's own loop. A group type
// here would own the options, and a screen whose options come from a server
// would then have to build one every frame.
type RadioProps struct {
	// ComponentProps is what the caller changes on this one instance: a variant
	// of the product's own, and the style of each named part. The widget
	// publishes "root", the outermost shape it draws, and the parts its
	// PartNames lists.
	ComponentProps
	// Label is the text beside it.
	Label string
	// Disabled draws it as unavailable and stops it answering.
	Disabled bool
}

// PartNames are the parts this widget publishes, by the names the web
// component publishes in data-part.
func (p RadioProps) PartNames() []string { return []string{"root"} }

// Layout draws the option and its label.
func (p RadioProps) Layout(c ayra.Context, state *Toggle) ayra.Dimensions {
	return withRoot(c, "radio", "default", p.ComponentProps, func(c ayra.Context) ayra.Dimensions {
		return p.layout(c, state)
	})
}

// layout is Layout without the root part around it.
func (p RadioProps) layout(c ayra.Context, state *Toggle) ayra.Dimensions {
	return layoutToggle(c, state, p.Disabled, p.Label, drawDot)
}

// SwitchProps is what a control that turns something on is drawn from.
//
// It is a switch rather than a checkbox when the change takes effect at once. A
// checkbox is a value in a form that is submitted later, and the difference is
// what somebody expects to happen when they let go.
type SwitchProps struct {
	// ComponentProps is what the caller changes on this one instance: a variant
	// of the product's own, and the style of each named part. The widget
	// publishes "root", the outermost shape it draws, and the parts its
	// PartNames lists.
	ComponentProps
	// Label is the text beside it.
	Label string
	// Disabled draws it as unavailable and stops it answering.
	Disabled bool
}

// PartNames are the parts this widget publishes, by the names the web
// component publishes in data-part.
func (p SwitchProps) PartNames() []string { return []string{"root"} }

// Layout draws the switch and its label.
func (p SwitchProps) Layout(c ayra.Context, state *Toggle) ayra.Dimensions {
	return withRoot(c, "switch", "default", p.ComponentProps, func(c ayra.Context) ayra.Dimensions {
		return p.layout(c, state)
	})
}

// layout is Layout without the root part around it.
func (p SwitchProps) layout(c ayra.Context, state *Toggle) ayra.Dimensions {
	return layoutToggle(c, state, p.Disabled, p.Label, drawTrack)
}

// layoutToggle is the shape all three share: a mark, a gap, and a label, all of
// it one target for the pointer.
//
// One target and not two, because a label that does not answer the press is the
// commonest way a small control becomes hard to hit -- and it is hard to hit in
// exactly the way nobody notices while testing with a mouse.
func layoutToggle(c ayra.Context, state *Toggle, disabled bool, label string, mark func(ayra.Context, *Toggle, bool) ayra.Dimensions) ayra.Dimensions {
	if disabled {
		c.Context = c.Context.Disabled()
	}

	return state.click.Layout(c.Context, func(gtx layout.Context) layout.Dimensions {
		inner := c.With(gtx)
		inner.Constraints.Min = image.Point{}

		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(inner.Context,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return mark(inner.With(gtx), state, disabled)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if label == "" {
					return layout.Dimensions{}
				}
				return layout.Inset{Left: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					ink := inner.Theme.Colours.Foreground
					if disabled {
						ink = fade(ink)
					}
					return drawText(inner.With(gtx), label, unit.Sp(inner.Theme.Type.Body), ink, 1, 0, plain())
				})
			}),
		)
	})
}

// drawBox draws a checkbox: a square that fills and carries a tick when set.
func drawBox(c ayra.Context, state *Toggle, disabled bool) ayra.Dimensions {
	side := c.Dp(unit.Dp(18))
	fill, border, ink := toggleColours(c, state.On(), disabled)

	box := image.Rectangle{Max: image.Pt(side, side)}
	paintBordered(c, box.Max, fill, border, c.Dp(unit.Dp(4)), hairline(c))

	if state.On() {
		drawTick(c, side, ink)
	}

	return ayra.Dimensions{Size: box.Max}
}

// drawTick draws the mark inside a ticked box: Kyse's Check, at the size its
// stylesheet gives the tick of a checkbox, 0.875rem in a box of 1rem, centred.
//
// The browser draws that tick from the stylesheet, as a Lucide check; the one in
// Kyse's own icon set is Check, and this is the same one the Kyse components
// that draw a tick themselves use.
func drawTick(c ayra.Context, side int, ink color.NRGBA) {
	mark := side * innerSideSmall / innerSide
	shift := op.Offset(image.Pt((side-mark)/2, (side-mark)/2)).Push(c.Ops)
	drawInner(c, innerIcon("checkbox", "Check"), mark, ink, 0)
	shift.Pop()
}

// drawDot draws a radio option: a circle with a smaller one inside when set.
func drawDot(c ayra.Context, state *Toggle, disabled bool) ayra.Dimensions {
	side := c.Dp(unit.Dp(18))
	fill, border, ink := toggleColours(c, state.On(), disabled)

	circle := image.Rectangle{Max: image.Pt(side, side)}
	paintBordered(c, circle.Max, fill, border, side/2, hairline(c))

	if state.On() {
		inset := side / 4
		dot := image.Rect(inset, inset, side-inset, side-inset)
		paint.FillShape(c.Ops, ink, clip.UniformRRect(dot, (side-2*inset)/2).Op(c.Ops))
	}

	return ayra.Dimensions{Size: circle.Max}
}

// drawTrack draws a switch: a track with a knob at one end.
func drawTrack(c ayra.Context, state *Toggle, disabled bool) ayra.Dimensions {
	height := c.Dp(unit.Dp(20))
	width := c.Dp(unit.Dp(36))
	track, knob := switchColours(c, state.On(), disabled)

	rail := image.Rectangle{Max: image.Pt(width, height)}
	shape := clip.UniformRRect(rail, height/2)
	paint.FillShape(c.Ops, track, shape.Op(c.Ops))

	margin := max(c.Dp(unit.Dp(2)), 2)
	size := height - 2*margin
	left := margin
	if state.On() {
		left = width - margin - size
	}
	handle := image.Rect(left, margin, left+size, margin+size)
	paint.FillShape(c.Ops, knob, clip.UniformRRect(handle, size/2).Op(c.Ops))

	return ayra.Dimensions{Size: rail.Max}
}

// switchColours answers the colour of a switch's track and of its knob.
//
// Kyse's stylesheet, which this follows: the track is the primary when the
// switch is on and the input colour when it is off, with no border; the knob is
// the page's own colour, except in the dark scheme where it is the foreground
// when off and the primary's foreground when on.
//
// The off knob used to be the mark colour of the other two controls, and the
// mark of an unticked checkbox is nothing at all -- so an off switch drew a
// bare track with no knob on it, which is a rounded rectangle and not a switch.
// It is a function because it is the whole of one decision, and a decision
// written inline is one no test can ask about without drawing the control and
// reading pixels.
func switchColours(c ayra.Context, on, disabled bool) (track, knob color.NRGBA) {
	t := c.Theme
	switch {
	case on && t.Scheme == theme.Dark:
		track, knob = t.Colours.Primary, t.Colours.PrimaryForeground
	case on:
		track, knob = t.Colours.Primary, t.Colours.Background
	case t.Scheme == theme.Dark:
		track, knob = t.Colours.Input, t.Colours.Foreground
		// Kyse draws the dark off track at four fifths of the input colour.
		track.A = uint8(int(track.A) * 4 / 5)
	default:
		track, knob = t.Colours.Input, t.Colours.Background
	}

	if disabled {
		return unavailable(c, track), unavailable(c, knob)
	}
	return track, knob
}

// toggleColours answers the fill, the border and the mark for a control that is
// on or off.
//
// Half opacity says "not now" rather than a grey of its own, for the reason a
// button gives: a grey per state is a colour the palette has to name, and every
// name is a chance for one of them to be wrong. The border is the input colour,
// as Kyse's `border-input` has it, and not the border colour: in the dark scheme
// the two are different strengths, and a checkbox whose outline was weaker than
// the field beside it was the odd one out of every form.
func toggleColours(c ayra.Context, on, disabled bool) (fill, border, ink color.NRGBA) {
	transparent := color.NRGBA{}

	fill, border, ink = transparent, c.Theme.Colours.Input, transparent
	if on {
		fill, border, ink = c.Theme.Colours.Primary, transparent, c.Theme.Colours.PrimaryForeground
	}

	if disabled {
		fill, border, ink = unavailable(c, fill), unavailable(c, border), unavailable(c, ink)
	}
	return fill, border, ink
}

// unavailable is a colour at half strength on the page, as an opaque colour.
//
// Opaque on purpose. Half of the alpha is what [fade] does, and it is right for
// something that sits on the page alone; it is wrong for a mark that sits on
// another mark -- the knob on its track, the thumb on the filled part of a
// slider, the tick in its box -- because the one underneath shows through the
// one on top. Kyse's stylesheet fades the whole control as one, which is each
// of them mixed with the page and then laid over each other, and that is what
// this answers. A colour with nothing in it stays nothing.
func unavailable(c ayra.Context, ink color.NRGBA) color.NRGBA {
	if ink.A == 0 {
		return ink
	}
	page := c.Theme.Colours.Background
	mix := func(over, under uint8, alpha int) uint8 {
		return uint8((int(over)*alpha + int(under)*(255-alpha) + 127) / 255)
	}
	// First as it would be seen on the page, then half of that on the page.
	a := int(ink.A)
	seen := color.NRGBA{R: mix(ink.R, page.R, a), G: mix(ink.G, page.G, a), B: mix(ink.B, page.B, a), A: 255}
	return color.NRGBA{R: mix(seen.R, page.R, 128), G: mix(seen.G, page.G, 128), B: mix(seen.B, page.B, 128), A: 255}
}
