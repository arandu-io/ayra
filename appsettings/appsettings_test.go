package appsettings_test

import (
	"errors"
	"testing"

	"github.com/arandu-io/ayra/appsettings"
)

func TestOpenAnswersUnsupportedWhereThereIsNoPage(t *testing.T) {
	if appsettings.Supported() {
		t.Skip("this platform has a settings page")
	}
	if err := appsettings.Open(); !errors.Is(err, appsettings.ErrUnsupported) {
		t.Errorf("Open = %v, want ErrUnsupported", err)
	}
}
