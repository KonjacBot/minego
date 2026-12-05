package nbt

import (
	"encoding/binary"
	"errors"
	"fmt"
	"iter"
	"math"
	"unicode/utf8"
)

// maxDepth 與原版一樣限制 NBT 巢狀深度,免得惡意封包把遞迴吃光。
const maxDepth = 512

// Reader 是不用反射的串流讀取:直接走一段記憶體裡的 NBT,逐個標籤往下讀,
// 不必先定義 struct、也不必替每個欄位配置空間。零配置使用:
//
//	r := nbt.NewReader(m.Type, m.Data)
//	for f := range r.Fields() {
//		switch {
//		case f.Is("id"):
//			id = r.String()
//		case f.Is("Items"):
//			for range r.Elems() { ... }
//		}
//		// 沒讀的欄位會自動略過
//	}
//	if err := r.Err(); err != nil { ... }
//
// 錯誤是黏著的:第一個錯誤之後所有讀取都回零值,最後看一次 Err 就好。
// 回傳 []byte 的方法(StringBytes、ByteArray、Field.Name)直接指向原資料不複製,
// 原資料被改寫或重用之前要用完或自己複製。
//
// Reader 不是並行安全的。
type Reader struct {
	b   []byte
	off int
	// cur 是「接下來要讀的那個值」的標籤型別,0 表示目前沒有值可讀
	// (Fields 與 Elems 在每一輪把它設成該欄位或元素的型別)。
	cur byte
	err error
}

// Field 是 Fields 走到的一個複合標籤欄位。
type Field struct {
	// Name 指向原資料,不複製。
	Name []byte
	Type byte
}

// Is 比較欄位名稱;編譯器不會為這個比較配置字串。
func (f Field) Is(name string) bool { return string(f.Name) == name }

// NewReader 回傳站在一個型別為 tagType 的值開頭的讀取器。
// RawMessage 的 Type 與 Data 正好是這個形狀(沒有根標籤的型別與名字)。
func NewReader(tagType byte, data []byte) *Reader {
	return &Reader{b: data, cur: tagType}
}

// NewRootReader 讀掉根標籤的型別(與檔案格式才有的名字),回傳站在根值開頭的讀取器。
// networkFormat 為真代表根標籤沒有名字(1.20.2 之後的網路封包)。
func NewRootReader(data []byte, networkFormat bool) (*Reader, error) {
	r := &Reader{b: data}
	tt := r.byte()
	if r.err != nil {
		return nil, fmt.Errorf("nbt: %w", r.err)
	}
	if tt == TagEnd {
		return nil, fmt.Errorf("nbt: %w", ErrEND)
	}
	if !networkFormat {
		r.name()
	}
	if r.err != nil {
		return nil, fmt.Errorf("nbt: %w", r.err)
	}
	r.cur = tt
	return r, nil
}

// Err 回傳第一個讀取錯誤。
func (r *Reader) Err() error { return r.err }

// Type 回傳接下來要讀的值的標籤型別;沒有值可讀(或已出錯)時為 TagEnd。
func (r *Reader) Type() byte {
	if r.err != nil {
		return TagEnd
	}
	return r.cur
}

// Offset 是已經走過的位元組數。
func (r *Reader) Offset() int { return r.off }

var errShort = errors.New("unexpected end of NBT data")

func (r *Reader) fail(err error) {
	if r.err == nil {
		r.err = err
	}
}

func (r *Reader) need(n int) []byte {
	if r.err != nil {
		return nil
	}
	if n < 0 || len(r.b)-r.off < n {
		r.err = errShort
		return nil
	}
	s := r.b[r.off : r.off+n : r.off+n]
	r.off += n
	return s
}

func (r *Reader) byte() byte {
	s := r.need(1)
	if s == nil {
		return 0
	}
	return s[0]
}

func (r *Reader) name() []byte {
	s := r.need(2)
	if s == nil {
		return nil
	}
	return r.need(int(binary.BigEndian.Uint16(s)))
}

// expect 確認接下來的值是 want,並把它標成已讀。
func (r *Reader) expect(want byte) bool {
	if r.err != nil {
		return false
	}
	if r.cur != want {
		if r.cur == 0 {
			r.err = errors.New("no NBT value to read here")
		} else {
			r.err = fmt.Errorf("cannot read tag %#02x as %#02x", r.cur, want)
		}
		return false
	}
	r.cur = 0
	return true
}

