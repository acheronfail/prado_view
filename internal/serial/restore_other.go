//go:build !linux && (!darwin || !cgo)

package serial

func preparePortRestore(string) (func() error, error) {
	return func() error { return nil }, nil
}
