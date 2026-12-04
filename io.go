package ion

import (
	"errors"
	"reflect"
	"sync"
)

type (
	// Reader reads domain values for one operation.
	Reader[T any] interface{ Read(Context) ([]T, error) }
	// Writer ...
	Writer[T any] interface{ Write(Context, ...T) error }
)

// Readers is the package-wide registry of reader factories.
var Readers = readers{}

type readers struct{ registry sync.Map }

// Use registers a factory for reads of T using queries of type Q.
// It panics if the factory is nil or a reader for the T and Q pair is already registered.
func (r *readers) Use[T, Q any](factory func(Q) Reader[T]) *readers {
	if factory == nil {
		panic("ion.Readers.Use: nil factory")
	}
	k := key{result: reflect.TypeFor[T](), query: reflect.TypeFor[Q]()}
	if _, loaded := r.registry.LoadOrStore(k, factory); loaded {
		panic("ion.Readers.Use: reader already registered for " + k.result.String() + " with " + k.query.String())
	}
	return r
}

// Read creates a reader for T using q and returns all values it reads.
func (r *readers) Read[T, Q any](ctx Context, q Q) ([]T, error) {
	k := key{result: reflect.TypeFor[T](), query: reflect.TypeFor[Q]()}
	v, ok := r.registry.Load(k)
	if !ok {
		return nil, errors.New("ion.Readers.Read: reader not registered")
	}
	return v.(func(Q) Reader[T])(q).Read(ctx)
}

func UseWriter[T any](w Writer[T]) {}

type key struct{ result, query reflect.Type }
