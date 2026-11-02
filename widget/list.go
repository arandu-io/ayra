package widget

import (
	"image"
	"image/color"

	"github.com/arandu-io/ayra"
	"github.com/arandu-io/ayra/engine/layout"
	"github.com/arandu-io/ayra/engine/op"
	"github.com/arandu-io/ayra/engine/op/clip"
	"github.com/arandu-io/ayra/engine/op/paint"
	"github.com/arandu-io/ayra/engine/text"
	"github.com/arandu-io/ayra/engine/unit"
	"github.com/arandu-io/ayra/theme"
)

// ItemProps is one row of a list: a title, a line under it, and something on
// the right.
//
// It is a control rather than a layout somebody writes per screen, because a
// list whose rows are each written separately is a list whose rows drift a
// point apart -- and the drift is only visible when two of them are on screen
// at once, which is always.
type ItemProps struct {
	// ComponentProps is what the caller changes on this one instance: a variant
	// of the product's own, and the style of each named part. The widget
	// publishes "root", the outermost shape it draws, and the parts its
	// PartNames lists.
	ComponentProps
	// Title is the row's own name.
	Title string
	// Body is the line under it. Empty draws the title alone.
	Body string
	// Pressable makes the whole row answer a press. A row that is not
	// pressable is information; one that is, is navigation.
	Pressable bool
	// Selected draws it as the current one.
	Selected bool
}

// PartNames are the parts this widget publishes, by the names the web
// component publishes in data-part.
func (p ItemProps) PartNames() []string { return []string{"root"} }

// Layout draws the row with whatever the caller puts on its right.
func (p ItemProps) Layout(c ayra.Context, state *Button, trailing ayra.Widget) ayra.Dimensions {
	return withRoot(c, "item", "default", p.ComponentProps, func(c ayra.Context) ayra.Dimensions {
		return p.layout(c, state, trailing)
	})
}

// layout is Layout without the root part around it.
func (p ItemProps) layout(c ayra.Context, state *Button, trailing ayra.Widget) ayra.Dimensions {
	draw := func(c ayra.Context) ayra.Dimensions {
		fill := p.fillWhile(c, state)
		return surface(c, fill, p.edge(c), controlRadius(c), func(c ayra.Context) ayra.Dimensions {
			return layout.Inset{Top: 10, Bottom: 10, Left: 12, Right: 12}.Layout(c.Context, func(gtx layout.Context) layout.Dimensions {
				inner := c.With(gtx)
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(inner.Context,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return p.lines(inner.With(gtx))
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if trailing == nil {
							return layout.Dimensions{}
						}
						side := inner.With(gtx)
						side.Constraints.Min = image.Point{}
						return trailing(side)
					}),
				)
			})
		})
	}

	if !p.Pressable {
		return draw(c)
	}
	return state.click.Layout(c.Context, func(gtx layout.Context) layout.Dimensions {
		return draw(c.With(gtx))
	})
}

// fill is the colour a row paints behind itself.
//
// Nothing at all when the row is not the current one, so that it takes the
// colour of whatever it was put on. It painted the page's own background, and
// that is only invisible on the page. Inside a panel it is a block of the wrong
// colour on every row: in the dark scheme a popover is lighter than the page,
// so every menu entry and every option of a list drew a darker rectangle inside
// it. On a muted surface it is worse the other way -- a muted surface and the
// colour a chosen row uses are one value in the light scheme, so an unchosen
// row was a white block and the chosen one vanished into its background.
//
// It is a function because that is the whole of one decision, and a decision
// written inline is one no test can ask about without drawing the row onto a
// ground where the fault is invisible -- which is the ground it was written and
// looked at on.
func (p ItemProps) fill(c ayra.Context) color.NRGBA {
	if p.Selected {
		return c.Theme.Colours.Accent
	}
	return color.NRGBA{}
}

// fillWhile is the colour a row paints behind itself, with the pointer on it
// counted.
//
// A row that answers a press says so when the pointer is over it: a wash of the
// row's own ink, the one the buttons use, drawn only on a row that is not the
// current one -- the current row already has a fill, and a wash over it would be
// a second mark on the one row that needs none. Without it a menu, a sidebar and
// a tree were lists of text that gave no sign which of them a press would land
// on.
func (p ItemProps) fillWhile(c ayra.Context, state *Button) color.NRGBA {
	fill := p.fill(c)
	if !p.Pressable || p.Selected || state == nil || !(state.Hovered() || state.Pressed()) {
		return fill
	}
	return inkWash(c.Theme.Colours.Foreground, state.Pressed())
}

