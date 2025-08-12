package amp

import (
	"math"
	"sync"

	"github.com/colega/zeropool"
)

type reuse[T any] func(fn func(t T) T)

func reuser[T any](new func() T) reuse[T] {
	pool := sync.Pool{New: func() any {
		return new()
	}}

	return func(fn func(t T) T) {
		t := pool.Get().(T)
		defer func() {
			_ = recover()

			pool.Put(t)
		}()

		t = fn(t)
	}
}

type bReuse map[int]*zeropool.Pool[[]byte]

func (m bReuse) Use(l int, fn func([]byte)) {
	n := int(math.Pow(2, math.Ceil(math.Log2(float64(l)))))
	r, ok := m[n]
	if !ok {
		r = m.init(n)
	}

	b := r.Get()
	fn(b[:l])
	r.Put(b)
}

func (m bReuse) init(l int) *zeropool.Pool[[]byte] {
	p := zeropool.New(func() []byte {
		return make([]byte, l)
	})

	m[l] = &p

	return &p
}
