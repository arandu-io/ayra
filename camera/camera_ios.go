//go:build ios

package camera

/*
#cgo CFLAGS: -fobjc-arc -fmodules -Wno-deprecated-declarations
#cgo LDFLAGS: -framework AVFoundation -framework CoreMedia -framework CoreVideo -framework UIKit

#include <stdlib.h>
#include "camera_ios.h"
*/
import "C"

import (
	"time"
	"unsafe"
)

// The iOS half is an AVCaptureSession with a video data output of bi-planar
// 4:2:0, full range (NV12): the luma plane and one interleaved chroma plane,
// which reaches the handler as U and V one byte apart with UVPixelStride 2. The
// output drops a picture that arrives while the last one is still in the
// handler (alwaysDiscardsLateVideoFrames), and the pictures are turned upright
// by the capture connection, so Frame.Rotation is 0.
//
// With Config.Preview, an AVCaptureVideoPreviewLayer of the same session, with
// the aspect-fill gravity, is put under the application's view, which is made
// non-opaque and clears to transparent black.
//
// The application's Info.plist needs NSCameraUsageDescription, the sentence
// the system shows when it asks the person; without it iOS ends the process at
// the first request.
const supported = true

func start(cfg Config) error {
	preview, stabilize := 0, 0
	if cfg.Preview {
		preview = 1
	}
	if cfg.Stabilization {
		stabilize = 1
	}
	C.ayra_camera_start(C.int(cfg.Width), C.int(cfg.Height), C.int(cfg.Facing),
		C.int(preview), C.int(cfg.FrameRate), C.int(stabilize),
		C.int(milli(cfg.Zoom)), C.int(milli(cfg.ExposureBias)))
	// Config.Monochrome is not drawn here: Status.Monochrome is false on iOS
	// (see setMonochrome).
	return nil
}

func setZoom(ratio float64) error {
	return errorOf(code(C.ayra_camera_zoom(C.int(milli(ratio)))))
}

func setExposure(ev float64) error {
	return errorOf(code(C.ayra_camera_exposure(C.int(milli(ev)))))
}

// setMonochrome answers ErrNoMonochrome: AVCaptureVideoPreviewLayer takes no
// Core Image filter on iOS, and the reader's pictures must keep their colour,
// so the session's own black and white is not an option either.
func setMonochrome(bool) error { return ErrNoMonochrome }

// milli is a value in thousandths, rounded.
func milli(v float64) int {
	if v < 0 {
		return -int(-v*1000 + 0.5)
	}
	return int(v*1000 + 0.5)
}

func stop() { C.ayra_camera_stop() }

func setFacing(f Facing) error { return errorOf(code(C.ayra_camera_facing(C.int(f)))) }

func setTorch(on bool) error {
	v := 0
	if on {
		v = 1
	}
	return errorOf(code(C.ayra_camera_torch(C.int(v))))
}

func code(c *C.char) string {
	if c == nil {
		return ""
	}
	return C.GoString(c)
}

//export ayraCameraFrame
func ayraCameraFrame(y unsafe.Pointer, yLen C.int, uv unsafe.Pointer, uvLen C.int,
	yStride, uvStride, width, height, facing C.int, timestamp C.longlong) {
	chroma := unsafe.Slice((*byte)(uv), int(uvLen))
	hub.frame(Frame{
		Y:       unsafe.Slice((*byte)(y), int(yLen)),
		U:       chroma,
		V:       chroma[1:],
		YStride: int(yStride), UVStride: int(uvStride), UVPixelStride: 2,
		Width: int(width), Height: int(height),
		Facing:    Facing(facing),
		Timestamp: time.Duration(timestamp),
	})
}

//export ayraCameraStatus
func ayraCameraStatus(state, facing, width, height, torch, maxZoom, exposure C.int, code, detail *C.char) {
	s := statusOf(State(state), Facing(facing), int(width), int(height), torch != 0, C.GoString(code), C.GoString(detail))
	s.MaxZoom, s.Exposure = float64(maxZoom)/1000, exposure != 0
	hub.status(s)
}
