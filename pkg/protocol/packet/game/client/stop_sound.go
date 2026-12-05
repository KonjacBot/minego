package client

import (
	"io"

	"github.com/KonjacBot/minego/v3/pkg/mc/wire"
)

// StopSound's fields depend on bits of Flags (1: a source, 2: a sound), which
// the //opt: directives cannot express, so its codec is written by hand.
type StopSound struct {
	Flags  int8
	Source int32  `mc:"VarInt"`
	Sound  string `mc:"Identifier"`
}

func (s *StopSound) Decode(r *wire.Reader) {
	s.Flags = r.Int8()
	if s.Flags&0x01 != 0 {
		s.Source = r.VarInt()
	}
	if s.Flags&0x02 != 0 {
		s.Sound = r.Str()
	}
}

func (s StopSound) Encode(w *wire.Writer) {
	w.Int8(s.Flags)
	if s.Flags&0x01 != 0 {
		w.VarInt(s.Source)
	}
	if s.Flags&0x02 != 0 {
		w.String(s.Sound)
	}
}

func (s StopSound) Len() int {
	n := 1
	if s.Flags&0x01 != 0 {
		n += wire.VarIntLen(s.Source)
	}
	if s.Flags&0x02 != 0 {
		n += wire.StringLen(s.Sound)
	}
	return n
}

func (*StopSound) Skip(r *wire.Reader) {
	flags := r.Int8()
	if flags&0x01 != 0 {
		r.SkipVarInt()
	}
	if flags&0x02 != 0 {
		r.SkipString()
	}
}

func (s *StopSound) ReadFrom(r io.Reader) (int64, error) { return wire.ReadFrom(r, s) }

func (s StopSound) WriteTo(w io.Writer) (int64, error) { return wire.WriteTo(w, s) }
