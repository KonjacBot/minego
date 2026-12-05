package nbt

import (
	"bytes"
	"errors"
	"io"
	"reflect"
	"strings"
)

// RawMessage stores the raw binary data of NBT.
// This is usable if you want to store an unknown NBT data and use it later.
//
// Notice that this struct doesn't store the root tag name.
//
// To convert RawMessage to valid NBT binary value:
// Encoder.Encode(RawMessage, Name) = []byte{ Type (1 byte) | n (2 byte) | Name (n byte) | Data}.
type RawMessage struct {
	Type byte
	Data []byte
}

func (m RawMessage) TagType() byte {
	return m.Type
}

func (m RawMessage) MarshalNBT(w io.Writer) error {
	_, err := w.Write(m.Data)
	return err
}

func (m *RawMessage) UnmarshalNBT(tagType byte, r DecoderReader) error {
	if tagType == TagEnd {
		return ErrEND
	}
	if view, ok := viewOf(r); ok {
		// 封包欄位走這條:在原記憶體上量出長度,只複製一次,不經過 Decoder。
		rd := Reader{b: view, cur: tagType}
		rd.skipCur()
		if rd.err != nil {
			return rd.err
		}
		m.Data = append(m.Data[:0], view[:rd.off]...)
		m.Type = tagType
		advance(r, rd.off)
		return nil
	}
	buf := bytes.NewBuffer(m.Data[:0])
	tee := io.TeeReader(r, buf)
	err := NewDecoder(tee).rawRead(tagType)
	if err != nil {
		return err
	}
	m.Type = tagType
	m.Data = buf.Bytes()
	return nil
}

// String converts the data into the SNBT(Stringified NBT) format.
// The output is valid for using in in-game command.
// Expect two exceptions:
// - Empty string "" if there is only a TagEnd in the NBT (aka: []byte{0}).
// - "<Invalid: $Err>" if the content is not valid NBT data.
func (m RawMessage) String() string {
	if m.Type == TagEnd {
		return ""
	}
	var snbt StringifiedMessage
	var sb strings.Builder
	r := bytes.NewReader(m.Data)
	d := NewDecoder(r)
	err := snbt.encode(d, &sb, m.Type)
	if err != nil {
		return "<Invalid: " + err.Error() + ">"
	}
	return sb.String()
}

// Unmarshal decode the data into v.
func (m RawMessage) Unmarshal(v any) error {
	if dv, ok := v.(Decodable); ok {
		return decodeRoot(dv, NewReader(m.Type, m.Data))
	}
	d := NewDecoder(bytes.NewReader(m.Data))
	val := reflect.ValueOf(v)
	if val.Kind() != reflect.Ptr {
		return errors.New("nbt: non-pointer passed to UnmarshalNBT")
	}
	return d.unmarshal(val, m.Type)
}

func (m RawMessage) UnmarshalDisallowUnknownField(v any) error {
	d := NewDecoder(bytes.NewReader(m.Data))
	d.DisallowUnknownFields()
	val := reflect.ValueOf(v)
	if val.Kind() != reflect.Ptr {
		return errors.New("nbt: non-pointer passed to UnmarshalNBT")
	}
	return d.unmarshal(val, m.Type)
}

// Reader 回傳站在這個值開頭的串流讀取器,Data 不會被複製。
func (m RawMessage) Reader() *Reader { return NewReader(m.Type, m.Data) }

// Get 沿著 path 一路往下找複合標籤的欄位,回傳那個欄位的值;任何一層不存在或不是複合標籤時 ok 為 false。
// 回傳的 Data 指向 m.Data,不複製。查一兩個欄位時比 Unmarshal 進 struct 便宜得多。
func (m RawMessage) Get(path ...string) (RawMessage, bool) {
	cur := m
	for _, name := range path {
		if cur.Type != TagCompound {
			return RawMessage{}, false
		}
		r := NewReader(cur.Type, cur.Data)
		var found RawMessage
		var ok bool
		for f := range r.Fields() {
			if f.Is(name) {
				found, ok = r.Raw(), true
				break
			}
		}
		if !ok || r.Err() != nil {
			return RawMessage{}, false
		}
		cur = found
	}
	return cur, true
}

// GetString 回傳 path 指到的字串欄位。
func (m RawMessage) GetString(path ...string) (string, bool) {
	v, ok := m.Get(path...)
	if !ok || v.Type != TagString {
		return "", false
	}
	r := v.Reader()
	s := r.String()
	return s, r.Err() == nil
}

// GetInt 回傳 path 指到的 TagInt 欄位。
func (m RawMessage) GetInt(path ...string) (int32, bool) {
	v, ok := m.Get(path...)
	if !ok || v.Type != TagInt {
		return 0, false
	}
	r := v.Reader()
	n := r.Int()
	return n, r.Err() == nil
}

// GetBool 回傳 path 指到的 TagByte 欄位(非零為真)。
func (m RawMessage) GetBool(path ...string) (bool, bool) {
	v, ok := m.Get(path...)
	if !ok || v.Type != TagByte {
		return false, false
	}
	r := v.Reader()
	b := r.Bool()
	return b, r.Err() == nil
}
