package wire_test

import (
	"bytes"
	"errors"
	"io"
	"math"
	"runtime"
	"strings"
	"testing"

	"github.com/google/uuid"

	pk "github.com/KonjacBot/minego/v3/pkg/mc/net/packet"
	"github.com/KonjacBot/minego/v3/pkg/mc/wire"
)

type name string

func (n name) String() string { return string(n) }

// encoded builds the io based encoding of fields, the reference the wire codec
// must match byte for byte.
func encoded(t testing.TB, fields ...pk.FieldEncoder) []byte {
	t.Helper()
	var buf bytes.Buffer
	for _, f := range fields {
		if _, err := f.WriteTo(&buf); err != nil {
			t.Fatal(err)
		}
	}
	return buf.Bytes()
}

func TestWriterMatchesLegacy(t *testing.T) {
	id := uuid.MustParse("123e4567-e89b-12d3-a456-426614174000")
	varInts := []int32{0, 1, 127, 128, 255, 300, 16383, 16384, 2097151, 2097152, 1 << 28, math.MaxInt32, -1, math.MinInt32}
	varLongs := []int64{0, 1, 127, 128, 1 << 35, math.MaxInt64, -1, math.MinInt64}
	positions := [][3]int{{0, 0, 0}, {100, 64, -200}, {-33554432, -2048, 33554431}, {33554431, 2047, -33554432}}

	for _, v := range varInts {
		var w wire.Writer
		w.VarInt(v)
		if want := encoded(t, pk.VarInt(v)); !bytes.Equal(w.B, want) || wire.VarIntLen(v) != len(want) {
			t.Errorf("VarInt(%d) = %x (len %d), want %x", v, w.B, wire.VarIntLen(v), want)
		}
	}
	for _, v := range varLongs {
		var w wire.Writer
		w.VarLong(v)
		if want := encoded(t, pk.VarLong(v)); !bytes.Equal(w.B, want) || wire.VarLongLen(v) != len(want) {
			t.Errorf("VarLong(%d) = %x (len %d), want %x", v, w.B, wire.VarLongLen(v), want)
		}
	}
	for _, p := range positions {
		var w wire.Writer
		w.Position(p[0], p[1], p[2])
		want := encoded(t, pk.Position{X: p[0], Y: p[1], Z: p[2]})
		if !bytes.Equal(w.B, want) {
			t.Errorf("Position%v = %x, want %x", p, w.B, want)
		}
		r := wire.NewReader(w.B)
		x, y, z := r.Position()
		if r.Err() != nil || [3]int{x, y, z} != p {
			t.Errorf("Position%v read back as %d %d %d (%v)", p, x, y, z, r.Err())
		}
	}

	var w wire.Writer
	w.Bool(true)
	w.Int8(-5)
	w.Uint8(200)
	w.Int16(-300)
	w.Uint16(60000)
	w.Int32(-70000)
	w.Int64(math.MinInt64)
	w.Float32(1.5)
	w.Float64(-2.25)
	w.UUID(id)
	w.String("龍 minecraft:stone")
	w.ByteArray([]byte{1, 2, 3})
	want := encoded(t, pk.Boolean(true), pk.Byte(-5), pk.UnsignedByte(200), pk.Short(-300), pk.UnsignedShort(60000),
		pk.Int(-70000), pk.Long(math.MinInt64), pk.Float(1.5), pk.Double(-2.25), pk.UUID(id),
		pk.String("龍 minecraft:stone"), pk.ByteArray{1, 2, 3})
	if !bytes.Equal(w.B, want) {
		t.Fatalf("scalars = %x, want %x", w.B, want)
	}

	r := wire.NewReader(w.B)
	if r.Bool() != true || r.Int8() != -5 || r.Uint8() != 200 || r.Int16() != -300 || r.Uint16() != 60000 ||
		r.Int32() != -70000 || r.Int64() != math.MinInt64 || r.Float32() != 1.5 || r.Float64() != -2.25 ||
		r.UUID() != id || r.Str() != "龍 minecraft:stone" || !bytes.Equal(r.ByteArray(), []byte{1, 2, 3}) {
		t.Fatal("scalars did not read back")
	}
	if r.Err() != nil || r.Len() != 0 {
		t.Fatalf("after reading: err %v, %d bytes left", r.Err(), r.Len())
	}
}

func TestReaderVarIntRoundTrip(t *testing.T) {
	for _, v := range []int32{0, 1, 127, 128, 300, 1 << 21, math.MaxInt32, -1, math.MinInt32} {
		var w wire.Writer
		w.VarInt(v)
		r := wire.NewReader(w.B)
		if got := r.VarInt(); got != v || r.Err() != nil || r.Len() != 0 {
			t.Errorf("VarInt(%d) read back as %d (err %v, %d left)", v, got, r.Err(), r.Len())
		}
	}
	for _, v := range []int64{0, 1, 1 << 35, math.MaxInt64, -1, math.MinInt64} {
		var w wire.Writer
		w.VarLong(v)
		r := wire.NewReader(w.B)
		if got := r.VarLong(); got != v || r.Err() != nil || r.Len() != 0 {
			t.Errorf("VarLong(%d) read back as %d (err %v)", v, got, r.Err())
		}
	}
}

