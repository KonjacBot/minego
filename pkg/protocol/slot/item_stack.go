package slot

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"

	"github.com/KonjacBot/minego/v2/pkg/mc/level/item"
	"github.com/KonjacBot/minego/v2/pkg/mc/wire"
)

type Slot struct {
	Count           int32
	ItemID          item.ID
	AddComponent    map[int32]Component
	RemoveComponent []int32
}

func (s Slot) Clone() Slot {
	cloned := s
	if s.AddComponent != nil {
		cloned.AddComponent = make(map[int32]Component, len(s.AddComponent))
		for id, component := range s.AddComponent {
			cloned.AddComponent[id] = component
		}
	}
	cloned.RemoveComponent = append([]int32(nil), s.RemoveComponent...)
	return cloned
}

func (s Slot) String() string {
	baseItem := fmt.Sprintf("{%d: %d} ", s.ItemID, s.Count)
	if s.AddComponent != nil {
		var comStrings []string
		for i, component := range s.AddComponent {
			comStrings = append(comStrings, fmt.Sprintf("%d: %#v", i, component))
		}

		baseItem += " [" + strings.Join(comStrings, ", ") + "] "
	}
	if s.RemoveComponent != nil {
		var comStrings []string
		for _, component := range s.RemoveComponent {
			comStrings = append(comStrings, fmt.Sprintf("%d", component))
		}

		baseItem += " (" + strings.Join(comStrings, ", ") + ") "
	}

	return baseItem
}

// Decode reads a slot: a count, and only when the count is positive the item
// and its component changes.
func (s *Slot) Decode(r *wire.Reader) {
	*s = Slot{}
	s.Count = r.VarInt()
	if r.Err() != nil {
		return
	}
	if s.Count < 0 {
		r.Fail(errors.New("slot count less than zero"))
		return
	}
	if s.Count == 0 {
		return
	}
	s.ItemID = item.ID(r.VarInt())
	addLens := r.VarInt()
	removeLens := r.VarInt()
	if r.Err() != nil {
		return
	}
	if addLens < 0 || removeLens < 0 {
		r.Fail(errors.New("slot component count less than zero"))
		return
	}
	if addLens > maxSlotComponents || removeLens > maxSlotComponents {
		r.Fail(errors.New("slot component count greater than 32767"))
		return
	}
	if addLens > 0 {
		s.AddComponent = make(map[int32]Component, addLens)
	}
	for i := int32(0); i < addLens; i++ {
		id := r.VarInt()
		if r.Err() != nil {
			return
		}
		c := ComponentFromID(int(id))
		if c == nil {
			r.Failf("unknown slot component id %d", id)
			return
		}
		if d, ok := c.(wire.Decoder); ok {
			d.Decode(r)
		} else {
			r.Legacy(c)
		}
		if err := r.Err(); err != nil {
			previous := make([]int, 0, len(s.AddComponent))
			for previousID := range s.AddComponent {
				previous = append(previous, int(previousID))
			}
			sort.Ints(previous)
			s.failComponent(r, i, addLens, id, c, previous, err)
			return
		}
		s.AddComponent[id] = c
	}
	if removeLens > 0 {
		s.RemoveComponent = make([]int32, removeLens)
		for i := range s.RemoveComponent {
			s.RemoveComponent[i] = r.VarInt()
		}
	}
}

const maxSlotComponents = 32767

// failComponent replaces the reader's error with one that says which
// component of which item broke. The reader keeps the first error, so the
// message is built on a fresh failure state.
func (s *Slot) failComponent(r *wire.Reader, i, total, id int32, c Component, previous []int, err error) {
	r.Replace(fmt.Errorf("read slot item %d component %d/%d: %d (%s), after %v: %w", s.ItemID, i+1, total, id, c.ID(), previous, err))
}

// Encode writes the slot. Components go out in id order so the bytes do not
// depend on map iteration.
func (s Slot) Encode(w *wire.Writer) {
	if s.Count < 0 {
		w.Fail(errors.New("slot count less than zero"))
		return
	}
	w.VarInt(s.Count)
	if s.Count == 0 {
		return
	}
	w.VarInt(int32(s.ItemID))
	w.VarInt(int32(len(s.AddComponent)))
	w.VarInt(int32(len(s.RemoveComponent)))
	var buf [8]int32
	ids := buf[:0]
	for id := range s.AddComponent {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		c := s.AddComponent[id]
		if c == nil {
			w.Fail(fmt.Errorf("slot component %d is nil", id))
			return
		}
		w.VarInt(id)
		if e, ok := c.(wire.Encoder); ok {
			e.Encode(w)
		} else {
			w.Legacy(c)
		}
	}
	for _, id := range s.RemoveComponent {
		w.VarInt(id)
	}
}

// Len is the encoded size.
func (s Slot) Len() int {
	n := wire.VarIntLen(s.Count)
	if s.Count <= 0 {
		return n
	}
	n += wire.VarIntLen(int32(s.ItemID)) + wire.VarIntLen(int32(len(s.AddComponent))) + wire.VarIntLen(int32(len(s.RemoveComponent)))
	for id, c := range s.AddComponent {
		n += wire.VarIntLen(id)
		if e, ok := c.(wire.Encoder); ok {
			n += e.Len()
		} else if c != nil {
			n += wire.LegacyLen(c)
		}
	}
	for _, id := range s.RemoveComponent {
		n += wire.VarIntLen(id)
	}
	return n
}

// Skip advances r over one slot without building its components: this is how
// a relay finds where a slot ends.
func (*Slot) Skip(r *wire.Reader) {
	count := r.VarInt()
	if r.Err() != nil || count <= 0 {
		if count < 0 {
			r.Fail(errors.New("slot count less than zero"))
		}
		return
	}
	r.SkipVarInt()
	addLens, removeLens := r.VarInt(), r.VarInt()
	if r.Err() != nil {
		return
	}
	if addLens < 0 || removeLens < 0 || addLens > maxSlotComponents || removeLens > maxSlotComponents {
		r.Fail(errors.New("slot component count out of range"))
		return
	}
	for range addLens {
		id := int(r.VarInt())
		if r.Err() != nil {
			return
		}
		if id >= 0 && id < len(skippers) && skippers[id] != nil {
			skippers[id].Skip(r)
			continue
		}
		c := ComponentFromID(id)
		if c == nil {
			r.Failf("unknown slot component id %d", id)
			return
		}
		if d, ok := c.(wire.Decoder); ok {
			d.Decode(r)
		} else {
			r.Legacy(c)
		}
	}
	for range removeLens {
		r.SkipVarInt()
	}
}

// ReadFrom implements io.ReaderFrom on top of Decode.
func (s *Slot) ReadFrom(r io.Reader) (int64, error) { return wire.ReadFrom(r, s) }

// WriteTo implements io.WriterTo on top of Encode.
func (s Slot) WriteTo(w io.Writer) (int64, error) { return wire.WriteTo(w, s) }
