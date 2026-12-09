//go:build android

package media

import (
	"strings"

	"github.com/arandu-io/ayra/internal/jni"
)

// The Java half is io.arandu.ayra.media (AyraMedia, AyraMediaActivity,
// AyraMediaProvider, AyraMediaPlayer), which the packager compiles from this
// package's android directory when the package is in the graph, together with
// the manifest fragment that declares the activity and the provider. Nothing
// here adds a permission: the camera permission is asked only by an
// application that declares it for itself (see ErrPermissionDenied).
const (
	javaClass   = "io.arandu.ayra.media.AyraMedia"
	playerClass = "io.arandu.ayra.media.AyraMediaPlayer"
)

const supported = true

func pick(id, kind int, types []string, opts ImageOptions, maxBytes int64) error {
	var code string
	err := jni.Do(func(env jni.Env) error {
		class, err := env.Class(javaClass)
		if err != nil {
			return err
		}
		joined := env.String(strings.Join(types, "\n"))
		defer env.DeleteLocal(joined)
		answer, err := env.CallStaticObject(class, "pick", "(Landroid/content/Context;IILjava/lang/String;IIJ)Ljava/lang/String;",
			jni.Obj(jni.Context()), jni.Int(id), jni.Int(kind), jni.Obj(joined),
			jni.Int(opts.MaxSide), jni.Int(opts.Quality), jni.Long(maxBytes))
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
	return errorOf(code, "")
}

func open(f File) error {
	var code string
	err := jni.Do(func(env jni.Env) error {
		class, err := env.Class(javaClass)
		if err != nil {
			return err
		}
		data, name, typ := env.Bytes(f.Data), env.String(f.Name), env.String(f.Type)
		defer env.DeleteLocal(data)
		defer env.DeleteLocal(name)
		defer env.DeleteLocal(typ)
		answer, err := env.CallStaticObject(class, "open", "(Landroid/content/Context;[BLjava/lang/String;Ljava/lang/String;)Ljava/lang/String;",
			jni.Obj(jni.Context()), jni.Obj(data), jni.Obj(name), jni.Obj(typ))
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
	return errorOf(code, "")
}

func playerLoad(f File) error {
	var code string
	err := jni.Do(func(env jni.Env) error {
		class, err := env.Class(playerClass)
		if err != nil {
			return err
		}
		data, name := env.Bytes(f.Data), env.String(f.Name)
		defer env.DeleteLocal(data)
		defer env.DeleteLocal(name)
		answer, err := env.CallStaticObject(class, "load", "(Landroid/content/Context;[BLjava/lang/String;)Ljava/lang/String;",
			jni.Obj(jni.Context()), jni.Obj(data), jni.Obj(name))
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
	return errorOf(code, "")
}

func playerStart() error {
	var code string
	err := jni.Do(func(env jni.Env) error {
		class, err := env.Class(playerClass)
		if err != nil {
			return err
		}
		answer, err := env.CallStaticObject(class, "start", "()Ljava/lang/String;")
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
	return errorOf(code, "")
}

func playerPause()   { playerVoid("pause", "()V") }
func playerRelease() { playerVoid("release", "()V") }

func playerSeek(ms int64) { playerVoid("seek", "(J)V", jni.Long(ms)) }

func playerVoid(name, sig string, args ...jni.Value) {
	_ = jni.Do(func(env jni.Env) error {
		class, err := env.Class(playerClass)
		if err != nil {
			return err
		}
		return env.CallStaticVoid(class, name, sig, args...)
	})
}

func playerState() (playing bool, pos, dur int64) {
	_ = jni.Do(func(env jni.Env) error {
		class, err := env.Class(playerClass)
		if err != nil {
			return err
		}
		if playing, err = env.CallStaticBool(class, "playing", "()Z"); err != nil {
			return err
		}
		if pos, err = env.CallStaticLong(class, "position", "()J"); err != nil {
			return err
		}
		dur, err = env.CallStaticLong(class, "duration", "()J")
		return err
	})
	return playing, pos, dur
}
