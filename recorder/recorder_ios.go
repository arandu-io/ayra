//go:build ios

package recorder

/*
#cgo CFLAGS: -fobjc-arc -fmodules -Wno-deprecated-declarations
#cgo LDFLAGS: -framework AVFoundation

#include <stdlib.h>

// The iOS half (recorder_ios.m). Each call answers NULL when it did what was
// asked, or a code (static storage) saying why not.
const char *ayra_recorder_start(long long maxMS);
const char *ayra_recorder_stop(void **data, int *n, long long *ms);
void ayra_recorder_cancel(void);
void ayra_recorder_status(int *state, long long *elapsedMS, long long *milliDB);
*/
import "C"

import "unsafe"

// The iOS half is an AVAudioRecorder writing AAC in an MPEG-4 file in the
// application's temporary directory, under the play-and-record audio session
// with the loudspeaker as the way out. The microphone is asked for through
// AVAudioSession's requestRecordPermission; the application's Info.plist needs
// NSMicrophoneUsageDescription, or iOS ends the process at the question.
const supported = true

func start(maxMS int64) string { return code(C.ayra_recorder_start(C.longlong(maxMS))) }

func stop() ([]byte, int64, string) {
	var data unsafe.Pointer
	var n C.int
	var ms C.longlong
	failure := C.ayra_recorder_stop(&data, &n, &ms)
	var b []byte
	if data != nil {
		b = C.GoBytes(data, n)
		C.free(data)
	}
	return b, int64(ms), code(failure)
}

func cancel() { C.ayra_recorder_cancel() }

func status() (uint8, int64, int64) {
	var st C.int
	var elapsed, milliDB C.longlong
	C.ayra_recorder_status(&st, &elapsed, &milliDB)
	return uint8(st), int64(elapsed), int64(milliDB)
}

// code reads a code the Objective-C half answered, NULL being none.
func code(c *C.char) string {
	if c == nil {
		return ""
	}
	return C.GoString(c)
}
