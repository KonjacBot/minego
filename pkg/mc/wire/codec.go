package wire

import (
	"bytes"
	"errors"
	"fmt"
	"io"
)

// DecodeError says which packet failed and where. Offset is where decoding
// stopped and Len the payload size.
type DecodeError struct {
	Packet string
	Offset int
	Len    int
	Err    error
}

func (e *DecodeError) Error() string {
	return fmt.Sprintf("decode %s at byte %d/%d: %v", e.Packet, e.Offset, e.Len, e.Err)
}

func (e *DecodeError) Unwrap() error { return e.Err }

// ErrTrailing is wrapped by the DecodeError Unmarshal returns when the value
// decoded cleanly but the payload has more bytes: a decoder that skips fields
// would otherwise drop the rest without a trace.
var ErrTrailing = errors.New("bytes left unread")

// Unmarshal decodes data into d and requires that it consumes all of it.
// packet names the value in errors (a packet id's String works).
func Unmarshal(packet fmt.Stringer, data []byte, d Decoder) error {
	var r Reader
	r.Reset(data)
	return Decode(packet, &r, d)
}

// Decode is Unmarshal on a Reader the caller owns (and Resets), for read loops
// that reuse one.
func Decode(packet fmt.Stringer, r *Reader, d Decoder) error {
	d.Decode(r)
	if err := r.Err(); err != nil {
		return &DecodeError{Packet: packet.String(), Offset: r.Offset(), Len: r.Size(), Err: err}
	}
	if left := r.Len(); left > 0 {
		return &DecodeError{Packet: packet.String(), Offset: r.Offset(), Len: r.Offset() + left, Err: fmt.Errorf("%d %w", left, ErrTrailing)}
	}
	return nil
}

// Marshal encodes e into a new slice sized by e.Len.
func Marshal(e Encoder) ([]byte, error) {
	w := Writer{B: make([]byte, 0, e.Len())}
	e.Encode(&w)
	return w.B, w.Err()
}

// ReadFrom is the io.ReaderFrom adapter generated types use: it decodes d
// from r and reports how many bytes it took. A *Reader is used directly; any
// other source is read exactly as far as d needs.
func ReadFrom(r io.Reader, d Decoder) (int64, error) {
	switch src := r.(type) {
	case *Reader:
		start := src.Offset()
		d.Decode(src)
		return int64(src.Offset() - start), src.Err()
	case *bytes.Reader:
		// Reading a bytes.Reader through a stream Reader works but costs a copy
		// per read; take what is left in one go and give back what was not used.
		rest := make([]byte, src.Len())
		_, _ = io.ReadFull(src, rest)
		var rd Reader
		rd.Reset(rest)
		d.Decode(&rd)
		if _, err := src.Seek(int64(rd.Offset()-len(rest)), io.SeekCurrent); err != nil {
			return 0, err
		}
		return int64(rd.Offset()), rd.Err()
	}
	rd := NewStreamReader(r)
	d.Decode(rd)
	return int64(rd.Offset()), rd.Err()
}

// WriteTo is the io.WriterTo adapter generated types use.
func WriteTo(w io.Writer, e Encoder) (int64, error) {
	if dst, ok := w.(*Writer); ok {
		start := len(dst.B)
		e.Encode(dst)
		return int64(len(dst.B) - start), dst.Err()
	}
	enc := Writer{B: make([]byte, 0, e.Len())}
	e.Encode(&enc)
	if err := enc.Err(); err != nil {
		return 0, err
	}
	n, err := w.Write(enc.B)
	return int64(n), err
}
