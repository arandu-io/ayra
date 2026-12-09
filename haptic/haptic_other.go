//go:build !android && !ios

package haptic

// The desktop targets and the browser have no motor here.
const supported = false

func play(Effect) {}
