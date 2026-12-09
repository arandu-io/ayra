// Package haptic is the short touch feedback a phone gives under the finger:
// a tap, a confirmation, a refusal.
//
// It is for the moments a person should feel as well as see -- a plate read,
// a code scanned, an action refused -- and it says what the moment means
// rather than how the motor turns, so each platform plays its own pattern for
// it and follows the person's settings: Android's touch feedback switch, iOS's
// system haptics.
//
// On Android it is the window's View.performHapticFeedback, which needs no
// permission. On iOS it is UIImpactFeedbackGenerator for a tap and
// UINotificationFeedbackGenerator for the other two. The other targets have no
// motor: [Play] does nothing there and [Supported] says so.
package haptic

// Effect is what a moment means to the person.
type Effect uint8

const (
	// Tap is a light touch: a control answered.
	Tap Effect = iota
	// Confirm is something done or found: a plate read, a code accepted.
	Confirm
	// Reject is something refused: an action that could not be done.
	Reject
)

func (e Effect) String() string {
	switch e {
	case Tap:
		return "tap"
	case Confirm:
		return "confirm"
	case Reject:
		return "reject"
	}
	return "unknown"
}

// Supported reports whether this platform has haptics in this package.
func Supported() bool { return supported }

// Play asks the platform for the effect and returns at once; the motor runs on
// the platform's own thread. It is safe from any goroutine. An unknown effect,
// a platform without a motor, or a person who turned touch feedback off is
// silence, never an error: feedback is a courtesy, and nothing may depend on it.
func Play(e Effect) {
	if !supported || e > Reject {
		return
	}
	play(e)
}