func TestReaderErrors(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		read func(r *wire.Reader)
	}{
		{"short int", []byte{1, 2, 3}, func(r *wire.Reader) { r.Int32() }},
		{"empty", nil, func(r *wire.Reader) { r.Bool() }},
		{"varint too long", []byte{0x80, 0x80, 0x80, 0x80, 0x80, 0x01}, func(r *wire.Reader) { r.VarInt() }},
		{"varint cut", []byte{0x80}, func(r *wire.Reader) { r.VarInt() }},
		{"varlong too long", bytes.Repeat([]byte{0x80}, 11), func(r *wire.Reader) { r.VarLong() }},
		{"string negative", []byte{0xff, 0xff, 0xff, 0xff, 0x0f, 'a'}, func(r *wire.Reader) { r.Str() }},
		{"string beyond data", []byte{64, 'a', 'b'}, func(r *wire.Reader) { r.Str() }},
		{"string huge", []byte{0xff, 0xff, 0xff, 0xff, 0x07, 'a'}, func(r *wire.Reader) { r.Str() }},
		{"bytearray huge", []byte{0xff, 0xff, 0xff, 0xff, 0x07, 1}, func(r *wire.Reader) { r.ByteArray() }},
		{"count beyond data", []byte{9, 1, 2}, func(r *wire.Reader) { r.Count(1) }},
		{"count wide elements", []byte{4, 1, 2, 3, 4}, func(r *wire.Reader) { r.Count(8) }},
		{"skip beyond data", []byte{1}, func(r *wire.Reader) { r.Skip(2) }},
		{"skip negative", []byte{1}, func(r *wire.Reader) { r.Skip(-1) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			r := wire.NewReader(tt.data)
			tt.read(r)
			// Later reads after a failure return zero values and keep the first error.
			first := r.Err()
			if r.Int64() != 0 || r.Str() != "" || r.UUID() != (uuid.UUID{}) {
				t.Error("reads after a failure must return zero values")
			}
			runtime.ReadMemStats(&after)
			if first == nil {
				t.Fatal("expected an error")
			}
			if r.Err() != first {
				t.Errorf("error changed from %v to %v", first, r.Err())
			}
			if grown := after.TotalAlloc - before.TotalAlloc; grown > 1<<20 {
				t.Errorf("allocated %d bytes before rejecting the length", grown)
			}
		})
	}
}

func TestTruncationNeverPanics(t *testing.T) {
	var w wire.Writer
	w.VarInt(300)
	w.String("hello")
	w.UUID(uuid.New())
	w.Position(1, 2, 3)
	w.ByteArray([]byte("payload"))
	for cut := 0; cut < len(w.B); cut++ {
		r := wire.NewReader(w.B[:cut])
		r.VarInt()
		r.Str()
		r.UUID()
		r.Position()
		r.ByteArray()
		if r.Err() == nil {
			t.Errorf("cut at %d of %d: no error", cut, len(w.B))
		}
	}
}

// A stream Reader must stop exactly where decoding stops, or the next field
// on the same connection would start in the wrong place.
func TestStreamReaderReadsExactly(t *testing.T) {
	var w wire.Writer
	w.VarInt(70000)
	w.String("stream")
	w.Int32(7)
	marker := []byte("NEXT")
	src := bytes.NewReader(append(append([]byte{}, w.B...), marker...))

	r := wire.NewStreamReader(src)
	if r.VarInt() != 70000 || r.Str() != "stream" || r.Int32() != 7 || r.Err() != nil {
		t.Fatalf("stream decode failed: %v", r.Err())
	}
	rest, _ := io.ReadAll(src)
	if !bytes.Equal(rest, marker) {
		t.Fatalf("stream reader over-read: %q left, want %q", rest, marker)
	}
	if r.Offset() != len(w.B) {
		t.Fatalf("offset %d, want %d", r.Offset(), len(w.B))
	}
}

func TestStreamReaderShortSource(t *testing.T) {
	r := wire.NewStreamReader(strings.NewReader("ab"))
	r.Int32()
	if !errors.Is(r.Err(), io.ErrUnexpectedEOF) {
		t.Fatalf("err = %v, want unexpected EOF", r.Err())
	}
}

// legacyField uses only io.Reader/io.Writer, like types that only have the io codec.
type legacyField struct{ v pk.VarInt }

func (l legacyField) WriteTo(w io.Writer) (int64, error)   { return l.v.WriteTo(w) }
func (l *legacyField) ReadFrom(r io.Reader) (int64, error) { return l.v.ReadFrom(r) }

