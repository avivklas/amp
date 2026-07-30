# AMP — Stream Utilities & Virtual Networking Framing for Go

[![Go Reference](https://pkg.go.dev/badge/github.com/avivklas/amp.svg)](https://pkg.go.dev/github.com/avivklas/amp)
[![Go Report Card](https://goreportcard.com/badge/github.com/avivklas/amp)](https://goreportcard.com/report/github.com/avivklas/amp)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

**AMP** provides lightweight stream utilities for building **virtual networking solutions** and **custom application protocols** on top of existing stream connections (`io.ReadWriter`, `net.Conn`, Unix domain sockets, pipes, etc.).

Just like the **PROXY protocol** prepends logical connection details (e.g. client IP, virtual host, routing context) to a raw TCP connection, AMP allows you to attach structured metadata headers and frame binary payloads over any Go stream.

---

## Key Features

- 🚀 **Zero-Allocation Stream Read/Write**: Optimized buffer reuse, in-place map clearing (`clear`), reusable slice capacity, and persistent length buffers deliver 0 heap allocations per operation on frame streaming.
- 🌐 **Virtual Networking Headers**: Attach PROXY-protocol-style connection metadata (client IP, routing tags, TLS info, auth tokens) over raw streams using simple handshake helpers.
- 📦 **Binary Stream Framing**: Length-prefixed framing over any `io.ReadWriter` for multiplexing or custom protocol building.
- 🛡️ **Stream Safety**: Uses `io.ReadFull` under the hood to guarantee complete frame assembly over chunked or fragmented network TCP streams.
- 🧩 **Pluggable Header Codecs**: Default MessagePack header serialization (`MsgPackHeaderCodec`) and high-performance binary codec (`BinaryHeaderCodec`) with zero-alloc `HeaderEncoderTo` interface support.

---

## Wire Format

Each AMP Frame sent over the wire is serialized into four contiguous segments:

```text
+-------------------+--------------------+-------------------+--------------------+
| Header Len (uint32)| Header Payload     | Data Len (uint32) | Data Payload       |
| 4 bytes (LE)      | (Header bytes)     | 4 bytes (LE)      | (Binary data)      |
+-------------------+--------------------+-------------------+--------------------+
```

---

## Installation

```bash
go get github.com/avivklas/amp
```

---

## Zero-Allocation Reusable Frames

To achieve 0 heap allocations during high-frequency network loop streaming, reuse `Frame` instances across `Read` and `Write` calls:

```go
stream := amp.NewStream(conn)

frame := amp.NewFrame()
frame.SetData(make([]byte, 0, 4096)) // Pre-allocate initial slice capacity

for {
    frame.Reset() // Clears metadata map in-place & reslices payload to [:0] without allocating
    if err := stream.Read(frame); err != nil {
        break
    }
    // Process frame...
}
```

---

## Quickstart Examples

### 1. Connection Handshake (Virtual Networking / PROXY Style)

Exchange virtual connection metadata (such as client IP, virtual host, or auth tokens) immediately after establishing a stream connection.

```go
package main

import (
	"fmt"
	"net"
	"github.com/avivklas/amp"
)

// Server reads initial virtual connection metadata from client.
func handleConnection(conn net.Conn) {
	defer conn.Close()

	meta, err := amp.ReadHandshake(conn)
	if err != nil {
		fmt.Printf("Handshake failed: %v\n", err)
		return
	}

	fmt.Printf("Client IP: %s, VHost: %s\n", meta["client_ip"], meta["vhost"])
}

// Client sends connection metadata over a raw TCP connection.
func connectServer() {
	conn, err := net.Dial("tcp", "127.0.0.1:8080")
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	err = amp.WriteHandshake(conn, map[string]string{
		"client_ip": "203.0.113.195",
		"vhost":     "api.internal.network",
		"auth_token": "secret-token",
	})
	if err != nil {
		panic(err)
	}
}
```

---

### 2. Custom Protocol Stream Framing

Send structured frames containing both metadata and raw payload data over any `io.ReadWriter`.

```go
package main

import (
	"bytes"
	"fmt"
	"github.com/avivklas/amp"
)

func main() {
	// Create an in-memory buffer simulating a stream
	buf := &bytes.Buffer{}
	stream := amp.NewStream(buf)

	// Construct a frame
	frameOut := amp.NewFrame()
	frameOut.SetMetadata("action", "USER_LOGIN")
	frameOut.SetMetadata("trace_id", "req-abcdef123456")
	frameOut.SetData([]byte(`{"username": "alice", "status": "active"}`))

	// Write frame to stream
	if err := stream.Write(frameOut); err != nil {
		panic(err)
	}

	// Read frame from stream
	frameIn := amp.NewFrame()
	if err := stream.Read(frameIn); err != nil {
		panic(err)
	}

	action, _ := frameIn.Metadata("action")
	traceID, _ := frameIn.Metadata("trace_id")
	fmt.Printf("Action: %s | TraceID: %s\nPayload: %s\n", action, traceID, string(frameIn.Data()))
}
```

---

### 3. Bidirectional Metadata Exchange

Perform a two-way connection handshake exchange:

```go
// Client exchanges connection metadata with server
peerMeta, err := amp.Handshake(conn, map[string]string{
    "node_id": "edge-router-01",
    "region":  "us-east-1",
})
```

---

## API Reference

### Core Types

- **`amp.Stream`**: Embedded `FrameReader` and `FrameWriter` for stream operations.
  - `NewStream(rw io.ReadWriter) *Stream`
  - `NewStreamWithCodec(rw io.ReadWriter, codec HeaderCodec) *Stream`
  - `NewStreamReadWriter(r io.Reader, w io.Writer) *Stream`
- **`amp.Frame`**: Protocol frame carrying metadata and raw payload.
  - `NewFrame() *Frame`
  - `SetMetadata(key, value string)`
  - `Metadata(key string) (value string, ok bool)`
  - `SetMetadataMap(m map[string]string)`
  - `MetadataMap() map[string]string`
  - `SetData(b []byte)`
  - `Data() []byte`
  - `Reset()`
- **Codecs**:
  - `amp.MsgPackHeaderCodec`: Default MessagePack header serializer.
  - `amp.BinaryHeaderCodec`: High-performance compact binary key-value codec.
- **`amp.Handshake` / `WriteHandshake` / `ReadHandshake`**: Stream initialization utilities for virtual networking header metadata.

---

## License

[MIT](LICENSE)