// edge is the line a row draws around itself.
//
// Only the current one draws one, and it is what marks that row when the fill
// cannot. The palette gives a muted surface and a chosen row one value in the
// light scheme, so a chosen row on a muted area is the colour it is sitting on
// and nothing about it is different -- a mark that disappears exactly where a
// list is most often put.
//
// A second mark rather than a different colour, because the colour is the
// palette's and the palette is generated from the one the browser half uses.
// Two halves of a product whose chosen rows were different colours would be two
// products.
func (p ItemProps) edge(c ayra.Context) color.NRGBA {
	if p.Selected {
		return c.Theme.Colours.Ring
	}
	return color.NRGBA{}
}

// lines draws the title and whatever is under it.
func (p ItemProps) lines(c ayra.Context) ayra.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(c.Context,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return drawText(c.With(gtx), p.Title, unit.Sp(c.Theme.Type.Body), c.Theme.Colours.Foreground, 1, text.Start, plain())
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if p.Body == "" {
				return layout.Dimensions{}
			}
			return layout.Inset{Top: 2}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return drawText(c.With(gtx), p.Body, unit.Sp(c.Theme.Type.Small), c.Theme.Colours.MutedForeground, 1, text.Start, plain())
			})
		}),
	)
}

// MeterProps is a measured value inside a range, drawn as a bar.
//
// It is not a [ProgressProps] with a different name. Progress is work going
// somewhere and ends; a meter is a level that goes up and down -- disk used,
// seats taken, a budget spent -- and never finishes. Drawing one as the other
// tells somebody their disk is loading.
type MeterProps struct {
	// ComponentProps is what the caller changes on this one instance: a variant
	// of the product's own, and the style of each named part. The widget
	// publishes "root", the outermost shape it draws, and the parts its
	// PartNames lists.
	ComponentProps
	// Value, Low and High are the reading and the range it sits in. When Low
	// and High are both zero the range is nought to one.
	Value float32
	Low   float32
	High  float32
	// Over marks the bar as past what it should be, for a quota that has been
	// exceeded rather than merely filled.
	Over bool
}

// PartNames are the parts this widget publishes, by the names the web
// component publishes in data-part.
func (p MeterProps) PartNames() []string { return []string{"root"} }

// Layout draws the meter across the width it was given.
func (p MeterProps) Layout(c ayra.Context) ayra.Dimensions {
	return withRoot(c, "meter", "default", p.ComponentProps, func(c ayra.Context) ayra.Dimensions {
		return p.layout(c)
	})
}

// layout is Layout without the root part around it.
func (p MeterProps) layout(c ayra.Context) ayra.Dimensions {
	low, high := p.Low, p.High
	if low == 0 && high == 0 {
		high = 1
	}
	if high <= low {
		// A range that does not increase has no position in it, and a division
		// by its width is an infinity that draws a bar off the screen.
		high = low + 1
	}

	fraction := (p.Value - low) / (high - low)
	fraction = min(max(fraction, 0), 1)

	height := c.Dp(unit.Dp(8))
	width := c.Constraints.Max.X

	track := image.Rectangle{Max: image.Pt(width, height)}
	paint.FillShape(c.Ops, c.Theme.Colours.Muted, clip.UniformRRect(track, height/2).Op(c.Ops))

	ink := c.Theme.Colours.Foreground
	if p.Over {
		ink = c.Theme.Colours.Destructive
	}
	if filled := int(float32(width) * fraction); filled > 0 {
		bar := image.Rect(0, 0, max(filled, height), height)
		paint.FillShape(c.Ops, ink, clip.UniformRRect(bar, height/2).Op(c.Ops))
	}

	return ayra.Dimensions{Size: track.Max}
}

// squareCell is the look of one button inside a group: no rounding of its own.
//
// A button rounds all four of its corners, and a chosen cell in the middle of a
// row is filled against its neighbours, so its inner corners were drawn as notches
// cut out of the divider on either side -- the chosen segment looked bitten. The
// corners that are round are the group's, and the group cuts the row to them.
var squareCell = ComponentProps{Parts: theme.Parts{"root": {Radius: theme.Pt(0)}}}

