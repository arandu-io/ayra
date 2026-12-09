//go:build ios

package thermal

/*
#cgo CFLAGS: -fobjc-arc -fmodules
#cgo LDFLAGS: -framework Foundation

int ayra_thermal_state(void);
*/
import "C"

const supported = true

func current() State { return fromIOS(int(C.ayra_thermal_state())) }
