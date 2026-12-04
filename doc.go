// Package amp provides lightweight, length-prefixed binary stream framing and
// PROXY-protocol-style connection metadata handshakes for Go streams.
//
// Each [Frame] transmitted over a [Stream] carries an optional string key-value
// metadata header alongside an arbitrary binary payload, encoded on the wire as:
//
//	+--------------------+----------------+------------------+--------------+
//	| Header Len (u32LE) | Header Payload | Data Len (u32LE) | Data Payload |
//	+--------------------+----------------+------------------+--------------+
//
// Streams wrap any [io.ReadWriter] (or separate [io.Reader] and [io.Writer]) and
// use [io.ReadFull] to safely reassemble frames across fragmented network reads.
// Reusing a [Frame] via [Frame.Reset] with a pre-allocated payload slice avoids
// heap allocations during frame streaming.
//
// Two header codecs are provided out of the box: [MsgPackHeaderCodec] (the default)
// and [BinaryHeaderCodec] for compact little-endian key-value encoding.
package amp
