// Package wire reads and writes the Minecraft protocol straight on byte
// slices. A Reader walks a []byte and a Writer appends to one: no io.Reader
// in the hot path, no reflection, and no allocation except for the values a
// decoder keeps (strings, slices).
//
// Both are sticky-error: the first failure is kept, later calls return zero
// values, and the caller checks Err once at the end. Generated packet codecs
// (tools/codecgen) rely on that to stay straight-line code.
package wire

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"

	"github.com/google/uuid"
)

// MaxDataLength is the protocol's cap on one packet's payload; no length
// prefix may ask for more than this.
const MaxDataLength = 0x200000

// MaxVarIntLen and MaxVarLongLen are the longest encodings of a VarInt and a
// VarLong.
const (
	MaxVarIntLen  = 5
	MaxVarLongLen = 10
)

// Decoder is a value that reads itself from a Reader. Decode never panics on
// malformed input; it leaves the failure in r.Err().
type Decoder interface {
	Decode(r *Reader)
}

// Encoder is a value that writes itself to a Writer. Len is the exact encoded
// size, so a caller can allocate the whole packet once.
type Encoder interface {
	Encode(w *Writer)
	Len() int
}

// Reader decodes from a byte slice. The zero value reads nothing.
type Reader struct {
	buf []byte
	off int
	err error
	// src is set for a stream Reader (NewStreamReader): buf then holds what was
	// pulled from src so far, and bytes are pulled on demand, never more than
	// asked for, so the source ends up exactly where decoding stopped.
	src io.Reader
	// size is the buffer length at the moment of failure (Fail cuts buf).
	size int
}

// NewReader returns a Reader over b. It aliases b; see Bytes for the
// consequences.
func NewReader(b []byte) *Reader { return &Reader{buf: b} }

// NewStreamReader returns a Reader that pulls from src as needed. It exists
// for the io.Reader based API; decoders read the same either way.
func NewStreamReader(src io.Reader) *Reader { return &Reader{src: src} }

// Reset points r at b and clears the error, so one Reader serves many packets.
func (r *Reader) Reset(b []byte) {
	r.buf, r.off, r.err, r.src = b, 0, nil, nil
}

// Err returns the first failure.
func (r *Reader) Err() error { return r.err }

// Offset is how many bytes were consumed. After a failure it is where the
// failing read started.
func (r *Reader) Offset() int { return r.off }

// Size is the length of the data r was given (what was pulled so far, for a
// stream Reader), also after a failure.
func (r *Reader) Size() int {
	if r.err != nil {
		return r.size
	}
	return len(r.buf)
}

// Len is how many bytes are buffered and unread. For a stream Reader that is
// only what was pulled but not yet used (see Streaming).
func (r *Reader) Len() int { return len(r.buf) - r.off }

// Streaming reports whether r pulls from an io.Reader, in which case Len
// says nothing about how much data is left.
func (r *Reader) Streaming() bool { return r.src != nil }

// Fail records err unless a failure was already recorded.
func (r *Reader) Fail(err error) {
	if r.err != nil || err == nil {
		return
	}
	r.err = err
	r.size = len(r.buf)
	// Cut the buffer so every later read takes the slow path and sees the error.
	r.buf = r.buf[:r.off:r.off]
	r.src = nil
}

// Replace swaps the recorded failure for err, which should wrap it: decoders
// use it to add context (which component of which item) to what a nested
// read reported.
func (r *Reader) Replace(err error) {
	if r.err != nil && err != nil {
		r.err = err
	}
}

// Failf is Fail with a formatted message.
func (r *Reader) Failf(format string, args ...any) {
	if r.err == nil {
		r.Fail(fmt.Errorf(format, args...))
	}
}

// zeros backs the zero values returned after a failure.
var zeros [16]byte

// take consumes n bytes. After a failure it returns zero bytes (n <= 16) or
// nil, never panics.
func (r *Reader) take(n int) []byte {
	if uint(n) <= uint(len(r.buf)-r.off) {
		b := r.buf[r.off : r.off+n : r.off+n]
		r.off += n
		return b
	}
	return r.takeSlow(n)
}

func (r *Reader) takeSlow(n int) []byte {
	if r.err == nil {
		switch {
		case n < 0:
			r.Failf("negative length %d", n)
		case r.src != nil && n <= MaxDataLength:
			have := len(r.buf) - r.off
			// Grow by exactly what is missing so the source is not over-read.
			start := len(r.buf)
			if cap(r.buf)-start < n-have {
				grown := make([]byte, start, start+max(n-have, 64))
				copy(grown, r.buf)
				r.buf = grown
			}
			r.buf = r.buf[:start+n-have]
			if m, err := io.ReadFull(r.src, r.buf[start:]); err != nil {
				r.buf = r.buf[:start+m]
				if have+m > 0 && errors.Is(err, io.EOF) {
					err = io.ErrUnexpectedEOF
				}
				r.Fail(err)
			} else {
				b := r.buf[r.off : r.off+n : r.off+n]
				r.off += n
				return b
			}
		default:
			// Like io.ReadFull: EOF when nothing was there, unexpected EOF when
			// the value was cut in the middle. Callers (and tests) tell them apart.
			if len(r.buf) == r.off {
				r.Fail(io.EOF)
			} else {
				r.Fail(io.ErrUnexpectedEOF)
			}
		}
	}
	if n >= 0 && n <= len(zeros) {
		return zeros[:n]
	}
	return nil
}

