package wire

import (
	"encoding/binary"
	"io"
	"math"

	"github.com/google/uuid"
)

// Writer appends to a byte slice. The zero value is ready to use; give B
// capacity (NewWriter) when the size is known, which Encoder.Len provides.
type Writer struct {
	B   []byte
	err error
}

// NewWriter returns a Writer with room for n bytes.
func NewWriter(n int) *Writer { return &Writer{B: make([]byte, 0, n)} }

// Reset empties w and clears its error, keeping the buffer.
func (w *Writer) Reset() { w.B, w.err = w.B[:0], nil }

// Bytes returns what was written.
func (w *Writer) Bytes() []byte { return w.B }

// Len is how many bytes were written.
func (w *Writer) Len() int { return len(w.B) }

// Err returns the first failure (only values that can fail to encode, such
// as legacy codecs, set one).
func (w *Writer) Err() error { return w.err }

// Fail records err unless a failure was already recorded.
func (w *Writer) Fail(err error) {
	if w.err == nil {
		w.err = err
	}
}

// Bool writes one byte.
func (w *Writer) Bool(v bool) {
	if v {
		w.B = append(w.B, 1)
	} else {
		w.B = append(w.B, 0)
	}
}

// Int8 writes a signed byte.
func (w *Writer) Int8(v int8) { w.B = append(w.B, byte(v)) }

// Uint8 writes an unsigned byte.
func (w *Writer) Uint8(v uint8) { w.B = append(w.B, v) }

// Int16 writes a big-endian short.
func (w *Writer) Int16(v int16) { w.B = binary.BigEndian.AppendUint16(w.B, uint16(v)) }

// Uint16 writes a big-endian unsigned short.
func (w *Writer) Uint16(v uint16) { w.B = binary.BigEndian.AppendUint16(w.B, v) }

// Int32 writes a big-endian int.
func (w *Writer) Int32(v int32) { w.B = binary.BigEndian.AppendUint32(w.B, uint32(v)) }

// Int64 writes a big-endian long.
func (w *Writer) Int64(v int64) { w.B = binary.BigEndian.AppendUint64(w.B, uint64(v)) }

// Float32 writes a big-endian float.
func (w *Writer) Float32(v float32) { w.B = binary.BigEndian.AppendUint32(w.B, math.Float32bits(v)) }

// Float64 writes a big-endian double.
func (w *Writer) Float64(v float64) { w.B = binary.BigEndian.AppendUint64(w.B, math.Float64bits(v)) }

// UUID writes 16 bytes.
func (w *Writer) UUID(v uuid.UUID) { w.B = append(w.B, v[:]...) }

// VarInt writes a variable-length 32-bit integer.
func (w *Writer) VarInt(v int32) {
	u := uint32(v)
	for u >= 0x80 {
		w.B = append(w.B, byte(u)|0x80)
		u >>= 7
	}
	w.B = append(w.B, byte(u))
}

// VarLong writes a variable-length 64-bit integer.
func (w *Writer) VarLong(v int64) {
	u := uint64(v)
	for u >= 0x80 {
		w.B = append(w.B, byte(u)|0x80)
		u >>= 7
	}
	w.B = append(w.B, byte(u))
}

// Position writes a block position packed in a long.
func (w *Writer) Position(x, y, z int) {
	w.Int64(int64(uint64(x&0x3FFFFFF)<<38 | uint64(z&0x3FFFFFF)<<12 | uint64(y&0xFFF)))
}

// String writes a VarInt length and the bytes of s.
func (w *Writer) String(s string) {
	w.VarInt(int32(len(s)))
	w.B = append(w.B, s...)
}

// ByteArray writes a VarInt length and b.
func (w *Writer) ByteArray(b []byte) {
	w.VarInt(int32(len(b)))
	w.B = append(w.B, b...)
}

// Fixed writes exactly n bytes: b, cut or zero padded to that size.
func (w *Writer) Fixed(b []byte, n int) {
	b = b[:min(len(b), n)]
	w.B = append(w.B, b...)
	for range n - len(b) {
		w.B = append(w.B, 0)
	}
}

// Raw writes b as is.
func (w *Writer) Raw(b []byte) { w.B = append(w.B, b...) }

// Write implements io.Writer so encoders written against io.Writer (the
// hand-written types that only have the io codec) can run on a Writer.
func (w *Writer) Write(p []byte) (int, error) {
	w.B = append(w.B, p...)
	return len(p), nil
}

// WriteByte implements io.ByteWriter.
func (w *Writer) WriteByte(b byte) error {
	w.B = append(w.B, b)
	return nil
}

// WriteString implements io.StringWriter.
func (w *Writer) WriteString(s string) (int, error) {
	w.B = append(w.B, s...)
	return len(s), nil
}

// Legacy encodes a value that only has the io.Writer based codec.
func (w *Writer) Legacy(f io.WriterTo) {
	if w.err != nil {
		return
	}
	if _, err := f.WriteTo(w); err != nil {
		w.Fail(err)
	}
}

// VarIntLen is the encoded size of a VarInt.
func VarIntLen(v int32) int {
	u := uint32(v)
	switch {
	case u < 1<<7:
		return 1
	case u < 1<<14:
		return 2
	case u < 1<<21:
		return 3
	case u < 1<<28:
		return 4
	}
	return 5
}

// VarLongLen is the encoded size of a VarLong.
func VarLongLen(v int64) int {
	u := uint64(v)
	n := 1
	for u >= 0x80 {
		u >>= 7
		n++
	}
	return n
}

// StringLen is the encoded size of a string.
func StringLen(s string) int { return VarIntLen(int32(len(s))) + len(s) }

// ByteArrayLen is the encoded size of a byte array.
func ByteArrayLen(b []byte) int { return VarIntLen(int32(len(b))) + len(b) }

// LegacyLen measures a value that only has the io.Writer based codec by
// encoding it into a counter.
func LegacyLen(f io.WriterTo) int {
	var c counter
	_, _ = f.WriteTo(&c)
	return int(c)
}

type counter int

func (c *counter) Write(p []byte) (int, error) { *c += counter(len(p)); return len(p), nil }
