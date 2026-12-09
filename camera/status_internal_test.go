package camera

import (
	"errors"
	"strings"
	"testing"
)

// The platform halves report a failure as a code beside the platform's own
// words; the application compares against the sentinels.
func TestTheCodesOfThePlatformBecomeTheSentinels(t *testing.T) {
	cases := []struct {
		code, detail string
		want         error
	}{
		{"permission_denied", "", ErrPermissionDenied},
		{"no_camera", "", ErrNoCamera},
	}
	for _, c := range cases {
		s := statusOf(Failed, Back, 0, 0, false, c.code, c.detail)
		if !errors.Is(s.Err, c.want) {
			t.Errorf("code %q: Err = %v, want %v", c.code, s.Err, c.want)
		}
	}
	s := statusOf(Failed, Front, 0, 0, false, "error", "camera error 3")
	if s.Err == nil || !strings.Contains(s.Err.Error(), "camera error 3") || s.Facing != Front {
		t.Errorf("a platform failure = %+v, want its words kept", s)
	}
	if s := statusOf(Running, Back, 1280, 720, true, "", ""); s.Err != nil || s.Width != 1280 || !s.Torch {
		t.Errorf("a running camera = %+v", s)
	}
	if s := statusOf(Paused, Back, 0, 0, false, "ignored", "ignored"); s.Err != nil {
		t.Errorf("a pause carries Err %v; only a failure has one", s.Err)
	}

	for code, want := range map[string]error{"": nil, "no_torch": ErrNoTorch, "not_running": ErrNotRunning, "no_camera": ErrNoCamera} {
		if got := errorOf(code); !errors.Is(got, want) || (want == nil) != (got == nil) {
			t.Errorf("errorOf(%q) = %v, want %v", code, got, want)
		}
	}
	if err := errorOf("torch_failed"); err == nil || !strings.Contains(err.Error(), "torch_failed") {
		t.Errorf("errorOf(torch_failed) = %v", err)
	}
}

func TestHandlersAreReplacedAndCalled(t *testing.T) {
	var h handlers
	h.frame(Frame{})   // no handler: nothing happens
	h.status(Status{}) // no handler: nothing happens
	frames, states := 0, 0
	h.set(func(Frame) { frames++ }, func(Status) { states++ })
	h.frame(Frame{})
	h.status(Status{})
	if frames != 1 || states != 1 {
		t.Errorf("frames=%d states=%d, want one each", frames, states)
	}
}

// A control the lens lacks reaches the application as a sentinel too.
func TestTheCodesOfTheControlsBecomeTheSentinels(t *testing.T) {
	for code, want := range map[string]error{"no_exposure": ErrNoExposure, "no_monochrome": ErrNoMonochrome, "no_torch": ErrNoTorch} {
		if err := errorOf(code); !errors.Is(err, want) {
			t.Errorf("errorOf(%q) = %v, want %v", code, err, want)
		}
	}
}
