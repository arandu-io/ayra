//go:build android

package haptic

import "github.com/arandu-io/ayra/internal/jni"

// The Java half is io.arandu.ayra.haptic.AyraHaptic, which the packager
// compiles from this package's android directory when the package is in the
// graph. It posts the effect to the window's view on the main thread.
const javaClass = "io.arandu.ayra.haptic.AyraHaptic"

const supported = true

func play(e Effect) {
	_ = jni.Do(func(env jni.Env) error {
		class, err := env.Class(javaClass)
		if err != nil {
			return err
		}
		return env.CallStaticVoid(class, "play", "(I)V", jni.Int(int(e)))
	})
}
