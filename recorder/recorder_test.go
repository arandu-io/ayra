package recorder_test

import (
	"errors"
	"math"
	"runtime"
	"testing"

	"github.com/arandu-io/ayra/recorder"
)

func TestSupportedIsWhatStartCanDo(t *testing.T) {
	want := runtime.GOOS == "android" || runtime.GOOS == "ios"
	if recorder.Supported() != want {
		t.Fatalf("Supported() = %v on %s, want %v", recorder.Supported(), runtime.GOOS, want)
	}
	if want {
		return
	}
	if err := recorder.Start(recorder.Options{}); !errors.Is(err, recorder.ErrUnsupported) {
		t.Errorf("Start = %v, want ErrUnsupported", err)
	}
	if _, _, err := recorder.Stop(); !errors.Is(err, recorder.ErrUnsupported) {
		t.Errorf("Stop = %v, want ErrUnsupported", err)
	}
	recorder.Cancel()
	if s := recorder.Current(); s != (recorder.Status{}) {
		t.Errorf("Current = %+v, want idle", s)
	}
}

// The meter spans a voice near a phone: silence and anything quieter than
// -50 dB at the bottom, full scale at the top, evenly between.
func TestLevelOfLaysTheVoiceOutEvenly(t *testing.T) {
	for _, c := range []struct{ db, want float64 }{
		{0, 1}, {3, 1}, {-25, 0.5}, {-50, 0}, {-160, 0}, {math.Inf(-1), 0}, {math.NaN(), 0},
	} {
		if got := recorder.LevelOf(c.db); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("LevelOf(%v) = %v, want %v", c.db, got, c.want)
		}
	}
}

func TestStatesHaveNames(t *testing.T) {
	for s, want := range map[recorder.State]string{recorder.Idle: "idle", recorder.Recording: "recording", recorder.Finished: "finished"} {
		if s.String() != want {
			t.Errorf("%d.String() = %q, want %q", s, s.String(), want)
		}
	}
}
