package amp

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"sync"

	"github.com/vmihailenco/msgpack/v5"
)

// PayloadCodec defines the interface for encoding and decoding raw frame payload data.
type PayloadCodec interface {
	Encode(dst, src []byte) error
	Decode(dst, src []byte) error
}

// HeaderCodec defines the interface for serializing and deserializing frame header metadata.
type HeaderCodec interface {
	Encode(h *header) ([]byte, error)
	Decode(h *header, b []byte) error
}

// HeaderEncoderTo is an optional interface implemented by codecs that can encode headers
// directly to an io.Writer without intermediate allocations.
type HeaderEncoderTo interface {
	EncodeTo(w io.Writer, h *header) error
}

var headerBufPool = sync.Pool{
	New: func() any {
		return &bytes.Buffer{}
	},
}

// MsgPackHeaderCodec implements HeaderCodec using MessagePack serialization.
type MsgPackHeaderCodec struct{}

// Encode serializes a frame header using MessagePack.
func (m *MsgPackHeaderCodec) Encode(h *header) ([]byte, error) {
	return msgpack.Marshal(h)
}

// EncodeTo serializes a frame header using MessagePack directly to w with zero allocations.
func (m *MsgPackHeaderCodec) EncodeTo(w io.Writer, h *header) error {
	if h == nil || len(h.Metadata) == 0 {
		var buf [4]byte
		binary.LittleEndian.PutUint32(buf[:], 0)
		_, err := w.Write(buf[:])
		return err
	}

	buf := headerBufPool.Get().(*bytes.Buffer)
	buf.Reset()
	defer headerBufPool.Put(buf)

	enc := msgpack.NewEncoder(buf)
	if err := enc.Encode(h); err != nil {
		return fmt.Errorf("failed to encode header: %w", err)
	}

	rawLen := uint32(buf.Len())
	var lenBuf [4]byte
	binary.LittleEndian.PutUint32(lenBuf[:], rawLen)

	if _, err := w.Write(lenBuf[:]); err != nil {
		return err
	}

	_, err := buf.WriteTo(w)
	return err
}

// Decode deserializes bytes into a frame header using MessagePack.
func (m *MsgPackHeaderCodec) Decode(h *header, b []byte) error {
	return msgpack.Unmarshal(b, h)
}

// BinaryHeaderCodec provides a zero-allocation compact binary key-value encoder/decoder.
type BinaryHeaderCodec struct{}

// EncodeTo serializes header metadata key-value pairs into binary format directly to w.
func (b *BinaryHeaderCodec) EncodeTo(w io.Writer, h *header) error {
	if h == nil || len(h.Metadata) == 0 {
		var buf [4]byte
		binary.LittleEndian.PutUint32(buf[:], 0)
		_, err := w.Write(buf[:])
		return err
	}

	buf := headerBufPool.Get().(*bytes.Buffer)
	buf.Reset()
	defer headerBufPool.Put(buf)

	// Write number of entries (uint16)
	var countBuf [2]byte
	binary.LittleEndian.PutUint16(countBuf[:], uint16(len(h.Metadata)))
	buf.Write(countBuf[:])

	for k, v := range h.Metadata {
		var strLenBuf [2]byte
		// Write key length and key bytes
		binary.LittleEndian.PutUint16(strLenBuf[:], uint16(len(k)))
		buf.Write(strLenBuf[:])
		buf.WriteString(k)

		// Write val length and val bytes
		binary.LittleEndian.PutUint16(strLenBuf[:], uint16(len(v)))
		buf.Write(strLenBuf[:])
		buf.WriteString(v)
	}

	rawLen := uint32(buf.Len())
	var lenBuf [4]byte
	binary.LittleEndian.PutUint32(lenBuf[:], rawLen)

	if _, err := w.Write(lenBuf[:]); err != nil {
		return err
	}

	_, err := buf.WriteTo(w)
	return err
}

// Encode serializes header metadata using BinaryHeaderCodec.
func (b *BinaryHeaderCodec) Encode(h *header) ([]byte, error) {
	buf := &bytes.Buffer{}
	if err := b.EncodeTo(buf, h); err != nil {
		return nil, err
	}
	// Strip 4-byte length prefix
	if buf.Len() >= 4 {
		return buf.Bytes()[4:], nil
	}
	return buf.Bytes(), nil
}

// Decode deserializes binary bytes into a frame header.
func (b *BinaryHeaderCodec) Decode(h *header, data []byte) error {
	if len(data) < 2 {
		return nil
	}

	if h.Metadata == nil {
		h.Metadata = make(map[string]string)
	}

	count := binary.LittleEndian.Uint16(data[:2])
	offset := 2

	for i := 0; i < int(count); i++ {
		if offset+2 > len(data) {
			return fmt.Errorf("malformed binary header: unexpected EOF reading key length")
		}
		kLen := int(binary.LittleEndian.Uint16(data[offset : offset+2]))
		offset += 2

		if offset+kLen > len(data) {
			return fmt.Errorf("malformed binary header: unexpected EOF reading key")
		}
		key := string(data[offset : offset+kLen])
		offset += kLen

		if offset+2 > len(data) {
			return fmt.Errorf("malformed binary header: unexpected EOF reading value length")
		}
		vLen := int(binary.LittleEndian.Uint16(data[offset : offset+2]))
		offset += 2

		if offset+vLen > len(data) {
			return fmt.Errorf("malformed binary header: unexpected EOF reading value")
		}
		val := string(data[offset : offset+vLen])
		offset += vLen

		h.Metadata[key] = val
	}

	return nil
}

