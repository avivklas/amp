package amp

import (
	"encoding/binary"
	"errors"
	"io"
)

var errNilFrame = errors.New("cannot read into nil Frame")

// Frame represents a single protocol unit sent over a stream.
// It consists of metadata key-value pairs (header) and binary payload (data).
type Frame struct {
	header *header
	data   []byte
}

// NewFrame constructs an initialized Frame ready for setting metadata and data.
func NewFrame() *Frame {
	return &Frame{
		header: &header{Metadata: make(map[string]string)},
	}
}

// Reset clears the frame's data slice and map entries in-place for zero-allocation reuse.
func (f *Frame) Reset() {
	if f.header == nil {
		f.header = &header{}
	}
	if f.header.Metadata == nil {
		f.header.Metadata = make(map[string]string)
	} else {
		clear(f.header.Metadata)
	}
	f.data = f.data[:0]
}

// Data returns the raw payload slice of the frame.
func (f *Frame) Data() []byte {
	return f.data
}

// SetData assigns the raw payload slice for the frame.
func (f *Frame) SetData(b []byte) {
	f.data = b
}

// Metadata retrieves the value for a specific metadata key, returning ok=false if not found.
func (f *Frame) Metadata(key string) (res string, ok bool) {
	if f.header == nil || f.header.Metadata == nil {
		return "", false
	}
	res, ok = f.header.Metadata[key]
	return res, ok
}

// SetMetadata sets a key-value pair in the frame's header metadata.
func (f *Frame) SetMetadata(key, value string) {
	if f.header == nil {
		f.header = &header{}
	}
	if f.header.Metadata == nil {
		f.header.Metadata = make(map[string]string)
	}
	f.header.Metadata[key] = value
}

// SetMetadataMap sets the complete metadata map for the frame.
func (f *Frame) SetMetadataMap(m map[string]string) {
	if f.header == nil {
		f.header = &header{}
	}
	f.header.Metadata = m
}

// MetadataMap returns the underlying metadata key-value map.
func (f *Frame) MetadataMap() map[string]string {
	if f.header == nil {
		return nil
	}
	return f.header.Metadata
}

type header struct {
	Metadata map[string]string `json:"metadata" msgpack:"metadata"`
}

// FrameReader defines an interface for reading protocol frames from a stream.
type FrameReader interface {
	Read(f *Frame) error
}

// FrameWriter defines an interface for writing protocol frames to a stream.
type FrameWriter interface {
	Write(f *Frame) error
}

// FrameReadWriter aggregates FrameReader and FrameWriter interfaces.
type FrameReadWriter interface {
	FrameReader
	FrameWriter
}

type frameWriter struct {
	w           io.Writer
	bufPool     bReuse
	headerCodec HeaderCodec
	lenBuf      [4]byte
}

// Write serializes and writes a Frame to the underlying writer stream.
func (fw *frameWriter) Write(f *Frame) error {
	var h *header
	if f != nil {
		h = f.header
	}

	if err := fw.writeHeader(h); err != nil {
		return err
	}

	var dataLen uint32
	if f != nil {
		dataLen = uint32(len(f.data))
	}

	if err := fw.writeLen(dataLen); err != nil {
		return err
	}

	if dataLen > 0 {
		if _, err := fw.w.Write(f.data); err != nil {
			return err
		}
	}

	return nil
}

func (fw *frameWriter) writeHeader(h *header) error {
	if h == nil || len(h.Metadata) == 0 {
		return fw.writeLen(0)
	}

	if encTo, ok := fw.headerCodec.(HeaderEncoderTo); ok {
		return encTo.EncodeTo(fw.w, h)
	}

	raw, err := fw.headerCodec.Encode(h)
	if err != nil {
		return err
	}

	if err := fw.writeLen(uint32(len(raw))); err != nil {
		return err
	}

	if len(raw) > 0 {
		if _, err := fw.w.Write(raw); err != nil {
			return err
		}
	}

	return nil
}


func (fw *frameWriter) writeLen(l uint32) error {
	binary.LittleEndian.PutUint32(fw.lenBuf[:], l)
	_, err := fw.w.Write(fw.lenBuf[:])
	return err
}

type frameReader struct {
	in          io.Reader
	bufPool     bReuse
	headerCodec HeaderCodec
	lenBuf      [4]byte
}

// Read reads a single Frame from the underlying reader stream.
func (fr *frameReader) Read(f *Frame) error {
	if f == nil {
		return errNilFrame
	}

	if f.header == nil {
		f.header = &header{Metadata: make(map[string]string)}
	} else if f.header.Metadata == nil {
		f.header.Metadata = make(map[string]string)
	} else {
		clear(f.header.Metadata)
	}

	if err := fr.readHeader(f.header); err != nil {
		return err
	}

	return fr.readData(f)
}

func (fr *frameReader) readLen() (uint32, error) {
	if _, err := io.ReadFull(fr.in, fr.lenBuf[:]); err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint32(fr.lenBuf[:]), nil
}


func (fr *frameReader) readHeader(h *header) error {
	l, err := fr.readLen()
	if err != nil {
		return err
	}

	if l == 0 {
		return nil
	}

	buf := fr.bufPool.Get(int(l))
	_, err = io.ReadFull(fr.in, buf)
	if err == nil {
		err = fr.headerCodec.Decode(h, buf)
	}
	fr.bufPool.Put(buf)

	return err
}

func (fr *frameReader) readData(f *Frame) error {
	l, err := fr.readLen()
	if err != nil {
		return err
	}

	if l == 0 {
		f.data = f.data[:0]
		return nil
	}

	if cap(f.data) >= int(l) {
		f.data = f.data[:l]
	} else {
		f.data = make([]byte, l)
	}

	if _, err := io.ReadFull(fr.in, f.data); err != nil {
		return err
	}

	return nil
}


