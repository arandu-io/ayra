//go:build android

package thermal

import "github.com/arandu-io/ayra/internal/jni"

// The Java half is io.arandu.ayra.thermal.AyraThermal, which the packager
// compiles from this package's android directory when the package is in the
// graph.
const javaClass = "io.arandu.ayra.thermal.AyraThermal"

const supported = true

func current() State {
	status := -1
	_ = jni.Do(func(env jni.Env) error {
		class, err := env.Class(javaClass)
		if err != nil {
			return err
		}
		status, err = env.CallStaticInt(class, "status", "(Landroid/content/Context;)I", jni.Obj(jni.Context()))
		return err
	})
	return fromAndroid(status)
}
