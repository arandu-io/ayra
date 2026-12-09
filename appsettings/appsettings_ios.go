//go:build ios

package appsettings

/*
#cgo CFLAGS: -fobjc-arc -fmodules
#cgo LDFLAGS: -framework UIKit

void ayra_appsettings_open(void);
*/
import "C"

// The iOS half opens UIApplication.openSettingsURLString on the main queue.
const supported = true

func open() error {
	C.ayra_appsettings_open()
	return nil
}
