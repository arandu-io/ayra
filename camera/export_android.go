//go:build android

package camera

import "C"

import (
	"time"

	"github.com/arandu-io/ayra/internal/jni"
)

// The functions below are the native methods of io.arandu.ayra.camera.AyraCamera,
// named the way the virtual machine looks them up. Each runs on the camera's
// thread and hands what it was given to the application's handler.

//export Java_io_arandu_ayra_camera_AyraCamera_onFrame
func Java_io_arandu_ayra_camera_AyraCamera_onFrame(env, class, y, u, v uintptr, yStride, uvStride, uvPixel, width, height, rotation, facing int32, timestamp int64) {
	e := jni.EnvOf(env)
	hub.frame(Frame{
		Y: e.Buffer(y), U: e.Buffer(u), V: e.Buffer(v),
		YStride: int(yStride), UVStride: int(uvStride), UVPixelStride: int(uvPixel),
		Width: int(width), Height: int(height),
		Rotation: int(rotation), Facing: Facing(facing),
		Timestamp: time.Duration(timestamp),
	})
}

//export Java_io_arandu_ayra_camera_AyraCamera_onStatus
func Java_io_arandu_ayra_camera_AyraCamera_onStatus(env, class uintptr, state, facing, width, height int32, torch uint8, maxZoom int32, exposure, mono uint8, code, detail uintptr) {
	e := jni.EnvOf(env)
	s := statusOf(State(state), Facing(facing), int(width), int(height), torch != 0, e.GoString(code), e.GoString(detail))
	s.MaxZoom, s.Exposure, s.Monochrome = float64(maxZoom)/1000, exposure != 0, mono != 0
	hub.status(s)
}
