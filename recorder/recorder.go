// Package recorder records a voice message from the device's microphone: one
// recording at a time, AAC in an MPEG-4 file (.m4a, "audio/mp4"), mono, with
// how loud the voice is and how long it has run while it records, so a screen
// can draw a messenger's "hold to record" with its moving level and its clock.
//
// The microphone is a permission the person grants. The first Start asks for
// it and answers ErrAsking while the system's question is on screen: the
// recording starts on the next press, after the answer, as a messenger does.
// A refusal answers ErrPermissionDenied from then on, until the person turns
// it on again in the system's settings (package appsettings opens the page).
//
// On Android the Java half is io.arandu.ayra.recorder.AyraRecorder
// (MediaRecorder from the microphone, 44.1 kHz at 64 kbit/s) and the
// import writes RECORD_AUDIO into the manifest; on iOS it is AVAudioRecorder,
// and the application's Info.plist needs NSMicrophoneUsageDescription, the
// sentence the system shows when it asks. The other targets have no
// microphone here: Start answers ErrUnsupported and Supported says so first.
package recorder

import (
	"errors"
	"math"
	"sync"
	"time"

	"github.com/arandu-io/ayra/media"
)

// State is where the recorder is.
type State uint8

const (
	// Idle is no recording.
	Idle State = iota
	// Recording is the microphone recording.
	Recording
	// Finished is a recording that reached Options.MaxDuration and stopped by
	// itself; Stop hands it over.
	Finished
)

// String names the state.
func (s State) String() string {
	switch s {
	case Recording:
		return "recording"
	case Finished:
		return "finished"
	}
	return "idle"
}

// Status is the recording as a screen draws it.
type Status struct {
	State State
	// Elapsed is how long the recording has run.
	Elapsed time.Duration
	// Level is how loud the microphone heard the voice since the last
	// Current, from 0 (silence) to 1 (as loud as it takes).
	Level float64
}

// Options is how a recording is made.
type Options struct {
	// MaxDuration is the longest a recording runs; it stops by itself there
	// and Status.State becomes Finished. Zero is five minutes.
	MaxDuration time.Duration
}

// DefaultMaxDuration is the longest recording when the options leave it out.
const DefaultMaxDuration = 5 * time.Minute

// MinDuration is the shortest recording Stop hands over: a press that let go
// at once is a tap, not a message, and answers ErrTooShort.
const MinDuration = time.Second

// Errors the recorder reports.
var (
	// ErrUnsupported is a recording asked for on a target without a
	// microphone in this package.
	ErrUnsupported = errors.New("recorder: not supported on this platform")
	// ErrAsking is the system's question about the microphone on screen: the
	// person answers it, and the next Start records.
	ErrAsking = errors.New("recorder: asking for the microphone")
	// ErrPermissionDenied is the microphone refused to the application.
	ErrPermissionDenied = errors.New("recorder: permission denied")
	// ErrBusy is a Start while a recording runs, or while the microphone is
	// taken by a call.
	ErrBusy = errors.New("recorder: already recording")
	// ErrNotRecording is a Stop with no recording.
	ErrNotRecording = errors.New("recorder: not recording")
	// ErrTooShort is a recording shorter than MinDuration; it is thrown away.
	ErrTooShort = errors.New("recorder: too short")
)

// Supported reports whether this platform records.
func Supported() bool { return supported }

var state struct {
	mu sync.Mutex
	on bool
}

// Start starts recording, asking for the microphone first when the person
// was not asked yet (ErrAsking). It returns once the microphone records.
func Start(opts Options) error {
	if !supported {
		return ErrUnsupported
	}
	if opts.MaxDuration <= 0 {
		opts.MaxDuration = DefaultMaxDuration
	}
	state.mu.Lock()
	defer state.mu.Unlock()
	if state.on {
		return ErrBusy
	}
	if err := errorOf(start(opts.MaxDuration.Milliseconds())); err != nil {
		return err
	}
	state.on = true
	return nil
}

// Stop ends the recording and hands it over: the file ("audio.m4a",
// "audio/mp4") and how long it lasts. A recording shorter than MinDuration is
// thrown away and answers ErrTooShort.
func Stop() (media.File, time.Duration, error) {
	if !supported {
		return media.File{}, 0, ErrUnsupported
	}
	state.mu.Lock()
	defer state.mu.Unlock()
	if !state.on {
		return media.File{}, 0, ErrNotRecording
	}
	state.on = false
	data, ms, code := stop()
	if err := errorOf(code); err != nil {
		return media.File{}, 0, err
	}
	d := time.Duration(ms) * time.Millisecond
	if d < MinDuration {
		return media.File{}, 0, ErrTooShort
	}
	if len(data) == 0 {
		return media.File{}, 0, errors.New("recorder: the recording is empty")
	}
	return media.File{Name: "audio.m4a", Type: "audio/mp4", Data: data}, d, nil
}

// Cancel ends the recording and throws it away. It does nothing when there is
// none.
func Cancel() {
	if !supported {
		return
	}
	state.mu.Lock()
	defer state.mu.Unlock()
	if state.on {
		state.on = false
		cancel()
	}
}

// Current says where the recording is, how long it has run and how loud the
// voice is. A screen reads it on every frame while it records.
func Current() Status {
	if !supported {
		return Status{}
	}
	state.mu.Lock()
	defer state.mu.Unlock()
	if !state.on {
		return Status{}
	}
	st, ms, milliDB := status()
	return Status{State: State(st), Elapsed: time.Duration(ms) * time.Millisecond, Level: LevelOf(float64(milliDB) / 1000)}
}

// LevelOf turns a loudness in decibels below full scale (0 the loudest, more
// negative quieter) into the 0 to 1 a level meter draws: the 50 dB a voice
// spans near a phone, from a whisper to a shout, laid out evenly.
func LevelOf(dBFS float64) float64 {
	if math.IsNaN(dBFS) || math.IsInf(dBFS, -1) {
		return 0
	}
	return min(max((dBFS+50)/50, 0), 1)
}

// errorOf turns the platform's code into the package's error.
func errorOf(code string) error {
	switch code {
	case "":
		return nil
	case "asking":
		return ErrAsking
	case "permission_denied":
		return ErrPermissionDenied
	case "busy":
		return ErrBusy
	case "not_recording":
		return ErrNotRecording
	case "too_short":
		return ErrTooShort
	}
	return errors.New("recorder: " + code)
}
