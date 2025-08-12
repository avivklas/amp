package amp

import (
	"io"
	_ "io"
	"sync"
)

func StreamServer(rw io.ReadWriter) *Stream {
	codec := &msgPackHeaderCodec{}
	return &Stream{
		FrameReader: &frameReader{
			in:          rw,
			bufPool:     bReuse{},
			headerCodec: codec,
		},
		FrameWriter: &frameWriter{
			w:           rw,
			bufPool:     bReuse{},
			headerCodec: codec,
		},
	}
}

type Stream struct {
	FrameReader
	FrameWriter
}

var framePool = sync.Pool{New: func() any {
	return make([]byte, 4)
}}

type streamReader struct {
	//codec     Codec
	framePool *sync.Pool
}

//func NewStream() *streamReadWriter {
//	return nil
//}
