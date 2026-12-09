//go:build ios

package securestore

/*
#cgo CFLAGS: -fobjc-arc -fmodules
#cgo LDFLAGS: -framework Foundation -framework Security

#include <stdlib.h>

int ayra_securestore_put(const char *key, const void *data, int len);
int ayra_securestore_get(const char *key, void **out, int *len);
int ayra_securestore_delete(const char *key);
*/
import "C"

import (
	"fmt"
	"unsafe"
)

// The iOS half is the Keychain: one generic password item per value, in the
// service "<bundle id>.ayra.securestore", accessible after the first unlock
// on this device only.
const supported = true

// errSecItemNotFound is the Keychain's answer for an item that is not there.
const errSecItemNotFound = -25300

func put(key string, value []byte) error {
	k := C.CString(key)
	defer C.free(unsafe.Pointer(k))
	var p unsafe.Pointer
	if len(value) > 0 {
		p = C.CBytes(value)
		defer C.free(p)
	}
	if s := C.ayra_securestore_put(k, p, C.int(len(value))); s != 0 {
		return fmt.Errorf("securestore: put: Keychain status %d", int(s))
	}
	return nil
}

func get(key string) ([]byte, bool, error) {
	k := C.CString(key)
	defer C.free(unsafe.Pointer(k))
	var out unsafe.Pointer
	var n C.int
	s := C.ayra_securestore_get(k, &out, &n)
	if s == errSecItemNotFound {
		return nil, false, nil
	}
	if s != 0 {
		return nil, false, fmt.Errorf("securestore: get: Keychain status %d", int(s))
	}
	defer C.free(out)
	return C.GoBytes(out, n), true, nil
}

func remove(key string) error {
	k := C.CString(key)
	defer C.free(unsafe.Pointer(k))
	if s := C.ayra_securestore_delete(k); s != 0 {
		return fmt.Errorf("securestore: delete: Keychain status %d", int(s))
	}
	return nil
}
