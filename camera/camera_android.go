//go:build android

package camera

import (
	"github.com/arandu-io/ayra/internal/jni"

	// The permission to use the camera, which the packager reads from the
	// graph and writes into the manifest. Asking the person for it is the Java
	// half's work: it is a "dangerous" permission.
	_ "github.com/arandu-io/ayra/engine/app/permission/camera"
)

// The Java half is io.arandu.ayra.camera.AyraCamera, which the packager
// compiles from this package's android directory when the package is in the
// graph: Camera2 delivering YUV_420_888 through an ImageReader that keeps the
// newest picture, the permission, and the activity's pauses.
//
// A picture's planes are direct buffers owned by the camera, read by Go in
// place while the native call runs and closed by Java when it returns, so
// nothing is copied between the camera and the handler.
const javaClass = "io.arandu.ayra.camera.AyraCamera"

const supported = true

func start(cfg Config) error {
	return jni.Do(func(env jni.Env) error {
		class, err := env.Class(javaClass)
		if err != nil {
			return err
		}
		return env.CallStaticVoid(class, "start", "(Landroid/content/Context;IIIZIZ)V",
			jni.Obj(jni.Context()), jni.Int(cfg.Width), jni.Int(cfg.Height), jni.Int(int(cfg.Facing)),
			jni.Bool(cfg.Preview), jni.Int(cfg.FrameRate), jni.Bool(cfg.Stabilization))
	})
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

func setFacing(f Facing) error {
	return request("facing", "(I)Ljava/lang/String;", jni.Int(int(f)))
}

func setTorch(on bool) error {
	return request("torch", "(Z)Ljava/lang/String;", jni.Bool(on))
}

// request calls a static method of the Java half that answers a code: empty
// when it did what was asked.
func request(name, sig string, arg jni.Value) error {
	var code string
	err := jni.Do(func(env jni.Env) error {
		class, err := env.Class(javaClass)
		if err != nil {
			return err
		}
		answer, err := env.CallStaticObject(class, name, sig, arg)
		if err != nil {
			return err
		}
		defer env.DeleteLocal(answer)
		code = env.GoString(answer)
		return nil
	})
	if err != nil {
		return err
	}
	return errorOf(code)
}
