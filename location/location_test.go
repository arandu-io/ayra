package location_test

import (
	"errors"
	"testing"
	"time"

	"github.com/arandu-io/ayra/location"
)

// Off a phone the package answers that it has no position, and never one.
func TestADesktopHasNoPosition(t *testing.T) {
	if location.Supported() {
		t.Skip("a platform with positions")
	}
	if err := location.Start(); !errors.Is(err, location.ErrUnsupported) {
		t.Fatalf("Start = %v, want ErrUnsupported", err)
	}
	if s := location.Current(); s != location.Off {
		t.Fatalf("Current = %v, want off", s)
	}
	if f, ok := location.Last(); ok {
		t.Fatalf("Last = %+v", f)
	}
	if f, ok := location.Recent(time.Now(), time.Hour); ok {
		t.Fatalf("Recent = %+v", f)
	}
	location.Stop()
}
