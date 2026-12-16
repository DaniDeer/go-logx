package filesink

import (
	"fmt"
	"io/fs"
	"reflect"
)

// Open acquires a backend and transfers ownership to the caller.
//
// The backend owns operation synchronization and resource release.
// On acquisition failure, the factory retains responsibility for
// releasing any partially acquired resources.
func Open(config Config, factory Factory) (Backend, error) {
	if factory == nil {
		return nil, fmt.Errorf("%w: nil backend factory", fs.ErrInvalid)
	}

	backend, err := factory(config)
	if err != nil {
		return nil, err
	}

	if isNilBackend(backend) {
		return nil, fmt.Errorf("%w: nil acquired backend", fs.ErrInvalid)
	}

	return backend, nil
}

// isNilBackend rejects both nil interfaces and typed-nil backends
// at the acquisition boundary.
func isNilBackend(backend Backend) bool {
	if backend == nil {
		return true
	}

	value := reflect.ValueOf(backend)

	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Map,
		reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}
