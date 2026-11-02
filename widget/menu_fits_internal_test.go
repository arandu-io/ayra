package widget

import (
	"testing"

	"github.com/arandu-io/ayra/theme"
)

// TestAMenuWithNoWidthIsAsWideAsItsWords is the list as wide as the window.
//
// Its rows are flexible and take what they are offered, and a menu with no width
// of its own was offered the room of the window: a strip across the screen under
// a button a hand wide.
func TestAMenuWithNoWidthIsAsWideAsItsWords(t *testing.T) {
	c, _ := field(t, theme.Light, 1200)

	short := MenuProps{Entries: []string{"Rename", "Duplicate", "", "Delete"}}.fits(c, 0)
	if short >= 400 {
		t.Errorf("a menu of three short words fits %d across a window of 1200", short)
	}
	if floor := menuFloor; short < floor {
		t.Errorf("a menu of three short words fits %d, under the floor of %d", short, floor)
	}

	long := MenuProps{Entries: []string{"Rename the selected group of plates and everything under it"}}.fits(c, 0)
	if long <= short {
		t.Errorf("a long entry fits %d, no wider than short ones at %d: the width ignores the words", long, short)
	}

	if wide := (MenuProps{Entries: []string{"Rename"}}).fits(c, 700); wide != 700 {
		t.Errorf("a menu under a control 700 across fits %d, want it as wide as that control", wide)
	}

	ticked := MenuProps{Entries: []string{"Rename"}, ticked: func(int) bool { return true }}.fits(c, 0)
	plain := MenuProps{Entries: []string{"Rename"}}.fits(c, 0)
	if ticked < plain {
		t.Errorf("a menu that can tick its rows is %d across and one that cannot is %d: the tick has no room", ticked, plain)
	}
}
