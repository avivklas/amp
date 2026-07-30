package amp

import (
	"io"
)

// Stream wraps an io.ReadWriter to provide protocol frame reading and writing capabilities.
type Stream struct {
	FrameReader
	FrameWriter
}

// NewStream creates a new Stream from an io.ReadWriter using the default MsgPackHeaderCodec.
func NewStream(rw io.ReadWriter) *Stream {
	return NewStreamReadWriter(rw, rw)
}

// NewStreamReadWriter creates a Stream from separate io.Reader and io.Writer streams.
func NewStreamReadWriter(r io.Reader, w io.Writer) *Stream {
	return NewStreamWithCodecReadWriter(r, w, &MsgPackHeaderCodec{})
}

// NewStreamWithCodec creates a Stream from an io.ReadWriter using a custom HeaderCodec.
func NewStreamWithCodec(rw io.ReadWriter, codec HeaderCodec) *Stream {
	return NewStreamWithCodecReadWriter(rw, rw, codec)
}

// NewStreamWithCodecReadWriter creates a Stream from separate r/w streams using a custom HeaderCodec.
func NewStreamWithCodecReadWriter(r io.Reader, w io.Writer, codec HeaderCodec) *Stream {
	if codec == nil {
		codec = &MsgPackHeaderCodec{}
	}
	return &Stream{
		FrameReader: &frameReader{
			in:          r,
			bufPool:     bReuse{},
			headerCodec: codec,
		},
		FrameWriter: &frameWriter{
			w:           w,
			bufPool:     bReuse{},
			headerCodec: codec,
		},
	}
}

// StreamServer is an alias for NewStream, provided for backward compatibility.
func StreamServer(rw io.ReadWriter) *Stream {
	return NewStream(rw)
}


