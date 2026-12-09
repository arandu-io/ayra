//go:build android

package recorder

import (
	"github.com/arandu-io/ayra/internal/jni"

	// The permission to record from the microphone, which the packager reads
	// from the graph and writes into the manifest. Asking the person for it is
	// the Java half's work: it is a "dangerous" permission.
	_ "github.com/arandu-io/ayra/engine/app/permission/microphone"
)

// The Java half is io.arandu.ayra.recorder.AyraRecorder, which the packager
// compiles from this package's android directory when the package is in the
// graph: MediaRecorder from the microphone, AAC in MPEG-4 at 44.1 kHz and
// 64 kbit/s, mono, written to the application's cache and deleted once read.
const javaClass = "io.arandu.ayra.recorder.AyraRecorder"

const supported = true

func start(maxMS int64) string {
	code := "unavailable"
	_ = jni.Do(func(env jni.Env) error {
		class, err := env.Class(javaClass)
		if err != nil {
			return err
		}
		answer, err := env.CallStaticObject(class, "start", "(Landroid/content/Context;J)Ljava/lang/String;",
			jni.Obj(jni.Context()), jni.Long(maxMS))
		if err != nil {
			return err
		}
		defer env.DeleteLocal(answer)
		code = env.GoString(answer)
		return nil
	})
	return code
}

func stop() (data []byte, ms int64, code string) {
	code = "unavailable"
	_ = jni.Do(func(env jni.Env) error {
		class, err := env.Class(javaClass)
		if err != nil {
			return err
		}
		array, err := env.CallStaticObject(class, "stop", "()[B")
		if err != nil {
			return err
		}
		defer env.DeleteLocal(array)
		data = env.GoBytes(array)
		if ms, err = env.CallStaticLong(class, "lastDuration", "()J"); err != nil {
			return err
		}
		answer, err := env.CallStaticObject(class, "lastCode", "()Ljava/lang/String;")
		if err != nil {
			return err
		}
		defer env.DeleteLocal(answer)
		code = env.GoString(answer)
		return nil
	})
	return data, ms, code
}

func cancel() {
	_ = jni.Do(func(env jni.Env) error {
		class, err := env.Class(javaClass)
		if err != nil {
			return err
		}
		return env.CallStaticVoid(class, "cancel", "()V")
	})
}

func status() (state uint8, elapsedMS, milliDB int64) {
	_ = jni.Do(func(env jni.Env) error {
		class, err := env.Class(javaClass)
		if err != nil {
			return err
		}
		st, err := env.CallStaticInt(class, "state", "()I")
		if err != nil {
			return err
		}
		state = uint8(st)
		if elapsedMS, err = env.CallStaticLong(class, "elapsed", "()J"); err != nil {
			return err
		}
		milliDB, err = env.CallStaticLong(class, "level", "()J")
		return err
	})
	return state, elapsedMS, milliDB
}
