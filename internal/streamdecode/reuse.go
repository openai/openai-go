// Package streamdecode lets SDK event types opt in to reusable SSE decode
// storage without introducing a dependency from ssestream on API packages.
package streamdecode

import (
	"reflect"
	"sync"
)

var reusable sync.Map

// RegisterReusable opts in an exact SDK value type during initialization.
// Its decoder must never expose a pointer into the destination to callers.
func RegisterReusable[T any]() {
	reusable.Store(reflect.TypeFor[T](), struct{}{})
}

// CanReuse reports whether the stream can clear the destination after copying T.
func CanReuse[T any]() bool {
	_, ok := reusable.Load(reflect.TypeFor[T]())
	return ok
}