func (r *Reader) Byte() int8 {
	if !r.expect(TagByte) {
		return 0
	}
	return int8(r.byte())
}

// Bool 把 TagByte 當布林(非零為真)。
func (r *Reader) Bool() bool { return r.Byte() != 0 }

func (r *Reader) Short() int16 {
	if !r.expect(TagShort) {
		return 0
	}
	if s := r.need(2); s != nil {
		return int16(binary.BigEndian.Uint16(s))
	}
	return 0
}

func (r *Reader) Int() int32 {
	if !r.expect(TagInt) {
		return 0
	}
	if s := r.need(4); s != nil {
		return int32(binary.BigEndian.Uint32(s))
	}
	return 0
}

func (r *Reader) Long() int64 {
	if !r.expect(TagLong) {
		return 0
	}
	if s := r.need(8); s != nil {
		return int64(binary.BigEndian.Uint64(s))
	}
	return 0
}

func (r *Reader) Float() float32 {
	if !r.expect(TagFloat) {
		return 0
	}
	if s := r.need(4); s != nil {
		return math.Float32frombits(binary.BigEndian.Uint32(s))
	}
	return 0
}

func (r *Reader) Double() float64 {
	if !r.expect(TagDouble) {
		return 0
	}
	if s := r.need(8); s != nil {
		return math.Float64frombits(binary.BigEndian.Uint64(s))
	}
	return 0
}

// StringBytes 回傳字串的原始位元組(Java 的 modified UTF-8),不複製。
// 只拿來比較或查表時用它,不會配置;要真正的字串用 String。
func (r *Reader) StringBytes() []byte {
	if !r.expect(TagString) {
		return nil
	}
	return r.name()
}

// String 回傳字串;合法的 UTF-8 直接轉換,否則照 modified UTF-8 解(與 Decoder 一致)。
func (r *Reader) String() string {
	b := r.StringBytes()
	if len(b) == 0 {
		return ""
	}
	if utf8.Valid(b) {
		return string(b)
	}
	s, err := decodeModifiedUTF8(b)
	if err != nil {
		r.fail(err)
	}
	return s
}

func (r *Reader) arrayLen(elemSize int) int {
	s := r.need(4)
	if s == nil {
		return 0
	}
	n := int(int32(binary.BigEndian.Uint32(s)))
	if n < 0 || n > (len(r.b)-r.off)/elemSize {
		r.fail(fmt.Errorf("array length %d needs more than the %d bytes left", n, len(r.b)-r.off))
		return 0
	}
	return n
}

// ByteArray 回傳 TagByteArray 的內容,不複製。
func (r *Reader) ByteArray() []byte {
	if !r.expect(TagByteArray) {
		return nil
	}
	return r.need(r.arrayLen(1))
}

// IntArray 把 TagIntArray 附加到 dst 後回傳(dst 可為 nil,重用同一個切片就不配置)。
func (r *Reader) IntArray(dst []int32) []int32 {
	if !r.expect(TagIntArray) {
		return dst
	}
	s := r.need(r.arrayLen(4) * 4)
	for i := 0; i+4 <= len(s); i += 4 {
		dst = append(dst, int32(binary.BigEndian.Uint32(s[i:])))
	}
	return dst
}

// LongArray 把 TagLongArray 附加到 dst 後回傳。
func (r *Reader) LongArray(dst []int64) []int64 {
	if !r.expect(TagLongArray) {
		return dst
	}
	s := r.need(r.arrayLen(8) * 8)
	for i := 0; i+8 <= len(s); i += 8 {
		dst = append(dst, int64(binary.BigEndian.Uint64(s[i:])))
	}
	return dst
}

// Fields 逐個走過目前這個複合標籤的欄位。迴圈裡用 r.Int()、r.String()、r.Fields()
// 等讀這個欄位的值;沒讀的值在下一輪前自動略過,提早 break 也會把這個複合標籤走完,
// 所以外層可以接著讀它的下一個兄弟。目前的值不是複合標籤時記錄錯誤、不走任何一輪。
func (r *Reader) Fields() iter.Seq[Field] {
	return func(yield func(Field) bool) {
		if !r.expect(TagCompound) {
			return
		}
		for {
			tt := r.byte()
			if r.err != nil || tt == TagEnd {
				return
			}
			name := r.name()
			if r.err != nil {
				return
			}
			r.cur = tt
			more := yield(Field{Name: name, Type: tt})
			if r.err != nil {
				return
			}
			r.skipCur()
			if !more {
				r.skipCompoundRest()
				return
			}
		}
	}
}

