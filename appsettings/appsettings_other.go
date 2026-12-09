//go:build !android && !ios

package appsettings

const supported = false

func open() error { return ErrUnsupported }
