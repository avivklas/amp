package amp

import (
	"math/bits"
	"sync"
)

// bReuse provides thread-safe byte buffer pooling keyed by power-of-two size buckets.
type bReuse struct {
	pools [32]sync.Pool
}

// Get retrieves a byte slice of length l with underlying power-of-two capacity from the pool.
// The caller should return the buffer using Put when done.
func (br *bReuse) Get(l int) []byte {
	if l <= 0 {
		return nil
	}

	idx := poolIndex(l)
	p := &br.pools[idx]
	v := p.Get()

	if v == nil {
		return make([]byte, l, 1<<idx)
	}

	buf := v.([]byte)
	return buf[:l]
}

// Put returns a buffer slice back to its corresponding power-of-two size bucket pool.
func (br *bReuse) Put(buf []byte) {
	c := cap(buf)
	if c <= 0 {
		return
	}

	idx := poolIndex(c)
	br.pools[idx].Put(buf[:c])
}

// Use retrieves a byte slice of at least size l from the pool, calls fn with the slice trimmed to length l,
// and returns the underlying buffer back to the pool when fn completes.
func (br *bReuse) Use(l int, fn func([]byte)) {
	if l <= 0 {
		fn(nil)
		return
	}

	buf := br.Get(l)
	fn(buf)
	br.Put(buf)
}

// poolIndex returns the power-of-two bucket index for a given requested buffer length l.
func poolIndex(l int) int {
	if l <= 1 {
		return 0
	}
	return bits.Len(uint(l - 1))
}


