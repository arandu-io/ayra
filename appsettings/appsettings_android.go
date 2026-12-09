//go:build android

package appsettings

import (
	"errors"

	"github.com/arandu-io/ayra/internal/jni"
)

// The Java half is io.arandu.ayra.appsettings.AyraAppSettings, which the
// packager compiles from this package's android directory when the package is
// in the graph.
const javaClass = "io.arandu.ayra.appsettings.AyraAppSettings"

const supported = true

// errNoPage is a phone whose settings application has no page for it, which
// some builds for kiosks and cars remove.
var errNoPage = errors.New("appsettings: the system has no settings page for this application")

func open() error {
	return jni.Do(func(env jni.Env) error {
		class, err := env.Class(javaClass)
		if err != nil {
			return err
		}
		ok, err := env.CallStaticBool(class, "open", "(Landroid/content/Context;)Z", jni.Obj(jni.Context()))
		if err != nil {
			return err
		}
		if !ok {
			return errNoPage
		}
		return nil
	})
}
