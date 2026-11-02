package widget

import "testing"

// TestAMatchIsFoundInTheCharactersAndNotInALoweredCopy: "Ⱥ" is two bytes and its
// lower case "ⱥ" is three, so an offset found in a lowered copy of "Ⱥbc" for
// "bc" is 3 and points past the end of the original when the match is cut out of
// it -- the line panicked while it was being drawn.
func TestAMatchIsFoundInTheCharactersAndNotInALoweredCopy(t *testing.T) {
	for _, test := range []struct {
		text, match           string
		before, marked, after string
	}{
		{"Ⱥbc", "BC", "Ⱥ", "bc", ""},
		{"Ⱥbcd", "bc", "Ⱥ", "bc", "d"},
		{"İstanbul", "stan", "İ", "stan", "bul"},
		{"Straße", "SS", "Straße", "", ""}, // simple folding: ß is not "ss"
		{"Ⱥ", "ⱥ", "", "Ⱥ", ""},
	} {
		before, marked, after := HighlightProps{Text: test.text, Match: test.match}.split()
		if before != test.before || marked != test.marked || after != test.after {
			t.Errorf("%q with %q split as %q|%q|%q, want %q|%q|%q",
				test.text, test.match, before, marked, after, test.before, test.marked, test.after)
		}
	}
}
