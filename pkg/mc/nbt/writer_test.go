package nbt

import (
	"bytes"
	"testing"
)

type writerSample struct {
	ID      string `nbt:"id"`
	X, Y    int32
	Waxed   bool        `nbt:"waxed"`
	Ratio   float32     `nbt:"ratio"`
	Texts   []string    `nbt:"texts"`
	Nested  writerSub   `nbt:"nested"`
	Longs   []int64     `nbt:"longs"`
	Entries []writerSub `nbt:"entries"`
}

type writerSub struct {
	Name string `nbt:"name"`
	N    int64  `nbt:"n"`
}

func (s writerSample) EncodeNBT(w *Writer, name string) error {
	w.Compound(name)
	w.String("id", s.ID)
	w.Int("X", s.X)
	w.Int("Y", s.Y)
	w.Bool("waxed", s.Waxed)
	w.Float("ratio", s.Ratio)
	w.List("texts", TagString, len(s.Texts))
	for _, t := range s.Texts {
		w.String("", t)
	}
	w.Compound("nested")
	w.String("name", s.Nested.Name)
	w.Long("n", s.Nested.N)
	w.End()
	w.LongArray("longs", s.Longs)
	w.List("entries", TagCompound, len(s.Entries))
	for _, e := range s.Entries {
		w.Compound("")
		w.String("name", e.Name)
		w.Long("n", e.N)
		w.End()
	}
	w.End()
	return nil
}

// writerSampleReflect 沒有 EncodeNBT,走反射編碼器,拿來對照位元組。
type writerSampleReflect writerSample

func TestWriterMatchesReflectEncoder(t *testing.T) {
	s := writerSample{
		ID: "minecraft:sign", X: 1, Y: -64, Waxed: true, Ratio: 0.5,
		Texts:   []string{"a", "蒟蒻", ""},
		Nested:  writerSub{"n", 1 << 40},
		Longs:   []int64{1, 2, 3},
		Entries: []writerSub{{"e1", 1}, {"e2", 2}},
	}
	for _, network := range []bool{false, true} {
		var want bytes.Buffer
		enc := NewEncoder(&want)
		enc.NetworkFormat(network)
		if err := enc.Encode(writerSampleReflect(s), "root"); err != nil {
			t.Fatal(err)
		}

		var got bytes.Buffer
		enc = NewEncoder(&got)
		enc.NetworkFormat(network)
		if err := enc.Encode(s, "root"); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got.Bytes(), want.Bytes()) {
			t.Errorf("network=%v: Writer bytes differ from the reflect encoder\n got %x\nwant %x", network, got.Bytes(), want.Bytes())
		}
	}
	got, err := Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var back writerSampleReflect
	if err := Unmarshal(got, &back); err != nil {
		t.Fatal(err)
	}
	if back.ID != s.ID || back.Nested != s.Nested || len(back.Entries) != 2 {
		t.Errorf("round trip lost data: %+v", back)
	}
}

func TestWriterErrors(t *testing.T) {
	tests := []struct {
		name  string
		build func(w *Writer)
	}{
		{"wrong element type", func(w *Writer) {
			w.List("l", TagInt, 1)
			w.String("", "x")
		}},
		{"too many elements", func(w *Writer) {
			w.Compound("")
			w.List("l", TagInt, 1)
			w.Int("", 1)
			w.Int("", 2)
		}},
		{"unclosed compound", func(w *Writer) { w.Compound("") }},
		{"unfinished list", func(w *Writer) { w.List("l", TagInt, 2); w.Int("", 1) }},
		{"end without compound", func(w *Writer) { w.End() }},
		{"non-empty list of end", func(w *Writer) { w.List("l", TagEnd, 1) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := NewWriter(nil, true)
			tt.build(w)
			if w.Err() == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestWriterEmptyList(t *testing.T) {
	w := NewWriter(nil, true)
	w.Compound("")
	w.List("l", TagString, 0)
	w.Int("after", 1)
	w.End()
	if err := w.Err(); err != nil {
		t.Fatal(err)
	}
	var out struct {
		L     []string `nbt:"l"`
		After int32    `nbt:"after"`
	}
	d := NewDecoder(bytes.NewReader(w.Bytes()))
	d.NetworkFormat(true)
	if _, err := d.Decode(&out); err != nil || out.After != 1 {
		t.Fatalf("err=%v out=%+v", err, out)
	}
}
