package nbt

import (
	"bytes"
	"compress/gzip"
	"io"
	"strings"
	"testing"
)

func bigTestRaw(tb testing.TB) []byte {
	tb.Helper()
	zr, err := gzip.NewReader(bytes.NewReader(bigTestData[:]))
	if err != nil {
		tb.Fatal(err)
	}
	data, err := io.ReadAll(zr)
	if err != nil {
		tb.Fatal(err)
	}
	return data
}

// bigTestWith 用 Reader 把 bigtest.nbt 讀成 BigTestStruct,結果要與反射版逐欄位相同。
func readBigTest(r *Reader) (got BigTestStruct) {
	for f := range r.Fields() {
		switch {
		case f.Is("longTest"):
			got.LongTest = r.Long()
		case f.Is("shortTest"):
			got.ShortTest = r.Short()
		case f.Is("stringTest"):
			got.StringTest = r.String()
		case f.Is("floatTest"):
			got.FloatTest = r.Float()
		case f.Is("intTest"):
			got.IntTest = r.Int()
		case f.Is("byteTest"):
			got.ByteTest = byte(r.Byte())
		case f.Is("doubleTest"):
			got.DoubleTest = r.Double()
		case f.Is("byteArrayTest (the first 1000 values of (n*n*255+n*7)%100, starting with n=0 (0, 62, 34, 16, 8, ...))"):
			got.ByteArrayTest = append([]byte(nil), r.ByteArray()...)
		case f.Is("nested compound test"):
			for g := range r.Fields() {
				var name string
				var value float32
				for h := range r.Fields() {
					switch {
					case h.Is("name"):
						name = r.String()
					case h.Is("value"):
						value = r.Float()
					}
				}
				switch {
				case g.Is("ham"):
					got.NCT.Ham.Name, got.NCT.Ham.Value = name, value
				case g.Is("egg"):
					got.NCT.Egg.Name, got.NCT.Egg.Value = name, value
				}
			}
		case f.Is("listTest (long)"):
			for range r.Elems() {
				got.ListTest = append(got.ListTest, r.Long())
			}
		case f.Is("listTest (compound)"):
			for i := range r.Elems() {
				for g := range r.Fields() {
					switch {
					case g.Is("name"):
						got.ListTest2[i].Name = r.String()
					case g.Is("created-on"):
						got.ListTest2[i].CreatedOn = r.Long()
					}
				}
			}
		}
	}
	return got
}

func TestReaderBigTest(t *testing.T) {
	data := bigTestRaw(t)
	r, err := NewRootReader(data, false)
	if err != nil {
		t.Fatal(err)
	}
	got := readBigTest(r)
	if r.Err() != nil {
		t.Fatal(r.Err())
	}
	want := MakeBigTestStruct()
	if got.LongTest != want.LongTest || got.ShortTest != want.ShortTest || got.StringTest != want.StringTest ||
		got.FloatTest != want.FloatTest || got.IntTest != want.IntTest || got.NCT != want.NCT ||
		got.ByteTest != want.ByteTest || got.DoubleTest != want.DoubleTest ||
		!bytes.Equal(got.ByteArrayTest, want.ByteArrayTest) || got.ListTest2 != want.ListTest2 ||
		len(got.ListTest) != len(want.ListTest) {
		t.Fatalf("Reader result differs from the reflect decoder:\n got %+v\nwant %+v", got, want)
	}
	if r.Offset() != len(data) {
		t.Errorf("Reader stopped at %d of %d bytes", r.Offset(), len(data))
	}
}

// 只讀一個欄位時,其餘(包含巢狀的清單與複合標籤)都要被正確略過。
func TestReaderSkipsWhatIsNotRead(t *testing.T) {
	data := bigTestRaw(t)
	r, _ := NewRootReader(data, false)
	var last int64
	for f := range r.Fields() {
		if f.Is("longTest") {
			last = r.Long()
		}
	}
	if r.Err() != nil || last != 9223372036854775807 || r.Offset() != len(data) {
		t.Fatalf("err=%v long=%d offset=%d/%d", r.Err(), last, r.Offset(), len(data))
	}
}

// 提早 break 後,外層要能接著讀兄弟欄位。
func TestReaderBreakKeepsPosition(t *testing.T) {
	w := NewWriter(nil, true)
	w.Compound("")
	w.Compound("a")
	w.Int("x", 1)
	w.Int("y", 2)
	w.Int("z", 3)
	w.End()
	w.List("l", TagString, 3)
	w.String("", "p")
	w.String("", "q")
	w.String("", "r")
	w.Int("after", 42)
	w.End()
	if err := w.Err(); err != nil {
		t.Fatal(err)
	}

	r, err := NewRootReader(w.Bytes(), true)
	if err != nil {
		t.Fatal(err)
	}
	var after int32
	var firstOfList string
	for f := range r.Fields() {
		switch {
		case f.Is("a"):
			for g := range r.Fields() {
				if g.Is("x") {
					r.Int()
					break
				}
			}
		case f.Is("l"):
			for range r.Elems() {
				firstOfList = r.String()
				break
			}
		case f.Is("after"):
			after = r.Int()
		}
	}
	if r.Err() != nil || after != 42 || firstOfList != "p" {
		t.Fatalf("err=%v after=%d first=%q", r.Err(), after, firstOfList)
	}
}

