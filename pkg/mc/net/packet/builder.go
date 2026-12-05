package packet

import (
	"github.com/KonjacBot/minego/v2/pkg/mc/wire"
)

// Builder collects encoded fields into one packet.
type Builder struct {
	w wire.Writer
}

// WriteField appends fields. A field that has the wire codec is written
// straight into the buffer, the common primitives without going through
// io.Writer; anything else uses its WriteTo.
func (p *Builder) WriteField(fields ...FieldEncoder) {
	size := 0
	for _, f := range fields {
		if e, ok := f.(wire.Encoder); ok {
			size += e.Len()
		}
	}
	if size > 0 && cap(p.w.B)-len(p.w.B) < size {
		grown := make([]byte, len(p.w.B), len(p.w.B)+size)
		copy(grown, p.w.B)
		p.w.B = grown
	}
	for _, f := range fields {
		switch v := f.(type) {
		case wire.Encoder:
			v.Encode(&p.w)
		case VarInt:
			p.w.VarInt(int32(v))
		case VarLong:
			p.w.VarLong(int64(v))
		case Boolean:
			p.w.Bool(bool(v))
		case Byte:
			p.w.Int8(int8(v))
		case UnsignedByte:
			p.w.Uint8(uint8(v))
		case Short:
			p.w.Int16(int16(v))
		case UnsignedShort:
			p.w.Uint16(uint16(v))
		case Int:
			p.w.Int32(int32(v))
		case Long:
			p.w.Int64(int64(v))
		case Float:
			p.w.Float32(float32(v))
		case Double:
			p.w.Float64(float64(v))
		case String:
			p.w.String(string(v))
		default:
			if _, err := f.WriteTo(&p.w); err != nil {
				panic(err)
			}
		}
	}
}

// Packet returns the collected bytes as a packet with the given id.
func (p *Builder) Packet(id int32) Packet {
	return Packet{ID: id, Data: p.w.B}
}
