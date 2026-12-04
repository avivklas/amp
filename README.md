# amp

[![Go Reference](https://pkg.go.dev/badge/github.com/avivklas/amp.svg)](https://pkg.go.dev/github.com/avivklas/amp)
[![CI](https://github.com/avivklas/amp/actions/workflows/ci.yml/badge.svg)](https://github.com/avivklas/amp/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/avivklas/amp)](https://goreportcard.com/report/github.com/avivklas/amp)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

`amp` is a lightweight Go library for **length-prefixed binary stream framing** and **PROXY-protocol-style connection metadata handshakes** over any `io.ReadWriter` (`net.Conn`, Unix domain sockets, pipes, or in-memory buffers).

Just as the PROXY protocol prepends logical connection context (client IP, virtual host, routing tags, auth metadata) to a raw TCP stream, `amp` lets you exchange structured string key-value headers and frame arbitrary binary payloads cleanly over byte streams.

## Features

- **Length-Prefixed Binary Framing**: Frame structured metadata headers alongside raw binary payloads over any `io.ReadWriter` or split `io.Reader` / `io.Writer`.
- **Fragmentation-Safe Reads**: Uses `io.ReadFull` internally to guarantee complete frame assembly across chunked or partial TCP reads.
- **Zero-Allocation Streaming Path**: Reusing a `Frame` with `Reset()` and a pre-allocated payload slice delivers `0 B/op` (`0 allocs/op`) for raw data frames, backed by power-of-two `sync.Pool` buffer reuse and in-place map `clear`.
- **Virtual Networking Handshakes**: Simple `WriteHandshake`, `ReadHandshake`, and bidirectional `Handshake` helpers for connection-level metadata exchange.
- **Pluggable Header Codecs**: Ships with `MsgPackHeaderCodec` (default) and `BinaryHeaderCodec` (compact little-endian binary key-value encoding), with `HeaderEncoderTo` support to avoid intermediate byte slice allocations when writing.

## Requirements

- Go **1.24** or later

## Installation

```bash
go get github.com/avivklas/amp
```

## Wire Format

Each frame written to a stream consists of four segments in little-endian byte order:

```text
+--------------------+--------------------+------------------+------------------+
| Header Len (u32LE) | Header Payload     | Data Len (u32LE) | Data Payload     |
| 4 bytes            | (Header Len bytes) | 4 bytes          | (Data Len bytes) |
+--------------------+--------------------+------------------+------------------+
```

- When a frame has no metadata (`len == 0`), `Header Len` is `0` and the codec is bypassed entirely (no header payload bytes are written or decoded).
- When a frame has an empty payload, `Data Len` is `0` and no data payload bytes are written.

### Header Codecs

| Codec | Format | Notes |
| --- | --- | --- |
| `MsgPackHeaderCodec` *(default)* | MessagePack map (`{"metadata": map[string]string}`) | Interoperable, compact, implements `HeaderEncoderTo` |
| `BinaryHeaderCodec` | `count` (`u16LE`) followed by `[keyLen (u16LE), key, valLen (u16LE), val]` pairs | Minimal overhead; keys and values up to 65,535 bytes (`uint16`) |

## Quick Start

### 1. Connection Handshake (PROXY-Style Metadata)

Prepend connection metadata immediately after establishing a connection, before handing the stream off to your application protocol:

```go
package main

import (
	"fmt"
	"net"

	"github.com/avivklas/amp"
)

func handleConnection(conn net.Conn) {
	defer conn.Close()

	meta, err := amp.ReadHandshake(conn)
	if err != nil {
		fmt.Printf("handshake failed: %v\n", err)
		return
	}

	fmt.Printf("client_ip=%s vhost=%s\n", meta["client_ip"], meta["vhost"])
}

func dialWithMetadata() error {
	conn, err := net.Dial("tcp", "127.0.0.1:8080")
	if err != nil {
		return err
	}
	defer conn.Close()

	return amp.WriteHandshake(conn, map[string]string{
		"client_ip": "203.0.113.195",
		"vhost":     "api.internal.network",
		"tenant":    "acme",
	})
}
```

For full-duplex connections (such as `net.Conn` or `net.Pipe`), use `amp.Handshake` to perform a bidirectional exchange:

```go
peerMeta, err := amp.Handshake(conn, map[string]string{
	"node_id": "edge-router-01",
	"region":  "us-east-1",
})
```

### 2. Custom Protocol Stream Framing

Send and receive frames carrying both metadata headers and binary payloads:

```go
package main

import (
	"bytes"
	"fmt"

	"github.com/avivklas/amp"
)

func main() {
	buf := &bytes.Buffer{}
	stream := amp.NewStream(buf)

	out := amp.NewFrame()
	out.SetMetadata("action", "ping")
	out.SetMetadata("trace_id", "req-abcdef123456")
	out.SetData([]byte(`{"status":"ok"}`))

	if err := stream.Write(out); err != nil {
		panic(err)
	}

	in := amp.NewFrame()
	if err := stream.Read(in); err != nil {
		panic(err)
	}

	action, _ := in.Metadata("action")
	traceID, _ := in.Metadata("trace_id")
	fmt.Printf("action=%s trace_id=%s payload=%s\n", action, traceID, string(in.Data()))
}
```

### 3. Zero-Allocation Frame Reuse

Pre-allocate the payload slice capacity and call `Reset()` between reads in hot loops:

```go
stream := amp.NewStream(conn)

frame := amp.NewFrame()
frame.SetData(make([]byte, 0, 4096)) // Pre-allocate reusable capacity

for {
	frame.Reset() // Clears metadata map in-place and reslices data to [:0]
	if err := stream.Read(frame); err != nil {
		break
	}
	// Process frame.Data() and frame.Metadata(...)
}
```

### 4. Using `BinaryHeaderCodec`

Swap the default MessagePack codec for `BinaryHeaderCodec` when both peers speak `amp`:

```go
stream := amp.NewStreamWithCodec(conn, &amp.BinaryHeaderCodec{})
```

## API Reference

### Streams & Interfaces

- `type Stream struct { FrameReader; FrameWriter }`
- `NewStream(rw io.ReadWriter) *Stream` — creates a stream using `MsgPackHeaderCodec`.
- `NewStreamReadWriter(r io.Reader, w io.Writer) *Stream` — creates a stream from separate reader and writer.
- `NewStreamWithCodec(rw io.ReadWriter, codec HeaderCodec) *Stream` — creates a stream with a custom `HeaderCodec`.
- `NewStreamWithCodecReadWriter(r io.Reader, w io.Writer, codec HeaderCodec) *Stream` — creates a stream from separate reader/writer and custom `HeaderCodec`.
- `StreamServer(rw io.ReadWriter) *Stream` — backward-compatibility alias for `NewStream`.
- `FrameReader` (`Read(*Frame) error`), `FrameWriter` (`Write(*Frame) error`), `FrameReadWriter`.

### Frames

- `NewFrame() *Frame`
- `(*Frame).Reset()`
- `(*Frame).Data() []byte` / `(*Frame).SetData(b []byte)`
- `(*Frame).Metadata(key string) (string, bool)` / `(*Frame).SetMetadata(key, value string)`
- `(*Frame).MetadataMap() map[string]string` / `(*Frame).SetMetadataMap(m map[string]string)`

### Handshakes

- `WriteHandshake(w io.Writer, meta map[string]string) error`
- `ReadHandshake(r io.Reader) (map[string]string, error)`
- `Handshake(rw io.ReadWriter, localMeta map[string]string) (peerMeta map[string]string, err error)`

### Codecs

- `HeaderCodec` (`Encode(*header) ([]byte, error)`, `Decode(*header, []byte) error`)
- `HeaderEncoderTo` (`EncodeTo(io.Writer, *header) error`)
- `MsgPackHeaderCodec`
- `BinaryHeaderCodec`

## Testing & Benchmarks

Run the unit tests with the race detector:

```bash
go test -v -race ./...
```

Run benchmarks:

```bash
go test -bench=. -benchmem ./...
```

Sample results on `linux/amd64` (Intel Xeon @ 2.30GHz):

```text
BenchmarkFrameReadWriter-2       787489   1461 ns/op   208 B/op   8 allocs/op
BenchmarkNoHeaderZeroAlloc-2   12651654     93.19 ns/op  0 B/op   0 allocs/op
BenchmarkBReuse-2              13876251     87.29 ns/op 24 B/op   1 allocs/op
```

## License

This project is licensed under the [MIT License](LICENSE).
