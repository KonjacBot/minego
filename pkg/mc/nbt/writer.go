package nbt

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

// Writer 不用反射、直接把 NBT 附加到一個位元組切片上。複合標籤用 Compound 開、End 關,
// 清單用 List 宣告型別與個數、寫滿個數就自動結束;清單元素的名字參數被忽略(傳 "" 即可)。
//
//	w := nbt.NewWriter(nil, true)
//	w.Compound("")
//	w.String("id", "minecraft:sign")
//	w.Bool("is_waxed", false)
//	w.End()
//	data, err := w.Bytes(), w.Err()
//
// 錯誤是黏著的,最後看一次 Err。
type Writer struct {
	b       []byte
	network bool
	err     error
	stack   []frame
}

// frame 是一個還沒結束的容器:複合標籤(elem 為 0)或清單(還要寫 left 個 elem 型別的元素)。
type frame struct {
	elem byte
	left int
}

// NewWriter 回傳附加到 dst 後面的寫入器。networkFormat 為真時根標籤沒有名字(1.20.2 之後的網路封包)。
func NewWriter(dst []byte, networkFormat bool) *Writer {
	return &Writer{b: dst, network: networkFormat}
}

// Bytes 回傳目前寫出的位元組。
func (w *Writer) Bytes() []byte { return w.b }

// Err 回傳第一個寫入錯誤(型別不符、清單個數不對、沒關的容器…)。
func (w *Writer) Err() error {
	if w.err == nil && len(w.stack) > 0 {
		return errors.New("nbt: Writer has unclosed compound or list")
	}
	return w.err
}

func (w *Writer) fail(err error) {
	if w.err == nil {
		w.err = err
	}
}

// head 寫出一個值的標籤開頭(型別與名字);在清單裡只檢查型別並計數。
func (w *Writer) head(t byte, name string) {
	if w.err != nil {
		return
	}
	if n := len(w.stack); n > 0 && w.stack[n-1].elem != 0 {
		top := &w.stack[n-1]
		if top.elem != t {
			w.fail(fmt.Errorf("nbt: list of %#02x got a %#02x element", top.elem, t))
			return
		}
		if top.left == 0 {
			w.fail(errors.New("nbt: more list elements than declared"))
			return
		}
		top.left--
		return
	}
	w.b = append(w.b, t)
	if len(w.stack) == 0 && w.network {
		return
	}
	if len(name) > math.MaxUint16 {
		w.fail(errors.New("nbt: name too long"))
		return
	}
	w.b = binary.BigEndian.AppendUint16(w.b, uint16(len(name)))
	w.b = append(w.b, name...)
}

// done 在清單元素寫完後,把寫滿的清單從堆疊拿掉(可能一路往上)。
func (w *Writer) done() {
	for n := len(w.stack); n > 0; n = len(w.stack) {
		top := w.stack[n-1]
		if top.elem == 0 || top.left > 0 {
			return
		}
		w.stack = w.stack[:n-1]
	}
}

func (w *Writer) Byte(name string, v int8) {
	w.head(TagByte, name)
	w.b = append(w.b, byte(v))
	w.done()
}

func (w *Writer) Bool(name string, v bool) {
	var b int8
	if v {
		b = 1
	}
	w.Byte(name, b)
}

func (w *Writer) Short(name string, v int16) {
	w.head(TagShort, name)
	w.b = binary.BigEndian.AppendUint16(w.b, uint16(v))
	w.done()
}

func (w *Writer) Int(name string, v int32) {
	w.head(TagInt, name)
	w.b = binary.BigEndian.AppendUint32(w.b, uint32(v))
	w.done()
}

func (w *Writer) Long(name string, v int64) {
	w.head(TagLong, name)
	w.b = binary.BigEndian.AppendUint64(w.b, uint64(v))
	w.done()
}

func (w *Writer) Float(name string, v float32) {
	w.head(TagFloat, name)
	w.b = binary.BigEndian.AppendUint32(w.b, math.Float32bits(v))
	w.done()
}

func (w *Writer) Double(name string, v float64) {
	w.head(TagDouble, name)
	w.b = binary.BigEndian.AppendUint64(w.b, math.Float64bits(v))
	w.done()
}

// String 寫出字串。Go 的 UTF-8 對基本多文種平面外的字元與 Java 的 modified UTF-8 不同,
// 與 Encoder 一致,這裡照 UTF-8 原樣寫。
func (w *Writer) String(name, v string) {
	w.head(TagString, name)
	if len(v) > math.MaxUint16 {
		w.fail(errors.New("nbt: string too long"))
		return
	}
	w.b = binary.BigEndian.AppendUint16(w.b, uint16(len(v)))
	w.b = append(w.b, v...)
	w.done()
}

func (w *Writer) ByteArray(name string, v []byte) {
	w.head(TagByteArray, name)
	w.b = binary.BigEndian.AppendUint32(w.b, uint32(len(v)))
	w.b = append(w.b, v...)
	w.done()
}

func (w *Writer) IntArray(name string, v []int32) {
	w.head(TagIntArray, name)
	w.b = binary.BigEndian.AppendUint32(w.b, uint32(len(v)))
	for _, x := range v {
		w.b = binary.BigEndian.AppendUint32(w.b, uint32(x))
	}
	w.done()
}

func (w *Writer) LongArray(name string, v []int64) {
	w.head(TagLongArray, name)
	w.b = binary.BigEndian.AppendUint32(w.b, uint32(len(v)))
	for _, x := range v {
		w.b = binary.BigEndian.AppendUint64(w.b, uint64(x))
	}
	w.done()
}

// Raw 寫入一段已經編好的值(例如 RawMessage)。
func (w *Writer) Raw(name string, m RawMessage) {
	if m.Type == TagEnd {
		w.fail(errors.New("nbt: cannot write a TagEnd value"))
		return
	}
	w.head(m.Type, name)
	w.b = append(w.b, m.Data...)
	w.done()
}

// Compound 開始一個複合標籤,之後寫它的欄位,最後呼叫 End。
func (w *Writer) Compound(name string) {
	w.head(TagCompound, name)
	if w.err == nil {
		w.stack = append(w.stack, frame{})
	}
}

// List 開始一個型別為 elem、共 n 個元素的清單;元素寫滿 n 個後自動結束(n 為 0 時立刻結束)。
func (w *Writer) List(name string, elem byte, n int) {
	w.head(TagList, name)
	if w.err != nil {
		return
	}
	if n < 0 || (n > 0 && elem == TagEnd) {
		w.fail(fmt.Errorf("nbt: bad list of %d elements of %#02x", n, elem))
		return
	}
	if n == 0 {
		elem = TagEnd
	}
	w.b = append(w.b, elem)
	w.b = binary.BigEndian.AppendUint32(w.b, uint32(n))
	if n > 0 {
		w.stack = append(w.stack, frame{elem: elem, left: n})
		return
	}
	w.done()
}

// End 結束最近一個複合標籤。
func (w *Writer) End() {
	if w.err != nil {
		return
	}
	n := len(w.stack)
	if n == 0 || w.stack[n-1].elem != 0 {
		w.fail(errors.New("nbt: End without an open compound"))
		return
	}
	w.stack = w.stack[:n-1]
	w.b = append(w.b, TagEnd)
	w.done()
}
