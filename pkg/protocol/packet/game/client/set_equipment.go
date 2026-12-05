package client

import (
	"io"

	"github.com/KonjacBot/minego/v2/pkg/mc/wire"

	"github.com/KonjacBot/minego/v2/pkg/protocol/slot"
)

type EquipmentData struct {
	Slot int8
	Item slot.Slot
}

type Equipment []EquipmentData

// Encode writes the entries; every one but the last has the high bit of its
// slot byte set to say another follows.
func (e Equipment) Encode(w *wire.Writer) {
	for i, equipment := range e {
		b := equipment.Slot
		if i != len(e)-1 {
			b |= -128
		}
		w.Int8(b)
		equipment.Item.Encode(w)
	}
}

// Len is the encoded size.
func (e Equipment) Len() int {
	n := 0
	for _, equipment := range e {
		n += 1 + equipment.Item.Len()
	}
	return n
}

// Decode reads entries until one without the continuation bit.
func (e *Equipment) Decode(r *wire.Reader) {
	for {
		b := r.Int8()
		var equipment EquipmentData
		equipment.Slot = b & 127
		equipment.Item.Decode(r)
		if r.Err() != nil {
			return
		}
		*e = append(*e, equipment)
		if b&-128 == 0 {
			return
		}
	}
}

// Skip advances over the entries.
func (*Equipment) Skip(r *wire.Reader) {
	for {
		b := r.Int8()
		(*slot.Slot)(nil).Skip(r)
		if r.Err() != nil || b&-128 == 0 {
			return
		}
	}
}

func (e *Equipment) ReadFrom(r io.Reader) (int64, error) { return wire.ReadFrom(r, e) }

func (e Equipment) WriteTo(w io.Writer) (int64, error) { return wire.WriteTo(w, e) }

//codec:gen
type SetEquipment struct {
	EntityID  int32 `mc:"VarInt"`
	Equipment Equipment
}
