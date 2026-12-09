//go:build !android && !ios

package recorder

// The desktop targets and the browser have no microphone in this package;
// every call answers ErrUnsupported.
const supported = false

func start(int64) string            { return "unsupported" }
func stop() ([]byte, int64, string) { return nil, 0, "unsupported" }
func cancel()                       {}
func status() (uint8, int64, int64) { return 0, 0, 0 }
