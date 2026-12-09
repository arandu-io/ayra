// Package securestore keeps an application's small secrets on the device --
// a session token, a refresh token, a key -- sealed by the platform's own
// key store rather than written to an ordinary file.
//
// A file in the application's directory is read by anyone who gets the
// application's data: a backup, a rooted phone, a forensic copy. What this
// package writes cannot be read without the key, and the key never leaves
// the device's secure hardware.
//
// On Android each value is sealed with AES-256-GCM under a key generated in
// the Android Keystore (alias io.arandu.ayra.securestore, not exportable, in
// the TEE where the phone has one), with the value's name as associated data,
// and kept in the application's no-backup directory: a value copied to another
// device or under another name does not open. On iOS each value is a generic
// password item in the Keychain, accessible after the first unlock and on
// this device only (kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly), so it
// is readable by a background task and never restored to another device.
// The other targets have no such store here: every call answers
// [ErrUnsupported], and the application decides what to do there.
//
// A value that can no longer be opened -- the key was removed with the
// device's lock screen, the data was restored onto another phone -- is
// deleted and read as absent: it costs a sign-in, never a crash.
package securestore

import (
	"errors"
	"fmt"
)

// The errors the package reports.
var (
	// ErrUnsupported is a platform with no secure store in this package.
	ErrUnsupported = errors.New("securestore: not supported on this platform")
	// ErrInvalidKey is a name that is empty, too long or holds a NUL.
	ErrInvalidKey = errors.New("securestore: invalid key")
	// ErrTooLarge is a value above MaxValue.
	ErrTooLarge = errors.New("securestore: value too large")
)

// MaxKey is the longest name, in bytes.
const MaxKey = 256

// MaxValue is the largest value, in bytes. The store is for secrets, which
// are small; a file to protect is sealed with a key kept here.
const MaxValue = 64 << 10

// Supported reports whether this platform has a secure store.
func Supported() bool { return supported }

// Put keeps value under key, replacing what was there. It returns once the
// value is written. It is safe from any goroutine.
func Put(key string, value []byte) error {
	if err := checkKey(key); err != nil {
		return err
	}
	if len(value) > MaxValue {
		return fmt.Errorf("%w: %d bytes, at most %d", ErrTooLarge, len(value), MaxValue)
	}
	if !supported {
		return ErrUnsupported
	}
	return put(key, value)
}

// Get answers the value kept under key; ok is false when there is none. A
// value that can no longer be opened is deleted and answered as none.
func Get(key string) (value []byte, ok bool, err error) {
	if err := checkKey(key); err != nil {
		return nil, false, err
	}
	if !supported {
		return nil, false, ErrUnsupported
	}
	return get(key)
}

// Delete removes the value kept under key. Removing a value that is not
// there is not an error.
func Delete(key string) error {
	if err := checkKey(key); err != nil {
		return err
	}
	if !supported {
		return ErrUnsupported
	}
	return remove(key)
}

func checkKey(key string) error {
	if key == "" || len(key) > MaxKey {
		return fmt.Errorf("%w: %d bytes, want 1 to %d", ErrInvalidKey, len(key), MaxKey)
	}
	for i := 0; i < len(key); i++ {
		if key[i] == 0 {
			return fmt.Errorf("%w: it holds a NUL", ErrInvalidKey)
		}
	}
	return nil
}
