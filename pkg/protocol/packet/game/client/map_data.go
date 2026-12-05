package client

import (
	"io"

	"github.com/KonjacBot/minego/v2/pkg/mc/chat"
	pk "github.com/KonjacBot/minego/v2/pkg/mc/net/packet"
	"github.com/KonjacBot/minego/v2/pkg/mc/wire"
)

//codec:gen
type MapIcon struct {
	Type        int32 `mc:"VarInt"`
	X, Z        int8
	Direction   int8
	DisplayName pk.Option[chat.Message, *chat.Message]
}

type MapColorPatch struct {
	Columns uint8
	Rows    uint8
	X, Z    uint8
	Data    []pk.UnsignedByte
}

// Decode reads the patch: nothing but a zero column count when the update
// carries no colors.
func (c *MapColorPatch) Decode(r *wire.Reader) {
	c.Columns = r.Uint8()
	if c.Columns == 0 {
		return
	}
	c.Rows, c.X, c.Z = r.Uint8(), r.Uint8(), r.Uint8()
	n := r.Count(1)
	if n == 0 {
		c.Data = nil
		return
	}
	c.Data = make([]pk.UnsignedByte, n)
	for i, b := range r.Bytes(n) {
		c.Data[i] = pk.UnsignedByte(b)
	}
}

// Encode writes the patch.
func (c MapColorPatch) Encode(w *wire.Writer) {
	w.Uint8(c.Columns)
	if c.Columns == 0 {
		return
	}
	w.Uint8(c.Rows)
	w.Uint8(c.X)
	w.Uint8(c.Z)
	w.VarInt(int32(len(c.Data)))
	for _, b := range c.Data {
		w.Uint8(uint8(b))
	}
}

// Len is the encoded size.
func (c MapColorPatch) Len() int {
	if c.Columns == 0 {
		return 1
	}
	return 4 + wire.VarIntLen(int32(len(c.Data))) + len(c.Data)
}

// Skip advances over the patch.
func (*MapColorPatch) Skip(r *wire.Reader) {
	if r.Uint8() == 0 {
		return
	}
	r.Skip(3)
	r.SkipString()
}

func (c *MapColorPatch) ReadFrom(r io.Reader) (int64, error) { return wire.ReadFrom(r, c) }

func (c MapColorPatch) WriteTo(w io.Writer) (int64, error) { return wire.WriteTo(w, c) }

//codec:gen
type MapData struct {
	MapID  int32 `mc:"VarInt"`
	Scale  int8
	Locked bool
}
