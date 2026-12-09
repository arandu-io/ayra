//go:build android

package media

import "C"

import "github.com/arandu-io/ayra/internal/jni"

// Java_io_arandu_ayra_media_AyraMedia_onPicked is the native method
// AyraMedia.onPicked, named the way the virtual machine looks it up. It runs on
// the thread that read the file and hands the answer to the request.
//
//export Java_io_arandu_ayra_media_AyraMedia_onPicked
func Java_io_arandu_ayra_media_AyraMedia_onPicked(env, class uintptr, id int32, data, name, typ, code, detail uintptr) {
	e := jni.EnvOf(env)
	pickers.finish(int(id), File{Name: e.GoString(name), Type: e.GoString(typ), Data: e.GoBytes(data)},
		e.GoString(code), e.GoString(detail))
}
