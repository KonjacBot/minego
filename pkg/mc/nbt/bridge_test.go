package nbt

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

// signLike 是手寫 Decodable 的樣子:只讀要的欄位,其餘自動略過。
type signLike struct {
	ID     string
	Waxed  bool
	Lines  []string
	Lookup int
}

func (s *signLike) DecodeNBT(r *Reader) error {
	for f := range r.Fields() {
		switch {
		case f.Is("id"):
			s.ID = r.String()
		case f.Is("is_waxed"):
			s.Waxed = r.Bool()
		case f.Is("front_text"):
			for g := range r.Fields() {
				if g.Is("messages") {
					for range r.Elems() {
						s.Lines = append(s.Lines, r.String())
					}
				}
			}
		}
	}
	return r.Err()
}

func signNBT(tb testing.TB, network bool) []byte {
	tb.Helper()
	w := NewWriter(nil, network)
	w.Compound("")
	w.String("id", "minecraft:sign")
	w.Int("x", 5)
	w.Bool("is_waxed", true)
	w.Compound("front_text")
	w.List("messages", TagString, 2)
	w.String("", "hello")
	w.String("", "world")
	w.String("color", "black")
	w.End()
	w.Int("z", 9)
	w.End()
	if err := w.Err(); err != nil {
		tb.Fatal(err)
	}
	return w.Bytes()
}

func checkSign(t *testing.T, s signLike) {
	t.Helper()
	if s.ID != "minecraft:sign" || !s.Waxed || len(s.Lines) != 2 || s.Lines[1] != "world" {
		t.Fatalf("got %+v", s)
	}
}

func TestDecodableEverywhere(t *testing.T) {
	file := signNBT(t, false)
	net := signNBT(t, true)

	t.Run("Unmarshal", func(t *testing.T) {
		var s signLike
		if err := Unmarshal(file, &s); err != nil {
			t.Fatal(err)
		}
		checkSign(t, s)
	})

	t.Run("Decoder over a bytes.Reader", func(t *testing.T) {
		var s signLike
		d := NewDecoder(bytes.NewReader(net))
		d.NetworkFormat(true)
		if _, err := d.Decode(&s); err != nil {
			t.Fatal(err)
		}
		checkSign(t, s)
	})

	t.Run("Decoder over a plain reader", func(t *testing.T) {
		var s signLike
		d := NewDecoder(io.MultiReader(bytes.NewReader(net)))
		d.NetworkFormat(true)
		if _, err := d.Decode(&s); err != nil {
			t.Fatal(err)
		}
		checkSign(t, s)
	})

	t.Run("RawMessage.Unmarshal", func(t *testing.T) {
		r, _ := NewRootReader(net, true)
		var s signLike
		if err := r.Raw().Unmarshal(&s); err != nil {
			t.Fatal(err)
		}
		checkSign(t, s)
	})

	t.Run("nested in a struct and a slice", func(t *testing.T) {
		w := NewWriter(nil, true)
		w.Compound("")
		w.List("signs", TagCompound, 2)
		for range 2 {
			w.Compound("")
			w.String("id", "minecraft:sign")
			w.Bool("is_waxed", true)
			w.Compound("front_text")
			w.List("messages", TagString, 2)
			w.String("", "hello")
			w.String("", "world")
			w.End()
			w.End()
		}
		w.Compound("one")
		w.String("id", "minecraft:sign")
		w.Bool("is_waxed", true)
		w.Compound("front_text")
		w.List("messages", TagString, 2)
		w.String("", "hello")
		w.String("", "world")
		w.End()
		w.End()
		w.Int("tail", 7)
		w.End()
		var out struct {
			Signs []signLike `nbt:"signs"`
			One   signLike   `nbt:"one"`
			Tail  int32      `nbt:"tail"`
		}
		d := NewDecoder(bytes.NewReader(w.Bytes()))
		d.NetworkFormat(true)
		if _, err := d.Decode(&out); err != nil {
			t.Fatal(err)
		}
		if len(out.Signs) != 2 || out.Tail != 7 {
			t.Fatalf("got %+v", out)
		}
		checkSign(t, out.Signs[1])
		checkSign(t, out.One)
	})

	t.Run("truncated input is an error", func(t *testing.T) {
		var s signLike
		if err := Unmarshal(file[:len(file)-4], &s); err == nil {
			t.Fatal("expected an error")
		}
	})
}

// 讀完一個值之後,讀取器要正好停在值的結尾,後面的資料不能被吃掉。
func TestRawMessageUnmarshalNBTLeavesTheRest(t *testing.T) {
	net := signNBT(t, true)
	tail := []byte{0xAA, 0xBB}
	for _, tt := range []struct {
		name string
		r    func(b []byte) DecoderReader
	}{
		{"bytes.Reader", func(b []byte) DecoderReader { return bytes.NewReader(b) }},
		{"bytes.Buffer", func(b []byte) DecoderReader { return bytes.NewBuffer(b) }},
		{"streaming", func(b []byte) DecoderReader { return reader{bytes.NewReader(b)} }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := tt.r(append(append([]byte(nil), net...), tail...))
			tag, _ := r.ReadByte()
			var m RawMessage
			if err := m.UnmarshalNBT(tag, r); err != nil {
				t.Fatal(err)
			}
			if m.Type != TagCompound || !bytes.Equal(m.Data, net[1:]) {
				t.Fatalf("Type=%d, data differs (%d vs %d bytes)", m.Type, len(m.Data), len(net)-1)
			}
			rest, _ := io.ReadAll(r)
			if !bytes.Equal(rest, tail) {
				t.Fatalf("rest = %x, want %x", rest, tail)
			}
		})
	}
	var m RawMessage
	if err := m.UnmarshalNBT(TagEnd, bytes.NewReader(nil)); !errors.Is(err, ErrEND) {
		t.Errorf("TagEnd gave %v, want ErrEND", err)
	}
}

func TestDecodeWithBadInputLeavesError(t *testing.T) {
	var m RawMessage
	if err := m.UnmarshalNBT(TagCompound, bytes.NewReader([]byte{TagInt, 0, 1, 'x', 0})); err == nil {
		t.Fatal("expected an error for a truncated compound")
	}
}
