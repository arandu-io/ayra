//go:build ios

package media

/*
#cgo CFLAGS: -fobjc-arc -fmodules -Wno-deprecated-declarations
#cgo LDFLAGS: -framework UIKit -framework PhotosUI -framework UniformTypeIdentifiers -framework QuickLook -framework AVFoundation

#include <stdlib.h>
#include "media_ios.h"
*/
import "C"

import (
	"strings"
	"unsafe"
)

// The iOS half presents the platform's own controllers over the key window's
// topmost view controller: PHPickerViewController for the gallery (images
// only, one), UIImagePickerController with the camera for a photo, and
// UIDocumentPickerViewController for a document, opened as a copy so the file
// is the application's to read and delete. A picture is drawn upright into a
// renderer no larger than ImageOptions.MaxSide and written as a JPEG. A
// document is QLPreviewController, and the player AVAudioPlayer under the
// playback audio session.
//
// The application's Info.plist needs NSCameraUsageDescription for TakePhoto;
// the gallery and the document picker ask for nothing.
const supported = true

func pick(id, kind int, types []string, opts ImageOptions, maxBytes int64) error {
	ctypes := C.CString(strings.Join(types, ","))
	defer C.free(unsafe.Pointer(ctypes))
	C.ayra_media_pick(C.int(id), C.int(kind), ctypes, C.int(opts.MaxSide), C.int(opts.Quality), C.longlong(maxBytes))
	return nil
}

func open(f File) error {
	name := C.CString(f.Name)
	defer C.free(unsafe.Pointer(name))
	return errorOf(code(C.ayra_media_open(unsafe.Pointer(&f.Data[0]), C.int(len(f.Data)), name)), "")
}

func playerLoad(f File) error {
	typ := C.CString(f.Type)
	defer C.free(unsafe.Pointer(typ))
	return errorOf(code(C.ayra_media_player_load(unsafe.Pointer(&f.Data[0]), C.int(len(f.Data)), typ)), "")
}

func playerStart() error { return errorOf(code(C.ayra_media_player_start()), "") }

func playerPause() { C.ayra_media_player_pause() }

func playerSeek(ms int64) { C.ayra_media_player_seek(C.longlong(ms)) }

func playerRelease() { C.ayra_media_player_release() }

func playerState() (bool, int64, int64) {
	var playing C.int
	var pos, dur C.longlong
	C.ayra_media_player_state(&playing, &pos, &dur)
	return playing != 0, int64(pos), int64(dur)
}

// code reads a code the Objective-C half answered, NULL being none.
func code(c *C.char) string {
	if c == nil {
		return ""
	}
	return C.GoString(c)
}

//export ayraMediaPicked
func ayraMediaPicked(id C.int, data unsafe.Pointer, n C.int, name, typ, failure, detail *C.char) {
	var b []byte
	if data != nil && n > 0 {
		b = C.GoBytes(data, n)
	}
	pickers.finish(int(id), File{Name: code(name), Type: code(typ), Data: b}, code(failure), code(detail))
}
