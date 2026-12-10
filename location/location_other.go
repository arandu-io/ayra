//go:build !android && !ios

package location

// The desktop targets and the browser have no position in this package;
// Start answers ErrUnsupported and there is never a position.
const supported = false

func start() string { return "unsupported" }
func stop()         {}
func state() uint8  { return uint8(Off) }
func last() string  { return "" }
