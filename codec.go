package amp

import (
	"github.com/vmihailenco/msgpack/v5"
)

type PayloadCodec interface {
	Encode([]byte, []byte) error
	Decode([]byte, []byte) error
}

type HeaderCodec interface {
	Encode(*header) ([]byte, error)
	Decode(*header, []byte) error
}

type msgPackHeaderCodec struct {
}

func (m *msgPackHeaderCodec) Encode(h *header) ([]byte, error) {
	return msgpack.Marshal(h)

}

func (m *msgPackHeaderCodec) Decode(h *header, b []byte) error {
	return msgpack.Unmarshal(b, h)
}
