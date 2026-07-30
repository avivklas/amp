package amp

import (
	"math/rand/v2"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBReuse(t *testing.T) {
	br := &bReuse{}

	br.Use(7, func(b []byte) {
		assert.Equal(t, 7, len(b))
		assert.GreaterOrEqual(t, cap(b), 7)
		copy(b, "1234567")
		assert.Equal(t, "1234567", string(b))
	})

	br.Use(15, func(b []byte) {
		assert.Equal(t, 15, len(b))
		assert.GreaterOrEqual(t, cap(b), 15)
	})

	br.Use(0, func(b []byte) {
		assert.Nil(t, b)
	})
}


func TestPoolIndex(t *testing.T) {
	assert.Equal(t, 0, poolIndex(0))
	assert.Equal(t, 0, poolIndex(1))
	assert.Equal(t, 1, poolIndex(2))
	assert.Equal(t, 2, poolIndex(3))
	assert.Equal(t, 2, poolIndex(4))
	assert.Equal(t, 3, poolIndex(5))
	assert.Equal(t, 3, poolIndex(8))
	assert.Equal(t, 4, poolIndex(9))
}

func TestBReuseConcurrent(t *testing.T) {
	br := &bReuse{}
	var wg sync.WaitGroup

	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				sz := (j % 128) + 1
				br.Use(sz, func(b []byte) {
					assert.Equal(t, sz, len(b))
				})
			}
		}()
	}
	wg.Wait()
}

func BenchmarkBReuse(b *testing.B) {
	br := &bReuse{}
	op := func(buf []byte) {}

	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		l := rand.IntN(2 << 10)
		if l <= 2 {
			l = 3
		}
		br.Use(l, op)
	}
}

