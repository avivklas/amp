package amp

import (
	"math/rand/v2"

	"github.com/stretchr/testify/assert"

	"testing"
)

func Test_bReuser(t *testing.T) {
	br := bReuse{}

	br.Use(7, func(b []byte) {
		copy(b, "12345678")
	})

	br.Use(6, func(b []byte) {
		assert.Equal(t, "123456", string(b))
	})

	br.Use(15, func(b []byte) {
		assert.Equal(t, make([]byte, 15), b)
	})

	br.Use(7, func(b []byte) {
		assert.Equal(t, "1234567", string(b))
	})
}

func Benchmark_bReuser(b *testing.B) {
	br := bReuse{}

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
