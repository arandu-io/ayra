//go:build !android && !ios

package media

// The desktop targets and the browser have no pickers, viewer or player in
// this package: a desktop has its own dialogs, which a screen built for a
// phone does not need. Every call answers ErrUnsupported, so a screen hides
// the buttons that would open them.
const supported = false

func pick(int, int, []string, ImageOptions, int64) error { return ErrUnsupported }
func open(File) error                                    { return ErrUnsupported }

func playerLoad(File) error             { return ErrUnsupported }
func playerStart() error                { return ErrUnsupported }
func playerPause()                      {}
func playerSeek(int64)                  {}
func playerRelease()                    {}
func playerState() (bool, int64, int64) { return false, 0, 0 }
