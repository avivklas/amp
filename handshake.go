package amp

import (
	"fmt"
	"io"
)

// WriteHandshake sends an initial metadata Frame over a writer stream (such as a net.Conn).
// This is used in virtual networking setups to prepend connection header info (e.g. client IP, virtual host).
func WriteHandshake(w io.Writer, meta map[string]string) error {
	stream := NewStreamReadWriter(nil, w)
	f := NewFrame()
	f.SetMetadataMap(meta)
	if err := stream.Write(f); err != nil {
		return fmt.Errorf("handshake write failed: %w", err)
	}
	return nil
}

// ReadHandshake reads an initial metadata Frame from a reader stream.
// It returns the metadata key-value map sent by the remote peer.
func ReadHandshake(r io.Reader) (map[string]string, error) {
	stream := NewStreamReadWriter(r, nil)
	f := NewFrame()
	if err := stream.Read(f); err != nil {
		return nil, fmt.Errorf("handshake read failed: %w", err)
	}
	return f.MetadataMap(), nil
}

// Handshake performs a bidirectional metadata exchange over an io.ReadWriter stream.
func Handshake(rw io.ReadWriter, localMeta map[string]string) (peerMeta map[string]string, err error) {
	if err := WriteHandshake(rw, localMeta); err != nil {
		return nil, err
	}
	return ReadHandshake(rw)
}
