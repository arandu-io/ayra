//go:build android

package securestore

import (
	"fmt"

	"github.com/arandu-io/ayra/internal/jni"
)

// The Java half is io.arandu.ayra.securestore.AyraSecureStore, which the
// packager compiles from this package's android directory when the package
// is in the graph.
const javaClass = "io.arandu.ayra.securestore.AyraSecureStore"

const supported = true

func put(key string, value []byte) error {
	err := jni.Do(func(env jni.Env) error {
		class, err := env.Class(javaClass)
		if err != nil {
			return err
		}
		return env.CallStaticVoid(class, "put", "(Landroid/content/Context;Ljava/lang/String;[B)V",
			jni.Obj(jni.Context()), jni.Obj(env.String(key)), jni.Obj(env.Bytes(value)))
	})
	if err != nil {
		return fmt.Errorf("securestore: put: %w", err)
	}
	return nil
}

func get(key string) ([]byte, bool, error) {
	var value []byte
	err := jni.Do(func(env jni.Env) error {
		class, err := env.Class(javaClass)
		if err != nil {
			return err
		}
		ref, err := env.CallStaticObject(class, "get", "(Landroid/content/Context;Ljava/lang/String;)[B",
			jni.Obj(jni.Context()), jni.Obj(env.String(key)))
		if err != nil {
			return err
		}
		value = env.GoBytes(ref)
		return nil
	})
	if err != nil {
		return nil, false, fmt.Errorf("securestore: get: %w", err)
	}
	return value, value != nil, nil
}

func remove(key string) error {
	err := jni.Do(func(env jni.Env) error {
		class, err := env.Class(javaClass)
		if err != nil {
			return err
		}
		return env.CallStaticVoid(class, "delete", "(Landroid/content/Context;Ljava/lang/String;)V",
			jni.Obj(jni.Context()), jni.Obj(env.String(key)))
	})
	if err != nil {
		return fmt.Errorf("securestore: delete: %w", err)
	}
	return nil
}
