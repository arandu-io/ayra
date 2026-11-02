package widget_test

import (
	"testing"

	"github.com/arandu-io/ayra"
	"github.com/arandu-io/ayra/theme"
	"github.com/arandu-io/ayra/widget"
)

// TestTheTitleOfANoteIsReadInTheInkOfThePage: only the sentence under it is
// muted. A note whose title was as grey as its detail had no first line.
func TestTheTitleOfANoteIsReadInTheInkOfThePage(t *testing.T) {
	for name, scheme := range map[string]theme.Scheme{"light": theme.Light, "dark": theme.Dark} {
		th := theme.New(scheme)
		picture := contentPicture(t, scheme, 220, 60, func(c ayra.Context) ayra.Dimensions {
			return widget.AlertProps{Title: "Saved"}.Layout(c)
		})
		// The band is the muted fill, so the ink is what is furthest from it.
		got := strongestInk(picture, th.Colours.Muted)
		if gap := absDiff(got.R, th.Colours.Foreground.R); gap > 40 {
			t.Errorf("%s: the title of a note is drawn at %v, %d from the page's ink %v", name, got, gap, th.Colours.Foreground)
		}
	}
}
