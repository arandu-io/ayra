// Package appsettings opens the application's own page in the system's
// settings, where a person turns back on a permission they refused.
//
// A permission refused is not asked again by the platform: Android stops
// showing its dialog after the second refusal, and iOS after the first. What
// is left to an application is to say why it needs it and to take the person
// to the page where the switch is -- the camera denied on a screen that reads
// plates, notifications turned off on one that warns of a new case.
//
// On Android it is the application details page
// (Settings.ACTION_APPLICATION_DETAILS_SETTINGS), on iOS the application's
// page in Settings (UIApplication.openSettingsURLString). The other targets
// have no such page here: [Open] answers [ErrUnsupported].
package appsettings

import "errors"

// ErrUnsupported is the answer on a platform with no settings page for an
// application.
var ErrUnsupported = errors.New("appsettings: not supported on this platform")

// Supported reports whether this platform has a settings page to open.
func Supported() bool { return supported }

// Open asks the platform to show the application's settings page and returns
// at once; the page opens over the application, which goes to the background
// and is told so (ayra.Background), and comes back when the person returns.
// A permission granted there is seen by asking for it again on the return --
// camera.Start does. It is safe from any goroutine.
func Open() error {
	if !supported {
		return ErrUnsupported
	}
	return open()
}
