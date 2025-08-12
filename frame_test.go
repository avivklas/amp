package amp

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_frameReadWriter(t *testing.T) {
	codec := &msgPackHeaderCodec{}

	buf := bytes.NewBuffer([]byte{})
	w := frameWriter{
		w:           buf,
		bufPool:     bReuse{},
		headerCodec: codec,
	}

	r := frameReader{
		in:          buf,
		bufPool:     bReuse{},
		headerCodec: codec,
	}

	err := w.Write(&Frame{
		header: &header{map[string]string{"test": "test"}},
		data:   []byte("test"),
	})

	if !assert.NoError(t, err) {
		return
	}

	f := &Frame{header: &header{}}

	err = r.Read(f)
	if !assert.NoError(t, err) {
		return
	}

	assert.Equal(t, []byte("test"), f.data)
	assert.Equal(t, "test", f.header.Metadata["test"])
}

func Benchmark_frameReader(b *testing.B) {

	codec := &msgPackHeaderCodec{}

	buf := bytes.NewBuffer([]byte{})
	w := frameWriter{
		w:           buf,
		bufPool:     bReuse{},
		headerCodec: codec,
	}

	r := frameReader{
		in:          buf,
		bufPool:     bReuse{},
		headerCodec: codec,
	}

	f := &Frame{header: &header{}}

	for i := 0; i < b.N; i++ {
		buf.Reset()
		err := w.Write(&Frame{
			header: &header{map[string]string{"test": "test"}},
			data:   []byte("test"),
		})

		if !assert.NoError(b, err) {
			return
		}
		
		err = r.Read(f)
		if !assert.NoError(b, err) {
			return
		}
	}
}
