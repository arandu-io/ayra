//go:build !android && !ios

package securestore

const supported = false

func put(string, []byte) error         { return ErrUnsupported }
func get(string) ([]byte, bool, error) { return nil, false, ErrUnsupported }
func remove(string) error              { return ErrUnsupported }
