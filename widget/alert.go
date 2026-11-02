package widget

import (
	"image/color"
	"math"

	"github.com/arandu-io/ayra"
	"github.com/arandu-io/ayra/engine/font"
	"github.com/arandu-io/ayra/engine/layout"
	"github.com/arandu-io/ayra/engine/text"
	"github.com/arandu-io/ayra/engine/unit"
	"github.com/arandu-io/ayra/theme"
)

// Severity is what an alert is telling somebody, and it decides its colours.
//
// Two, and they are the two the browser half of this product has. A first
// attempt here had four -- note, success, caution, failure -- and the palette
// could not draw them: it is generated from the stylesheet, the stylesheet
// declares no colour for success or for caution, and what came out was a
// warning in pale blue on pale blue that could barely be read.
//
// Inventing the two missing colours here would put a green in the native
// application that no page on the web has. The vocabulary is shared on purpose,
// and this is what sharing it costs: a fifth severity starts in the stylesheet,
// for both sides at once, and arrives here generated.
type Severity uint8

const (
	// Note is something worth saying. Zero, because most of them are.
	Note Severity = iota
	// Failure is something that went wrong.
	Failure
)

// String names the severity, for a diagnostic screen and a test failure.
func (s Severity) String() string {
	if s == Failure {
		return "failure"
	}
	return "note"
}

// AlertProps is what a message about the screen it is on is drawn from.
type AlertProps struct {
	// ComponentProps is what the caller changes on this one instance. An alert
	// publishes "root", "title" and "message".
	ComponentProps
	// Title is the one line somebody reads if they read nothing else.
	Title string
	// Body is the detail. Empty draws the title alone, which is right for a
	// message that fits in one line.
	Body string
	// Severity is how bad the news is. Zero is context.
	Severity Severity

	// endRoom is room kept free at the end of the band, in points, for a mark a
	// widget draws over it: the toast's close.
	endRoom float32
}

// PartNames are the parts this widget publishes, by the names the web
// component publishes in data-part.
func (p AlertProps) PartNames() []string { return []string{"root", "title", "message"} }

// Layout draws the alert and returns the room it took.
//
// It fills the width it is given, unlike a badge: an alert is a band across the
// region it belongs to, and one sized to its text would be a label floating in
// the middle of a form.
func (p AlertProps) Layout(c ayra.Context) ayra.Dimensions {
	fill, ink, border := p.colours(c.Theme)
	variant := p.VariantName(p.Severity.String())

	root := c.Theme.Resolve("alert", "root", variant, theme.Style{
		Background: theme.Colour(fill),
		Border:     theme.Colour(border),
		Padding:    theme.Uniform(12),
	}, p.ComponentProps)
	root.Padding.Right += p.endRoom
	// The title of a note is read in the ink of the page and only the sentence
	// under it is muted, which is the stylesheet's: the band carries "card
	// foreground" and its section the muted one. A note whose title was as grey
	// as its detail had no first line.
	titleInk := ink
	if p.Severity == Note {
		titleInk = c.Theme.Colours.Foreground
	}
	title := c.Theme.Resolve("alert", "title", variant, theme.Style{
		Foreground: theme.Colour(titleInk),
		Font:       theme.Font{Size: theme.Pt(c.Theme.Type.Body)},
	}, p.ComponentProps)
	message := c.Theme.Resolve("alert", "message", variant, theme.Style{
		Foreground: theme.Colour(ink),
		Font:       theme.Font{Size: theme.Pt(c.Theme.Type.Small)},
	}, p.ComponentProps)

	return Surface(c, root, func(c ayra.Context) ayra.Dimensions {
		line := func(c ayra.Context, content string, s theme.Style, face font.Font) ayra.Dimensions {
			return drawPart(c, content, s, unit.Sp(c.Theme.Type.Body), 0, text.Start, face)
		}
		if p.Body == "" {
			return line(c, p.Title, title, semibold())
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(c.Context,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return line(c.With(gtx), p.Title, title, semibold())
			}),
			layout.Rigid(layout.Spacer{Height: 4}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return line(c.With(gtx), p.Body, message, plain())
			}),
		)
	})
}

// colours answers the fill, the ink and the border for this severity.
//
// The fill is the severity's own colour at low opacity and the border is the
// same colour at full, which is one decision rather than eight: a palette that
// named a background for every severity would need one per scheme, and the
// pairs drift.
func (p AlertProps) colours(t theme.Theme) (fill, ink, border color.NRGBA) {
	if p.Severity == Failure {
		return wash(t, t.Colours.Destructive), t.Colours.Destructive, t.Colours.Destructive
	}
	return t.Colours.Muted, t.Colours.MutedForeground, t.Colours.Border
}

// wash is a colour at the strength a background can carry text over: a tenth of
// it over the page in the light scheme and a fifth in the dark one, which is the
// stylesheet's own pair for a tinted fill.
func wash(t theme.Theme, c color.NRGBA) color.NRGBA {
	strength := float32(0.1)
	if t.Scheme == theme.Dark {
		strength = 0.2
	}
	return translucent(c, t.Colours.Background, strength)
}

// translucent answers ink as it has to be handed to the painter to land where
// the browser puts it when it is mixed over the ground at the given strength.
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
