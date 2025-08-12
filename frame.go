package amp

import (
	"encoding/binary"
	"fmt"
	"io"
)

type Frame struct {
	header *header
	data   []byte
}

func (f *Frame) Reset() {
	f.header = &header{Metadata: make(map[string]string)}
}

func (f *Frame) Data() []byte {
	return f.data
}

func (f *Frame) SetData(b []byte) {
	f.data = b
}

func (f *Frame) Metadata(key string) (res string, ok bool) {
	if f.header == nil {
		return
	}

	res, ok = f.header.Metadata[key]

	return
}

type header struct {
	Metadata map[string]string `json:"metadata"`
}

type FrameReader interface {
	Read(f *Frame) error
}

type FrameWriter interface {
	Write(f *Frame) error
}

type FrameReadWriter interface {
	FrameReader
	FrameWriter
}

type frameWriter struct {
	w           io.Writer
	bufPool     bReuse
	headerCodec HeaderCodec
}

func (fw *frameWriter) Write(f *Frame) error {
	err := fw.writeHeader(f.header)
	if err != nil {
		return err
	}

	err = fw.writeLen(uint32(len(f.data)))
	if err != nil {
		return err
	}

	_, err = fw.w.Write(f.data)

	return err
}

func (fw *frameWriter) writeHeader(h *header) (err error) {
	raw, err := fw.headerCodec.Encode(h)
	if err != nil {
		return err
	}

	err = fw.writeLen(uint32(len(raw)))
	if err != nil {
		return err
	}

	_, err = fw.w.Write(raw)

	return err
}

func (fw *frameWriter) writeLen(len uint32) error {
	return binary.Write(fw.w, binary.LittleEndian, len)
}

type frameReader struct {
	in          io.Reader
	bufPool     bReuse
	headerCodec HeaderCodec
}

func (fr *frameReader) Read(f *Frame) (err error) {
	err = fr.readHeader(f.header)
	if err != nil {
		return fmt.Errorf("failed to read header: %w", err)
	}

	f.data, err = fr.readData()

	return
}

func (fr *frameReader) readLen() (len uint32, err error) {
	fr.bufPool.Use(4, func(buf []byte) {
		_, err = fr.in.Read(buf)
		if err != nil {
			return
		}

		len = binary.LittleEndian.Uint32(buf)

		return
	})

	return
}

func (fr *frameReader) readHeader(h *header) (err error) {
	l, err := fr.readLen()
	if err != nil {
		err = fmt.Errorf("failed to read header: %w", err)

		return
	}

	fr.bufPool.Use(int(l), func(buf []byte) {
		_, err = fr.in.Read(buf)
		if err != nil {
			return
		}

		err = fr.headerCodec.Decode(h, buf)

		return
	})

	return
}

func (fr *frameReader) readData() (data []byte, err error) {
	l, err := fr.readLen()
	if err != nil {
		err = fmt.Errorf("failed to read frame data: %w", err)

		return
	}

	data = make([]byte, l)

	fr.bufPool.Use(int(l), func(buf []byte) {
		_, err = fr.in.Read(data)
	})

	return
}
