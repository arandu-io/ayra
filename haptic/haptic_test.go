package haptic_test

import (
	"testing"

	"github.com/arandu-io/ayra/haptic"
)

func TestEffectsHaveNames(t *testing.T) {
	for e, want := range map[haptic.Effect]string{haptic.Tap: "tap", haptic.Confirm: "confirm", haptic.Reject: "reject", 9: "unknown"} {
		if got := e.String(); got != want {
			t.Errorf("%d: %q, want %q", e, got, want)
		}
	}
}

func TestPlayIsSilentWhereThereIsNoMotor(t *testing.T) {
	if haptic.Supported() {
		t.Skip("this platform has a motor")
	}
	for _, e := range []haptic.Effect{haptic.Tap, haptic.Confirm, haptic.Reject, 9} {
		haptic.Play(e) // must neither panic nor block
	}
}
