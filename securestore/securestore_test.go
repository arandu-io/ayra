package securestore_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/arandu-io/ayra/securestore"
)

// The name and the size are checked before the platform is asked, so a
// mistake is the same answer on every target.
func TestANameOrAValueItCannotKeepIsRefusedEverywhere(t *testing.T) {
	for _, key := range []string{"", strings.Repeat("k", securestore.MaxKey+1), "a\x00b"} {
		if err := securestore.Put(key, []byte("x")); !errors.Is(err, securestore.ErrInvalidKey) {
			t.Errorf("Put(%q) = %v, want ErrInvalidKey", key, err)
		}
		if _, _, err := securestore.Get(key); !errors.Is(err, securestore.ErrInvalidKey) {
			t.Errorf("Get(%q) = %v, want ErrInvalidKey", key, err)
		}
		if err := securestore.Delete(key); !errors.Is(err, securestore.ErrInvalidKey) {
			t.Errorf("Delete(%q) = %v, want ErrInvalidKey", key, err)
		}
	}
	big := make([]byte, securestore.MaxValue+1)
	if err := securestore.Put("session", big); !errors.Is(err, securestore.ErrTooLarge) {
		t.Errorf("Put of %d bytes = %v, want ErrTooLarge", len(big), err)
	}
}

// Where there is no secure store nothing pretends to keep a secret: a token
// written to an ordinary file by a fallback nobody chose is what this package
// exists to prevent.
func TestWithoutAStoreEveryCallSaysSo(t *testing.T) {
	if securestore.Supported() {
		t.Skip("this platform has a secure store; the device run covers it")
	}
	if err := securestore.Put("session", []byte("token")); !errors.Is(err, securestore.ErrUnsupported) {
		t.Errorf("Put = %v, want ErrUnsupported", err)
	}
	if v, ok, err := securestore.Get("session"); !errors.Is(err, securestore.ErrUnsupported) || ok || v != nil {
		t.Errorf("Get = %q, %v, %v, want nothing and ErrUnsupported", v, ok, err)
	}
	if err := securestore.Delete("session"); !errors.Is(err, securestore.ErrUnsupported) {
		t.Errorf("Delete = %v, want ErrUnsupported", err)
	}
}