func TestReaderTypeMismatch(t *testing.T) {
	r := NewReader(TagInt, []byte{0, 0, 0, 7})
	if got := r.String(); got != "" || r.Err() == nil {
		t.Fatalf("reading an int as string gave %q, err=%v", got, r.Err())
	}
	// 黏著的錯誤:之後的讀取都回零值。
	if r.Int() != 0 {
		t.Error("read after an error must return the zero value")
	}
}

// 任何截斷的輸入都只能得到錯誤,不能 panic 或讀過界。
func TestReaderTruncated(t *testing.T) {
	data := bigTestRaw(t)
	for n := 0; n < len(data); n += 7 {
		r, err := NewRootReader(data[:n], false)
		if err != nil {
			continue
		}
		readBigTest(r)
		if r.Err() == nil {
			t.Fatalf("truncated at %d of %d bytes: no error", n, len(data))
		}
	}
}

func TestReaderRejectsHugeLengths(t *testing.T) {
	tests := []struct {
		name string
		typ  byte
		data []byte
	}{
		{"byte array", TagByteArray, []byte{0x7f, 0xff, 0xff, 0xff}},
		{"long array", TagLongArray, []byte{0x10, 0, 0, 0, 1}},
		{"negative array", TagIntArray, []byte{0xff, 0xff, 0xff, 0xff}},
		{"list", TagList, []byte{TagByte, 0x7f, 0xff, 0xff, 0xff}},
		{"list of end", TagList, []byte{TagEnd, 0, 0, 0, 5, 0, 0, 0, 0, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewReader(tt.typ, tt.data)
			r.Skip()
			if r.Err() == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestReaderDepthLimit(t *testing.T) {
	var data []byte
	for range 600 {
		data = append(data, TagCompound, 0, 0)
	}
	r := NewReader(TagCompound, data)
	r.Skip()
	if r.Err() == nil || !strings.Contains(r.Err().Error(), "512") {
		t.Fatalf("err = %v, want the depth limit", r.Err())
	}
}

func TestReaderModifiedUTF8(t *testing.T) {
	data := []byte{0, 6, 0xed, 0xa0, 0xbc, 0xed, 0xbc, 0xb9}
	r := NewReader(TagString, data)
	if got := r.String(); got != "🌹" || r.Err() != nil {
		t.Fatalf("got %q, err=%v", got, r.Err())
	}
}

func TestReaderArrays(t *testing.T) {
	w := NewWriter(nil, true)
	w.Compound("")
	w.IntArray("i", []int32{1, -2, 3})
	w.LongArray("l", []int64{-1, 1 << 40})
	w.ByteArray("b", []byte{9, 8})
	w.End()
	r, _ := NewRootReader(w.Bytes(), true)
	var ints []int32
	var longs []int64
	var bs []byte
	for f := range r.Fields() {
		switch {
		case f.Is("i"):
			ints = r.IntArray(nil)
		case f.Is("l"):
			longs = r.LongArray(nil)
		case f.Is("b"):
			bs = r.ByteArray()
		}
	}
	if r.Err() != nil || len(ints) != 3 || ints[1] != -2 || len(longs) != 2 || longs[1] != 1<<40 || !bytes.Equal(bs, []byte{9, 8}) {
		t.Fatalf("ints=%v longs=%v bytes=%v err=%v", ints, longs, bs, r.Err())
	}
}

func TestRawMessageGet(t *testing.T) {
	data := bigTestRaw(t)
	r, _ := NewRootReader(data, false)
	m := r.Raw()
	if got, ok := m.GetString("nested compound test", "ham", "name"); !ok || got != "Hampus" {
		t.Errorf("GetString = %q, %v", got, ok)
	}
	if got, ok := m.GetInt("intTest"); !ok || got != 2147483647 {
		t.Errorf("GetInt = %d, %v", got, ok)
	}
	if _, ok := m.GetString("nested compound test", "nope", "name"); ok {
		t.Error("a missing path must not be found")
	}
	if _, ok := m.GetInt("stringTest"); ok {
		t.Error("a type mismatch must not be found")
	}
	if _, ok := m.GetString("stringTest", "x"); ok {
		t.Error("descending into a non-compound must not be found")
	}
}