// Bool reads one byte as a boolean.
func (r *Reader) Bool() bool { return r.take(1)[0] != 0 }

// Int8 reads a signed byte.
func (r *Reader) Int8() int8 { return int8(r.take(1)[0]) }

// Uint8 reads an unsigned byte.
func (r *Reader) Uint8() uint8 { return r.take(1)[0] }

// Int16 reads a big-endian signed short.
func (r *Reader) Int16() int16 { return int16(binary.BigEndian.Uint16(r.take(2))) }

// Uint16 reads a big-endian unsigned short.
func (r *Reader) Uint16() uint16 { return binary.BigEndian.Uint16(r.take(2)) }

// Int32 reads a big-endian int.
func (r *Reader) Int32() int32 { return int32(binary.BigEndian.Uint32(r.take(4))) }

// Int64 reads a big-endian long.
func (r *Reader) Int64() int64 { return int64(binary.BigEndian.Uint64(r.take(8))) }

// Float32 reads a big-endian float.
func (r *Reader) Float32() float32 { return math.Float32frombits(binary.BigEndian.Uint32(r.take(4))) }

// Float64 reads a big-endian double.
func (r *Reader) Float64() float64 { return math.Float64frombits(binary.BigEndian.Uint64(r.take(8))) }

// UUID reads 16 bytes.
func (r *Reader) UUID() (id uuid.UUID) {
	copy(id[:], r.take(16))
	return id
}

// VarInt reads a variable-length 32-bit integer.
func (r *Reader) VarInt() int32 {
	// Fast path: the whole encoding is buffered, no per-byte bounds work.
	if r.off < len(r.buf) {
		if b := r.buf[r.off]; b < 0x80 {
			r.off++
			return int32(b)
		}
	}
	var v uint32
	for i := range MaxVarIntLen {
		b := r.take(1)[0]
		v |= uint32(b&0x7f) << (7 * i)
		if b&0x80 == 0 {
			return int32(v)
		}
		if r.err != nil {
			return 0
		}
	}
	r.Fail(errVarIntTooBig)
	return 0
}

// VarLong reads a variable-length 64-bit integer.
func (r *Reader) VarLong() int64 {
	var v uint64
	for i := range MaxVarLongLen {
		b := r.take(1)[0]
		v |= uint64(b&0x7f) << (7 * i)
		if b&0x80 == 0 {
			return int64(v)
		}
		if r.err != nil {
			return 0
		}
	}
	r.Fail(errVarLongTooBig)
	return 0
}

var (
	errVarIntTooBig  = errors.New("VarInt is too big")
	errVarLongTooBig = errors.New("VarLong is too big")
)

// Position reads a block position packed in a long (x 26 bits, z 26 bits,
// y 12 bits, all signed).
func (r *Reader) Position() (x, y, z int) {
	v := r.Int64()
	return int(v >> 38), int(v << 52 >> 52), int(v << 26 >> 38)
}

// Count reads a VarInt element count and checks it before anything is
// allocated for it: it must not be negative, must not exceed the protocol
// limit, and, when the data is in memory, the elements (each taking at least
// minElem bytes) must fit in what is left. Without the last check a 5-byte
// prefix could make a decoder allocate megabytes for a packet that cannot hold
// the data. It returns 0 after a failure.
func (r *Reader) Count(minElem int) int {
	n := r.VarInt()
	if r.err != nil {
		return 0
	}
	if n < 0 {
		r.Failf("length %d is negative", n)
		return 0
	}
	if n > MaxDataLength {
		r.Failf("length %d exceeds the protocol limit %d", n, MaxDataLength)
		return 0
	}
	if r.src == nil && int64(n)*int64(minElem) > int64(len(r.buf)-r.off) {
		r.Failf("length %d needs more than the %d bytes left", n, len(r.buf)-r.off)
		return 0
	}
	return int(n)
}

// Str reads a VarInt length followed by that many bytes as a string.
func (r *Reader) Str() string {
	n := r.Count(1)
	if n == 0 {
		return ""
	}
	return string(r.take(n))
}

// Bytes returns the next n bytes without copying. The slice aliases the
// buffer r reads from, so it is only valid while that buffer is: the read loop
// reuses a packet's buffer for the next packet. Use ByteArray or CopyBytes to
// keep data.
func (r *Reader) Bytes(n int) []byte {
	b := r.take(n)
	if len(b) != n {
		return nil
	}
	return b
}

// CopyBytes returns a copy of the next n bytes.
func (r *Reader) CopyBytes(n int) []byte {
	b := r.Bytes(n)
	if len(b) == 0 {
		return nil
	}
	return append(make([]byte, 0, n), b...)
}

