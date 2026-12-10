// Package location reads where the device is while the application is in use:
// the platform's own position service at its highest accuracy, the last
// position the system already knew to begin with, and updates for as long as
// the application asks for them.
//
//	if err := location.Start(); errors.Is(err, location.ErrAsking) {
//		// the system is asking the person; call Start again later
//	}
//	if fix, ok := location.Recent(time.Now(), 2*time.Minute); ok {
//		use(fix.Latitude, fix.Longitude, fix.Accuracy)
//	}
//	location.Stop() // when the application leaves the screen
//
// The permission is the "while in use" one and nothing more: no background
// location is declared or asked. Start asks for it the first time; the
// system's question is shown once, and a refusal answers ErrPermissionDenied
// from then on, so the application can say where to change it.
//
// Android reads the position through LocationManager, from the GPS and the
// network providers, with no Google Play services; the precise and the
// approximate permissions are declared together, so a person who chooses the
// approximate one on Android 12 still gets a position. iOS reads it through
// CoreLocation with the best accuracy. Other platforms answer ErrUnsupported.
package location

import (
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"

	// The permission package, which the packager reads to write the iOS
	// usage sentence. The Android permissions are in this package's own
	// manifest fragment.
	_ "github.com/arandu-io/ayra/engine/app/permission/location"
)

// Fix is one position of the device.
type Fix struct {
	Latitude, Longitude float64
	// Accuracy is the radius, in meters, the position is within; 0 when the
	// platform did not say.
	Accuracy float64
	// At is when the platform measured it.
	At time.Time
}

// State is where the updates stand.
type State uint8

const (
	// Off is before Start or after Stop.
	Off State = iota
	// Asking is the system asking the person for the permission.
	Asking
	// Denied is the person having refused the permission.
	Denied
	// Disabled is the device's location switched off in its settings.
	Disabled
	// On is the updates running.
	On
)

func (s State) String() string {
	switch s {
	case Asking:
		return "asking"
	case Denied:
		return "denied"
	case Disabled:
		return "disabled"
	case On:
		return "on"
	}
	return "off"
}

var (
	// ErrUnsupported is a platform with no position in this package.
	ErrUnsupported = errors.New("location: not supported on this platform")
	// ErrAsking is the system asking the person; Start again once answered.
	ErrAsking = errors.New("location: the permission is being asked")
	// ErrPermissionDenied is the person having refused the permission. Only
	// the application's settings give it back.
	ErrPermissionDenied = errors.New("location: permission denied")
	// ErrDisabled is the device's location switched off.
	ErrDisabled = errors.New("location: location is switched off on the device")
	// ErrUnavailable is any other failure of the platform's service.
	ErrUnavailable = errors.New("location: the position service is unavailable")
)

// Supported says the platform reads positions in this package.
func Supported() bool { return supported }

var mu sync.Mutex

// Start asks for the permission when it was never asked (ErrAsking, and the
// system shows its question), and otherwise starts the updates at the
// highest accuracy, beginning with the last position the system knew. It is
// safe to call again: updates already running stay as they are.
func Start() error {
	mu.Lock()
	defer mu.Unlock()
	return errorOf(start())
}

// Stop ends the updates. The last position stays for Last.
func Stop() {
	mu.Lock()
	defer mu.Unlock()
	stop()
}

// Current answers where the updates stand.
func Current() State {
	mu.Lock()
	defer mu.Unlock()
	return State(state())
}

// Last answers the newest position known, from the updates or the one the
// system kept from before; false when there is none.
func Last() (Fix, bool) {
	mu.Lock()
	defer mu.Unlock()
	return parseFix(last())
}

// Recent answers the newest position when it was measured no further than
// maxAge from at, before or after it: the place of something that happened at
// that moment.
func Recent(at time.Time, maxAge time.Duration) (Fix, bool) {
	f, ok := Last()
	if !ok || !near(f.At, at, maxAge) {
		return Fix{}, false
	}
	return f, true
}

// near says a and b are no further than d apart.
func near(a, b time.Time, d time.Duration) bool {
	gap := a.Sub(b)
	if gap < 0 {
		gap = -gap
	}
	return gap <= d
}

// errorOf turns the platform's code into the package's error.
func errorOf(code string) error {
	switch code {
	case "":
		return nil
	case "unsupported":
		return ErrUnsupported
	case "asking":
		return ErrAsking
	case "permission_denied":
		return ErrPermissionDenied
	case "disabled":
		return ErrDisabled
	}
	return ErrUnavailable
}

// parseFix reads a position as the platform hands it over:
// "latitude;longitude;accuracy;unix milliseconds", empty for none.
func parseFix(s string) (Fix, bool) {
	parts := strings.Split(s, ";")
	if len(parts) != 4 {
		return Fix{}, false
	}
	var v [3]float64
	for i := range v {
		f, err := strconv.ParseFloat(parts[i], 64)
		if err != nil {
			return Fix{}, false
		}
		v[i] = f
	}
	ms, err := strconv.ParseInt(parts[3], 10, 64)
	if err != nil || ms <= 0 {
		return Fix{}, false
	}
	f := Fix{Latitude: v[0], Longitude: v[1], Accuracy: max(v[2], 0), At: time.UnixMilli(ms)}
	if f.Latitude < -90 || f.Latitude > 90 || f.Longitude < -180 || f.Longitude > 180 || (f.Latitude == 0 && f.Longitude == 0) {
		return Fix{}, false
	}
	return f, true
}
