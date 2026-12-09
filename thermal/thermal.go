// Package thermal says how hot the device is running, so an application that
// works the processor without pause -- a camera read picture after picture, a
// video, a game -- can ease off before the system throttles it or the phone
// grows hot in the hand.
//
// On Android it is PowerManager's thermal status (Android 10 and later); on
// iOS the process's thermal state. Elsewhere, and on an older Android, the
// answer is [Unknown] and [Supported] says so first. A read is cheap: a call
// across the platform's bridge, fine every few seconds.
package thermal

// State is how hot the device runs, in the platform's own steps.
type State uint8

const (
	// Unknown is a platform, or a version, that does not say.
	Unknown State = iota
	// Nominal is a device at its normal temperature.
	Nominal
	// Light is warmer than normal, with no effect on the person yet.
	Light
	// Moderate is warm enough that the system starts to hold some work
	// back.
	Moderate
	// Severe is hot: the system throttles the processor, and the work an
	// application can spare should stop.
	Severe
	// Critical is the device about to shut work down to cool.
	Critical
)

// String names the state.
func (s State) String() string {
	switch s {
	case Nominal:
		return "nominal"
	case Light:
		return "light"
	case Moderate:
		return "moderate"
	case Severe:
		return "severe"
	case Critical:
		return "critical"
	}
	return "unknown"
}

// Supported reports whether this target reads the device's thermal state.
func Supported() bool { return supported }

// Current is the device's thermal state now. It is safe from any goroutine.
func Current() State {
	if !supported {
		return Unknown
	}
	return current()
}

// fromAndroid maps PowerManager's THERMAL_STATUS_* (NONE 0 ... SHUTDOWN 6)
// onto State; a negative answer is an Android without the status.
func fromAndroid(status int) State {
	switch {
	case status < 0:
		return Unknown
	case status == 0:
		return Nominal
	case status == 1:
		return Light
	case status == 2:
		return Moderate
	case status == 3:
		return Severe
	}
	return Critical
}

// fromIOS maps NSProcessInfoThermalState (nominal 0, fair 1, serious 2,
// critical 3) onto State.
func fromIOS(state int) State {
	switch state {
	case 0:
		return Nominal
	case 1:
		return Light
	case 2:
		return Severe
	case 3:
		return Critical
	}
	return Unknown
}