// ByteArray reads a VarInt length followed by that many bytes, copied.
func (r *Reader) ByteArray() []byte {
	n := r.Count(1)
	if n == 0 {
		return nil
	}
	return r.CopyBytes(n)
}

// Rest returns a copy of everything that is left.
func (r *Reader) Rest() []byte {
	if r.src != nil && r.err == nil {
		rest, err := io.ReadAll(r.src)
		r.buf = append(r.buf, rest...)
		if err != nil {
			r.Fail(err)
			return nil
		}
	}
	return r.CopyBytes(len(r.buf) - r.off)
}

// Since returns the bytes consumed since offset start without copying. It is
// how a relay keeps the exact bytes of a field after Skip found where it ends;
// the slice aliases the buffer (see Bytes).
func (r *Reader) Since(start int) []byte {
	if r.err != nil || start < 0 || start > r.off {
		return nil
	}
	return r.buf[start:r.off:r.off]
}

// Skip advances over n bytes.
func (r *Reader) Skip(n int) { r.take(n) }

// SkipVarInt advances over one VarInt.
func (r *Reader) SkipVarInt() {
	for range MaxVarIntLen {
		if r.take(1)[0]&0x80 == 0 || r.err != nil {
			return
		}
	}
	r.Fail(errVarIntTooBig)
}

// SkipVarLong advances over one VarLong.
func (r *Reader) SkipVarLong() {
	for range MaxVarLongLen {
		if r.take(1)[0]&0x80 == 0 || r.err != nil {
			return
		}
	}
	r.Fail(errVarLongTooBig)
}

// SkipString advances over a length-prefixed string or byte array.
func (r *Reader) SkipString() { r.Skip(r.Count(1)) }

// SkipNBT advances over one NBT value in the network format (a root tag with
// no name; a lone TAG_End is an empty value), walking only the tag structure.
func (r *Reader) SkipNBT() {
	t := r.Uint8()
	if t == 0 || r.err != nil {
		return
	}
	r.skipNBT(t, 0)
}

const maxNBTDepth = 512

func (r *Reader) skipNBT(t byte, depth int) {
	if depth > maxNBTDepth {
		r.Failf("NBT nested deeper than %d", maxNBTDepth)
		return
	}
	switch t {
	case 1:
		r.Skip(1)
	case 2:
		r.Skip(2)
	case 3, 5:
		r.Skip(4)
	case 4, 6:
		r.Skip(8)
	case 7: // byte array
		r.Skip(r.nbtLen())
	case 8: // string
		r.Skip(int(r.Uint16()))
	case 9: // list
		elem := r.Uint8()
		n := r.nbtLen()
		if n > 0 && elem == 0 {
			r.Failf("NBT list of %d TAG_End", n)
			return
		}
		switch elem {
		case 1:
			r.Skip(n)
		case 2:
			r.Skip(n * 2)
		case 3, 5:
			r.Skip(n * 4)
		case 4, 6:
			r.Skip(n * 8)
		default:
			for range n {
				if r.err != nil {
					return
				}
				r.skipNBT(elem, depth+1)
			}
		}
	case 10: // compound
		for r.err == nil {
			tt := r.Uint8()
			if tt == 0 {
				return
			}
			r.Skip(int(r.Uint16())) // name
			r.skipNBT(tt, depth+1)
		}
	case 11:
		r.Skip(r.nbtLen() * 4)
	case 12:
		r.Skip(r.nbtLen() * 8)
	default:
		r.Failf("unknown NBT tag type %d", t)
	}
}

// nbtLen reads an int32 element count and rejects negative or absurd values
// (every element takes at least one byte, so it cannot exceed what is left).
func (r *Reader) nbtLen() int {
	n := r.Int32()
	if r.err != nil {
		return 0
	}
	if n < 0 || (r.src == nil && int(n) > len(r.buf)-r.off) {
		r.Failf("NBT length %d out of range", n)
		return 0
	}
	return int(n)
}

// Read implements io.Reader so decoders written against io.Reader (the
// hand-written types that only have the io codec) can run on a Reader.
func (r *Reader) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	if r.off >= len(r.buf) {
		if r.err != nil {
			return 0, r.err
		}
		if r.src == nil {
			return 0, io.EOF
		}
		n, err := r.src.Read(p)
		r.buf = append(r.buf, p[:n]...)
		r.off += n
		return n, err
	}
	n := copy(p, r.buf[r.off:])
	r.off += n
	return n, nil
}

// ReadByte implements io.ByteReader, which VarInt.ReadFrom looks for.
func (r *Reader) ReadByte() (byte, error) {
	if r.off < len(r.buf) {
		b := r.buf[r.off]
		r.off++
		return b, nil
	}
	if r.err != nil {
		return 0, r.err
	}
	if r.src == nil {
		return 0, io.EOF
	}
	b := r.take(1)[0]
	return b, r.err
}

// Legacy decodes a value that only has the io.Reader based codec.
func (r *Reader) Legacy(f io.ReaderFrom) {
	if r.err != nil {
		return
	}
	start := r.off
	if _, err := f.ReadFrom(r); err != nil {
		r.off = min(start, len(r.buf))
		r.Fail(err)
	}
}
