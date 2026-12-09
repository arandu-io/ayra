//go:build ios

package haptic

/*
#cgo CFLAGS: -fobjc-arc -fmodules
#cgo LDFLAGS: -framework UIKit

void ayra_haptic_play(int effect);
*/
import "C"

// The iOS half plays UIImpactFeedbackGenerator (light) for a tap and
// UINotificationFeedbackGenerator for a confirmation (success) and a refusal
// (error), on the main queue. A device without a Taptic Engine plays nothing.
const supported = true

func play(e Effect) { C.ayra_haptic_play(C.int(e)) }
