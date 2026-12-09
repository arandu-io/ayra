//go:build !android && !ios

package camera

// The desktop targets and the browser have no camera in this package.
//
// macOS has AVFoundation as iOS does, Windows Media Foundation, Linux V4L2 and
// the browser getUserMedia; none of them is written, because the applications
// this package is for read with the camera of a phone. A desktop build compiles
// and answers ErrUnsupported, so a screen shows the state and no picture.
const supported = false

func start(Config) error     { return ErrUnsupported }
func stop()                  {}
func setFacing(Facing) error { return ErrUnsupported }
func setTorch(bool) error    { return ErrUnsupported }

func setZoom(float64) error     { return ErrUnsupported }
func setExposure(float64) error { return ErrUnsupported }
func setMonochrome(bool) error  { return ErrUnsupported }
