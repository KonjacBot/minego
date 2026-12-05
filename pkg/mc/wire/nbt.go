package wire

import (
	"errors"
	"fmt"

	"github.com/KonjacBot/minego/v2/pkg/mc/nbt"
)

// NBT decodes one network-format NBT value (a root tag with no name) into v.
// A lone TAG_END is an empty value and leaves v alone, the same as the io
// based codec (packet.NBT) it replaces.
//
// The extent is found first with SkipNBT, so v only ever sees the bytes of its
// own value and a stream Reader ends up exactly after it. Then:
//   - a v with DecodeNBT (nbt.Decodable, chat.Message) reads through nbt.Reader
//     on the packet's own memory, with no copy and no reflection;
//   - *nbt.RawMessage keeps the bytes (one copy, into its existing capacity);
//   - anything else goes through the reflection decoder. disallowUnknown makes
//     that decoder reject fields v does not have (packet.NBTField's flag).
func (r *Reader) NBT(v any, disallowUnknown bool) {
	if r.err != nil {
		return
	}
	start := r.off
	r.SkipNBT()
	if r.err != nil {
		return
	}
	data := r.buf[start:r.off]
	if data[0] == nbt.TagEnd || v == nil {
		return
	}
	if err := decodeNBT(data[0], data[1:], v, disallowUnknown); err != nil {
		r.off = min(start, len(r.buf))
		r.Fail(fmt.Errorf("nbt: fail to decode tag %q: %w", "", err))
	}
}

func decodeNBT(tag byte, body []byte, v any, disallowUnknown bool) error {
	switch d := v.(type) {
	case *nbt.RawMessage:
		d.Type = tag
		d.Data = append(d.Data[:0], body...)
		return nil
	case nbt.Decodable:
		rd := nbt.NewReader(tag, body)
		if err := d.DecodeNBT(rd); err != nil {
			return err
		}
		return rd.Err()
	}
	m := nbt.RawMessage{Type: tag, Data: body}
	if disallowUnknown {
		return m.UnmarshalDisallowUnknownField(v)
	}
	err := m.Unmarshal(v)
	if errors.Is(err, nbt.ErrEND) {
		return nil
	}
	return err
}
