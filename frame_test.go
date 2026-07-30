package amp

import (
	"bytes"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFrameReadWriter(t *testing.T) {
	buf := &bytes.Buffer{}
	stream := NewStream(buf)

	fOut := NewFrame()
	fOut.SetMetadata("client_ip", "192.168.1.10")
	fOut.SetMetadata("vhost", "example.com")
	fOut.SetData([]byte("hello virtual stream"))

	err := stream.Write(fOut)
	require.NoError(t, err)

	fIn := NewFrame()
	err = stream.Read(fIn)
	require.NoError(t, err)

	assert.Equal(t, []byte("hello virtual stream"), fIn.Data())
	val, ok := fIn.Metadata("client_ip")
	assert.True(t, ok)
	assert.Equal(t, "192.168.1.10", val)

	val, ok = fIn.Metadata("vhost")
	assert.True(t, ok)
	assert.Equal(t, "example.com", val)
}

// chunkedReader simulates network fragmentation by returning 1 byte at a time.
type chunkedReader struct {
	r io.Reader
}

func (cr *chunkedReader) Read(p []byte) (n int, err error) {
	if len(p) == 0 {
		return 0, nil
	}
	return cr.r.Read(p[:1])
}

func TestPartialReadHandling(t *testing.T) {
	buf := &bytes.Buffer{}
	streamW := NewStreamReadWriter(nil, buf)

	fOut := NewFrame()
	fOut.SetMetadata("proto", "custom-v1")
	fOut.SetData([]byte("fragmented stream payload test"))

	err := streamW.Write(fOut)
	require.NoError(t, err)

	// Wrap buffer in chunkedReader (returns 1 byte per Read call)
	streamR := NewStreamReadWriter(&chunkedReader{r: buf}, nil)

	fIn := NewFrame()
	err = streamR.Read(fIn)
	require.NoError(t, err)

	assert.Equal(t, []byte("fragmented stream payload test"), fIn.Data())
	val, ok := fIn.Metadata("proto")
	assert.True(t, ok)
	assert.Equal(t, "custom-v1", val)
}

func TestHandshake(t *testing.T) {
	buf := &bytes.Buffer{}
	clientMeta := map[string]string{
		"client-id": "client-123",
		"auth":      "token-xyz",
	}

	err := WriteHandshake(buf, clientMeta)
	require.NoError(t, err)

	peerMeta, err := ReadHandshake(buf)
	require.NoError(t, err)

	assert.Equal(t, "client-123", peerMeta["client-id"])
	assert.Equal(t, "token-xyz", peerMeta["auth"])
}

func TestBinaryHeaderCodec(t *testing.T) {
	buf := &bytes.Buffer{}
	stream := NewStreamWithCodec(buf, &BinaryHeaderCodec{})

	fOut := NewFrame()
	fOut.SetMetadata("key1", "val1")
	fOut.SetMetadata("key2", "val2")
	fOut.SetData([]byte("binary codec payload"))

	err := stream.Write(fOut)
	require.NoError(t, err)

	fIn := NewFrame()
	err = stream.Read(fIn)
	require.NoError(t, err)

	assert.Equal(t, []byte("binary codec payload"), fIn.Data())
	v1, _ := fIn.Metadata("key1")
	v2, _ := fIn.Metadata("key2")
	assert.Equal(t, "val1", v1)
	assert.Equal(t, "val2", v2)
}

func BenchmarkFrameReadWriter(b *testing.B) {
	buf := &bytes.Buffer{}
	stream := NewStream(buf)

	fOut := NewFrame()
	fOut.SetMetadata("test", "benchmark")
	fOut.SetData([]byte("benchmark payload data"))

	fIn := NewFrame()

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		buf.Reset()
		err := stream.Write(fOut)
		if err != nil {
			b.Fatal(err)
		}

		fIn.Reset()
		err = stream.Read(fIn)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNoHeaderZeroAlloc(b *testing.B) {
	buf := &bytes.Buffer{}
	stream := NewStream(buf)

	fOut := NewFrame()
	fOut.SetData([]byte("raw frame zero alloc payload"))

	fIn := NewFrame()
	fIn.SetData(make([]byte, 0, 100))

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		buf.Reset()
		if err := stream.Write(fOut); err != nil {
			b.Fatal(err)
		}
		fIn.Reset()
		if err := stream.Read(fIn); err != nil {
			b.Fatal(err)
		}
	}
}