func TestLegacyBridge(t *testing.T) {
	var w wire.Writer
	w.Legacy(legacyField{300})
	w.Int8(9)
	if want := []byte{0xac, 0x02, 9}; !bytes.Equal(w.B, want) {
		t.Fatalf("legacy write = %x, want %x", w.B, want)
	}
	if n := wire.LegacyLen(legacyField{300}); n != 2 {
		t.Fatalf("LegacyLen = %d, want 2", n)
	}
	r := wire.NewReader(w.B)
	var got legacyField
	r.Legacy(&got)
	if got.v != 300 || r.Int8() != 9 || r.Err() != nil || r.Len() != 0 {
		t.Fatalf("legacy read: %v err %v", got, r.Err())
	}
	r = wire.NewReader([]byte{0x80})
	r.Legacy(&got)
	if r.Err() == nil {
		t.Fatal("truncated legacy value must fail")
	}
}

type pair struct{ A, B int32 }

func (p *pair) Decode(r *wire.Reader) { p.A, p.B = r.VarInt(), r.Int32() }
func (p pair) Encode(w *wire.Writer)  { w.VarInt(p.A); w.Int32(p.B) }
func (p pair) Len() int               { return wire.VarIntLen(p.A) + 4 }

func TestUnmarshalNamesPacketAndOffset(t *testing.T) {
	data, err := wire.Marshal(pair{300, 5})
	if err != nil {
		t.Fatal(err)
	}
	var got pair
	if err := wire.Unmarshal(name("pair"), data, &got); err != nil || got != (pair{300, 5}) {
		t.Fatalf("round trip: %v %v", got, err)
	}

	var de *wire.DecodeError
	err = wire.Unmarshal(name("pair"), data[:4], &got)
	if !errors.As(err, &de) || de.Packet != "pair" || de.Offset != 2 || de.Len != 4 {
		t.Fatalf("short data: %v", err)
	}

	err = wire.Unmarshal(name("pair"), append(data, 0, 0), &got)
	if !errors.As(err, &de) || !errors.Is(err, wire.ErrTrailing) || de.Offset != len(data) {
		t.Fatalf("trailing data: %v", err)
	}
}

func TestAdaptersMatchWire(t *testing.T) {
	want, _ := wire.Marshal(pair{1000, -1})
	tail := []byte("tail")

	var buf bytes.Buffer
	if n, err := wire.WriteTo(&buf, pair{1000, -1}); err != nil || n != int64(len(want)) || !bytes.Equal(buf.Bytes(), want) {
		t.Fatalf("WriteTo: %d %v %x", n, err, buf.Bytes())
	}

	for name, src := range map[string]io.Reader{
		"bytes.Reader": bytes.NewReader(append(append([]byte{}, want...), tail...)),
		"stream":       io.MultiReader(bytes.NewReader(append(append([]byte{}, want...), tail...))),
		"wire.Reader":  wire.NewReader(append(append([]byte{}, want...), tail...)),
	} {
		var got pair
		n, err := wire.ReadFrom(src, &got)
		if err != nil || n != int64(len(want)) || got != (pair{1000, -1}) {
			t.Fatalf("%s: %v %d %v", name, got, n, err)
		}
		rest, _ := io.ReadAll(src)
		if !bytes.Equal(rest, tail) {
			t.Errorf("%s: %q left, want %q", name, rest, tail)
		}
	}
}

func TestSkipNBT(t *testing.T) {
	type inner struct {
		Name  string
		Count int32
		Tags  []string
	}
	tests := []struct {
		name string
		v    any
	}{
		{"string", "hello"},
		{"compound", struct {
			A int8
			B int64
			C []int32
			D []inner
			E map[string]int16
			F []byte
			G float64
		}{1, 2, []int32{1, 2, 3}, []inner{{"a", 1, []string{"x"}}, {"b", 2, nil}}, map[string]int16{"k": 5}, []byte{1, 2}, 1.5}},
		{"empty compound", struct{}{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := append(encoded(t, pk.NBT(tt.v)), 0xEE)
			r := wire.NewReader(data)
			r.SkipNBT()
			if r.Err() != nil || r.Len() != 1 {
				t.Fatalf("SkipNBT stopped with %d left (err %v), want 1", r.Len(), r.Err())
			}
			for cut := 1; cut < len(data)-1; cut++ {
				r := wire.NewReader(data[:cut])
				r.SkipNBT()
				if r.Err() == nil {
					t.Fatalf("cut at %d of %d: no error", cut, len(data)-1)
				}
			}
		})
	}
	r := wire.NewReader([]byte{0, 9})
	r.SkipNBT()
	if r.Err() != nil || r.Len() != 1 {
		t.Fatalf("lone TAG_End: %d left (%v)", r.Len(), r.Err())
	}
	r = wire.NewReader([]byte{99})
	r.SkipNBT()
	if r.Err() == nil {
		t.Fatal("unknown tag must fail")
	}
}