func (r *Reader) skipCompoundRest() {
	for r.err == nil {
		tt := r.byte()
		if r.err != nil || tt == TagEnd {
			return
		}
		r.name()
		r.cur = tt
		r.skipCur()
	}
}

// Elems 逐個走過目前這個 TagList 的元素,迴圈裡讀該元素的值(同 Fields);
// 用 ListLen 之前先呼叫 List。
func (r *Reader) Elems() iter.Seq[int] {
	_, _, seq := r.List()
	return seq
}

// List 讀出目前 TagList 的元素型別與個數,回傳逐個走過元素的迭代器(用法同 Fields)。
func (r *Reader) List() (n int, elem byte, elems iter.Seq[int]) {
	none := func(func(int) bool) {}
	if !r.expect(TagList) {
		return 0, TagEnd, none
	}
	elem = r.byte()
	s := r.need(4)
	if s == nil {
		return 0, TagEnd, none
	}
	n = int(int32(binary.BigEndian.Uint32(s)))
	if n <= 0 {
		return 0, elem, none
	}
	// 每個元素至少佔一個位元組(TagEnd 型別的非空清單原版不會送)。
	if n > len(r.b)-r.off || elem == TagEnd {
		r.fail(fmt.Errorf("list of %d elements needs more than the %d bytes left", n, len(r.b)-r.off))
		return 0, elem, none
	}
	return n, elem, func(yield func(int) bool) {
		for i := 0; i < n; i++ {
			r.cur = elem
			more := yield(i)
			if r.err != nil {
				return
			}
			r.skipCur()
			if !more {
				for j := i + 1; j < n && r.err == nil; j++ {
					r.cur = elem
					r.skipCur()
				}
				return
			}
		}
	}
}

// Skip 略過目前的值。
func (r *Reader) Skip() { r.skipCur() }

func (r *Reader) skipCur() {
	if r.err != nil || r.cur == 0 {
		return
	}
	t := r.cur
	r.cur = 0
	r.skip(t, 0)
}

func (r *Reader) skip(t byte, depth int) {
	if r.err != nil {
		return
	}
	if depth > maxDepth {
		r.fail(errors.New("NBT nested deeper than 512"))
		return
	}
	switch t {
	case TagByte:
		r.need(1)
	case TagShort:
		r.need(2)
	case TagInt, TagFloat:
		r.need(4)
	case TagLong, TagDouble:
		r.need(8)
	case TagString:
		r.name()
	case TagByteArray:
		r.need(r.arrayLen(1))
	case TagIntArray:
		r.need(r.arrayLen(4) * 4)
	case TagLongArray:
		r.need(r.arrayLen(8) * 8)
	case TagList:
		et := r.byte()
		s := r.need(4)
		if s == nil {
			return
		}
		n := int(int32(binary.BigEndian.Uint32(s)))
		if n <= 0 {
			return
		}
		if n > len(r.b)-r.off || et == TagEnd {
			r.fail(fmt.Errorf("list of %d elements needs more than the %d bytes left", n, len(r.b)-r.off))
			return
		}
		if sz := fixedSize(et); sz > 0 {
			r.need(n * sz)
			return
		}
		for i := 0; i < n && r.err == nil; i++ {
			r.skip(et, depth+1)
		}
	case TagCompound:
		for r.err == nil {
			tt := r.byte()
			if r.err != nil || tt == TagEnd {
				return
			}
			r.name()
			r.skip(tt, depth+1)
		}
	default:
		r.fail(fmt.Errorf("unknown Tag %#02x", t))
	}
}

// fixedSize 回傳固定大小標籤的位元組數,其餘為 0。
func fixedSize(t byte) int {
	switch t {
	case TagByte:
		return 1
	case TagShort:
		return 2
	case TagInt, TagFloat:
		return 4
	case TagLong, TagDouble:
		return 8
	}
	return 0
}

// Raw 略過目前的值並回傳它的原始位元組(指向原資料,不複製)與型別,
// 想把某個欄位原樣留下或交給反射的 Unmarshal 時用。
func (r *Reader) Raw() RawMessage {
	if r.err != nil || r.cur == 0 {
		return RawMessage{}
	}
	t, start := r.cur, r.off
	r.skipCur()
	if r.err != nil {
		return RawMessage{}
	}
	return RawMessage{Type: t, Data: r.b[start:r.off:r.off]}
}
