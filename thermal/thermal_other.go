//go:build !android && !ios

package thermal

// The desktop targets and the browser do not say how hot they run here.
const supported = false

func current() State { return Unknown }
