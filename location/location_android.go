//go:build android

package location

import "github.com/arandu-io/ayra/internal/jni"

// The Java half is io.arandu.ayra.location.AyraLocation, which the packager
// compiles from this package's android directory when the package is in the
// graph, with the permissions of the manifest fragment beside it:
// LocationManager's GPS and network providers on the main looper, no Google
// Play services.
const javaClass = "io.arandu.ayra.location.AyraLocation"

const supported = true

func start() string {
	code := "unavailable"
	_ = jni.Do(func(env jni.Env) error {
		class, err := env.Class(javaClass)
		if err != nil {
			return err
		}
		answer, err := env.CallStaticObject(class, "start", "(Landroid/content/Context;)Ljava/lang/String;", jni.Obj(jni.Context()))
		if err != nil {
			return err
		}
		defer env.DeleteLocal(answer)
		code = env.GoString(answer)
		return nil
	})
	return code
}

func stop() {
	_ = jni.Do(func(env jni.Env) error {
		class, err := env.Class(javaClass)
		if err != nil {
			return err
		}
		return env.CallStaticVoid(class, "stop", "()V")
	})
}

func state() uint8 {
	var s int
	_ = jni.Do(func(env jni.Env) error {
		class, err := env.Class(javaClass)
		if err != nil {
			return err
		}
		s, err = env.CallStaticInt(class, "state", "(Landroid/content/Context;)I", jni.Obj(jni.Context()))
		return err
	})
	return uint8(s)
}

func last() string {
	var fix string
	_ = jni.Do(func(env jni.Env) error {
		class, err := env.Class(javaClass)
		if err != nil {
			return err
		}
		answer, err := env.CallStaticObject(class, "last", "()Ljava/lang/String;")
		if err != nil {
			return err
		}
		defer env.DeleteLocal(answer)
		fix = env.GoString(answer)
		return nil
	})
	return fix
}
