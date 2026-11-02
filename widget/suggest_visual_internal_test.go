package widget

import (
	"testing"
	"time"

	"github.com/arandu-io/ayra"
	"github.com/arandu-io/ayra/theme"
)

// TestAFirstQueryThatMatchesNothingSaysSo fixes when the words for "nothing
// matches" are shown. With nothing found the list was neither opened nor closed,
// so it said so only to somebody who had been shown a match a keystroke before:
// a first query that matched nothing drew nothing at all, which reads as a field
// that is not listening.
func TestAFirstQueryThatMatchesNothingSaysSo(t *testing.T) {
	var state Autocomplete
	props := AutocompleteProps{Entries: commands, Empty: "Nothing by that name"}

	state.input.SetText("zzz")
	c, _ := field(t, theme.Light, 400)
	props.Layout(c, &state)
	if !state.Showing() {
		t.Fatal("a first query that matched nothing drew nothing")
	}

	// And it stays down for a field that was filled in by the screen, and for one
	// that was emptied, which are nobody typing.
	state.SetText("zzz")
	c, _ = field(t, theme.Light, 400)
	props.Layout(c, &state)
	if state.Showing() {
		t.Error("a field filled in by the screen is saying nothing matches it")
	}

	state.input.SetText("zzz")
	c, _ = field(t, theme.Light, 400)
	props.Layout(c, &state)
	state.input.SetText("")
	c, _ = field(t, theme.Light, 400)
	props.Layout(c, &state)
	if state.Showing() {
		t.Error("an emptied field is still saying nothing matches it")
	}
}

// TestNothingToSayLeavesTheListClosed keeps the fix above from opening an empty
// panel for a field that was given no words to put in it.
func TestNothingToSayLeavesTheListClosed(t *testing.T) {
	var state Autocomplete
	state.input.SetText("zzz")

	c, _ := field(t, theme.Light, 400)
	AutocompleteProps{Entries: commands}.Layout(c, &state)

	if state.Showing() {
		t.Error("a query that matched nothing opened a panel with nothing in it")
	}
}

// TestAComboboxSaysItIsLookingBeforeItHasAsked fixes the gap between the last
// keystroke and the question to the server. Nothing has been answered yet, so
// "nothing found" would be a lie, and nothing at all reads as a field that is not
// listening.
func TestAComboboxSaysItIsLookingBeforeItHasAsked(t *testing.T) {
	props := ComboboxProps{Empty: "No city by that name", Searching: "Looking", Debounce: time.Hour}
	var state Combobox

	c, _ := field(t, theme.Light, 400)
	state.field.input.SetText("sa")
	props.Layout(c, &state)

	if !state.field.Showing() {
		t.Error("the field is silent while it waits out the pause in the typing")
	}
	if got := props.words(true, false); got != "Looking" {
		t.Errorf("before the question is asked the list says %q", got)
	}
	if got := props.words(false, true); got != "Looking" {
		t.Errorf("while the question is out the list says %q", got)
	}
	if got := props.words(false, false); got != "No city by that name" {
		t.Errorf("once the server has answered with nothing the list says %q", got)
	}
}

// TestARowOfSuggestionsFillsTheWidthItIsGiven fixes the shape of a row. It was a
// small button, and a button takes the width of its label when it is offered no
// minimum: in the palette every row, and the highlight on the one under the
// keyboard, was a pill hugging its own text instead of a row of the list.
func TestARowOfSuggestionsFillsTheWidthItIsGiven(t *testing.T) {
	for _, width := range []int{240, 480} {
		c, _ := field(t, theme.Light, width)
		var row Button

		dims := suggestion(c, &row, "Save", true)

		if dims.Size.X != width {
			t.Errorf("a row offered %d points took %d", width, dims.Size.X)
		}
	}
}

// TestTheRowUnderTheKeyboardIsMarked fixes what is painted behind a row: nothing
// at rest, the accent under the keyboard or the pointer, and a step darker while
// it is held.
func TestTheRowUnderTheKeyboardIsMarked(t *testing.T) {
	for _, scheme := range []theme.Scheme{theme.Light, theme.Dark} {
		c, _ := field(t, scheme, 300)

		if got := suggestionFill(c, false, false, false); got.A != 0 {
			t.Errorf("%v: a row at rest is painted %v", scheme, got)
		}
		if got := suggestionFill(c, true, false, false); got != c.Theme.Colours.Accent {
			t.Errorf("%v: the row under the keyboard is painted %v", scheme, got)
		}
		if got := suggestionFill(c, false, true, false); got != c.Theme.Colours.Accent {
			t.Errorf("%v: a hovered row is painted %v", scheme, got)
		}
		if held := suggestionFill(c, false, true, true); held == c.Theme.Colours.Accent {
			t.Errorf("%v: a row that is held looks the same as one that is hovered", scheme)
		}
	}
}

// TestARowOfSuggestionsReadsFromTheStart fixes where the text sits. It was
// centred in the width the autocomplete offered it, which no list of options is.
func TestARowOfSuggestionsReadsFromTheStart(t *testing.T) {
	page := theme.New(theme.Light).Colours.Background
	var row Button
	picture, _ := photograph(t, theme.Light, 300, 60, func(c ayra.Context) ayra.Dimensions {
		return suggestion(c, &row, "Berlin", false)
	})

	first := -1
	for x := 0; x < picture.Bounds().Dx() && first < 0; x++ {
		for y := 0; y < picture.Bounds().Dy(); y++ {
			if got := picture.RGBAAt(x, y); got.R != page.R || got.G != page.G || got.B != page.B {
				first = x
				break
			}
		}
	}

	if first < 0 {
		t.Fatal("the row drew nothing")
	}
	if first > 40 {
		t.Errorf("the text starts %d pixels in from a row 600 pixels wide, which is not the start", first)
	}
}