// ButtonGroupProps is a set of buttons that belong together.
//
// They are drawn as one object with divisions rather than as buttons with a gap
// between them, and that is the whole point: a gap says "three choices", and a
// joined row says "one choice, three values".
type ButtonGroupProps struct {
	// ComponentProps is what the caller changes on this one instance: a variant
	// of the product's own, and the style of each named part. The widget
	// publishes "root", the outermost shape it draws, and the parts its
	// PartNames lists.
	ComponentProps
	// Labels are the buttons, in order.
	Labels []string
	// Selected is the index drawn as chosen, or -1 for a group where pressing
	// is an action rather than a choice.
	Selected int
	// Size is how much room each takes. Zero is the one a toolbar is built
	// from.
	Size Size
}

// PartNames are the parts this widget publishes, by the names the web
// component publishes in data-part.
func (p ButtonGroupProps) PartNames() []string { return []string{"root"} }

// Group is the state half: the press on each button.
//
// It holds the buttons themselves rather than their clickables, so that what
// reaches ButtonProps.Layout is the one that has been there since the first
// frame. Handing it a copy is the defect this exists to avoid: a clickable
// copied per frame never sees the release of its own press, so the button can
// be held down and never fires.
type Group struct {
	buttons []Button
}

// Clicked reports which button was pressed, and -1 when none was.
func (g *Group) Clicked(c ayra.Context) int {
	for index := range g.buttons {
		if g.buttons[index].click.Clicked(c.Context) {
			return index
		}
	}
	return -1
}

// Layout draws the group and returns the room it took.
//
// The buttons are measured before anything is drawn, because the dividers
// between them need a height and a flex child cannot know its siblings'. Read
// from the constraints instead, a divider takes the height of the room the
// group was given -- which drew two rules straight down the screen, through
// everything under the group.
func (p ButtonGroupProps) Layout(c ayra.Context, state *Group) ayra.Dimensions {
	return withRoot(c, "buttongroup", "default", p.ComponentProps, func(c ayra.Context) ayra.Dimensions {
		return p.layout(c, state)
	})
}

// layout is Layout without the root part around it.
func (p ButtonGroupProps) layout(c ayra.Context, state *Group) ayra.Dimensions {
	for len(state.buttons) < len(p.Labels) {
		state.buttons = append(state.buttons, Button{})
	}

	size := p.Size
	if size == Medium {
		size = Small
	}

	inner := c
	inner.Constraints.Min = image.Point{}

	drawn := make([]op.CallOp, len(p.Labels))
	sizes := make([]image.Point, len(p.Labels))
	height := 0

	// cell lays one button out at no less than a height, which is how a cell
	// shorter than its neighbours is brought up to them.
	cell := func(index, least int) {
		variant := Ghost
		if index == p.Selected {
			variant = Secondary
		}

		room := inner
		room.Constraints.Min.Y = least
		record := op.Record(inner.Ops)
		sizes[index] = ButtonProps{ComponentProps: squareCell, Label: p.Labels[index], Variant: variant, Size: size}.Layout(room, &state.buttons[index]).Size
		drawn[index] = record.Stop()
	}

	for index := range p.Labels {
		cell(index, 0)
		height = max(height, sizes[index].Y)
	}
	// The cells are one object, so they are one height: a cell whose label is
	// shorter than another's is laid out again to the taller, with its label in
	// the middle of it. Left at its own height it filled a shorter box than the
	// row, with the slack under it.
	for index := range p.Labels {
		if sizes[index].Y < height {
			cell(index, height)
		}
	}

	thickness := hairline(c)
	width := 0
	for index, size := range sizes {
		if index > 0 {
			width += thickness
		}
		width += size.X
	}

	total := image.Pt(width, height)
	radius := controlRadius(c)
	shape := clip.UniformRRect(image.Rectangle{Max: total}, fitRadius(radius, total))
	paintShape(c, total, c.Theme.Colours.Background, color.NRGBA{}, radius, 0)

	// The cells are cut to the shape of the group rather than each rounding its
	// own corners, which is what makes them one object.
	cut := shape.Push(c.Ops)
	at := 0
	for index := range p.Labels {
		if index > 0 {
			rule := image.Rect(at, 0, at+thickness, height)
			paint.FillShape(c.Ops, c.Theme.Colours.Border, clip.Rect(rule).Op())
			at += thickness
		}

		offset := op.Offset(image.Pt(at, 0)).Push(c.Ops)
		drawn[index].Add(c.Ops)
		offset.Pop()
		at += sizes[index].X
	}
	cut.Pop()

	// The group's outline goes over the cells, inside the box like every border.
	paintShape(c, total, color.NRGBA{}, c.Theme.Colours.Border, radius, thickness)

	return ayra.Dimensions{Size: total}
}
