//go:build ios

package location

/*
#cgo CFLAGS: -fobjc-arc -fmodules -Wno-deprecated-declarations
#cgo LDFLAGS: -framework CoreLocation -framework Foundation

#include <stdlib.h>

// The iOS half (location_ios.m). Start answers NULL when the updates run, or
// a code (static storage) saying why not; last answers a malloc'd string the
// caller frees, or NULL.
const char *ayra_location_start(void);
void ayra_location_stop(void);
int ayra_location_state(void);
char *ayra_location_last(void);
*/
import "C"

import "unsafe"

// The iOS half is one CLLocationManager on the main queue, with the best
// accuracy and the "when in use" authorization only. The application's
// Info.plist needs NSLocationWhenInUseUsageDescription, or iOS never asks.
const supported = true

func start() string {
	c := C.ayra_location_start()
	if c == nil {
		return ""
	}
	return C.GoString(c)
}

func stop() { C.ayra_location_stop() }

func state() uint8 { return uint8(C.ayra_location_state()) }

func last() string {
	c := C.ayra_location_last()
	if c == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(c))
	return C.GoString(c)
}
