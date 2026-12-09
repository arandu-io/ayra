package thermal

import (
	"runtime"
	"testing"
)

// Each platform's steps land on the same scale, and what a platform does not
// say is Unknown rather than a guess.
func TestThePlatformsStepsLandOnOneScale(t *testing.T) {
	android := map[int]State{-1: Unknown, 0: Nominal, 1: Light, 2: Moderate, 3: Severe, 4: Critical, 5: Critical, 6: Critical}
	for status, want := range android {
		if got := fromAndroid(status); got != want {
			t.Errorf("fromAndroid(%d) = %s, want %s", status, got, want)
		}
	}
	ios := map[int]State{0: Nominal, 1: Light, 2: Severe, 3: Critical, 9: Unknown}
	for state, want := range ios {
		if got := fromIOS(state); got != want {
			t.Errorf("fromIOS(%d) = %s, want %s", state, got, want)
		}
	}
}

func TestADesktopSaysItDoesNotKnow(t *testing.T) {
	if runtime.GOOS == "android" || runtime.GOOS == "ios" {
		t.Skip("a phone reads its own state")
	}
	if Supported() || Current() != Unknown {
		t.Errorf("Supported() = %v, Current() = %s on %s, want false and unknown", Supported(), Current(), runtime.GOOS)
	}
}
