package nbt

import (
	"bytes"
	"io"
	"sync"
)

// Decodable 是手寫(或生成)的、不用反射的解碼:型別自己用 Reader 把欄位讀出來。
// Unmarshal、Decoder.Decode、RawMessage.Unmarshal 看到目標(或巢狀在 struct、slice 裡的欄位)
// 實作它就直接呼叫,不走反射;沒實作的型別行為完全不變。
//
// DecodeNBT 收到的 Reader 站在該值的開頭,不必讀完(沒讀的部分會被略過);
// 不要在 DecodeNBT 回傳後繼續持有 Reader 或它回傳的 []byte。
type Decodable interface {
	DecodeNBT(r *Reader) error
}

// Encodable 是手寫的、不用反射的編碼:型別用 Writer 把自己寫成一個具名值(清單元素時名字被忽略)。
// Marshal 與 Encoder.Encode 在頂層看到它就直接呼叫。
type Encodable interface {
	EncodeNBT(w *Writer, name string) error
}

// decodableUnmarshaler 讓 Decodable 走既有的 Unmarshaler 路徑。
type decodableUnmarshaler struct{ d Decodable }

func (u decodableUnmarshaler) UnmarshalNBT(tagType byte, r DecoderReader) error {
	return DecodeWith(tagType, r, u.d.DecodeNBT)
}

var readerPool = sync.Pool{New: func() any { return new(Reader) }}

// DecodeWith 是給實作 Unmarshaler 的型別用的橋:r 剛讀完一個型別為 tagType 的標籤開頭,
// DecodeWith 讓 fn 用 Reader 讀這個值,再把 r 推進到值的結尾。
//
// r 是 *bytes.Reader 或 *bytes.Buffer(封包欄位都是)時直接走底層記憶體,不複製;
// 其他讀取器先把這個值的位元組讀進暫存區。fn 沒讀完的部分會被略過。
// fn 回傳後不可再持有 Reader 或它給出的 []byte。
func DecodeWith(tagType byte, r DecoderReader, fn func(*Reader) error) error {
	if tagType == TagEnd {
		return ErrEND
	}
	rd := readerPool.Get().(*Reader)
	defer func() {
		*rd = Reader{}
		readerPool.Put(rd)
	}()

	view, ok := viewOf(r)
	if !ok {
		var buf bytes.Buffer
		if err := NewDecoder(io.TeeReader(r, &buf)).rawRead(tagType); err != nil {
			return err
		}
		*rd = Reader{b: buf.Bytes(), cur: tagType}
		if err := fn(rd); err != nil {
			return err
		}
		rd.skipCur()
		return rd.err
	}

	*rd = Reader{b: view, cur: tagType}
	err := fn(rd)
	if err == nil {
		rd.skipCur()
		err = rd.err
	}
	if err != nil {
		return err
	}
	advance(r, rd.off)
	return nil
}

// sliceCapture 收下 bytes.Reader.WriteTo 一次寫出的剩餘位元組,借此在不複製的情況下看到底層記憶體。
type sliceCapture struct{ b []byte }

func (c *sliceCapture) Write(p []byte) (int, error) {
	c.b = p
	return len(p), nil
}

var capturePool = sync.Pool{New: func() any { return new(sliceCapture) }}

// viewOf 回傳 r 還沒讀的位元組(指向底層記憶體),r 不是記憶體讀取器時 ok 為 false。
func viewOf(r DecoderReader) (view []byte, ok bool) {
	switch r := r.(type) {
	case *bytes.Reader:
		if r.Len() == 0 {
			return nil, true
		}
		// 複製 Reader 結構(共用同一段記憶體)再 WriteTo,呼叫端的讀取位置不動。
		c := *r
		sc := capturePool.Get().(*sliceCapture)
		_, _ = c.WriteTo(sc)
		view = sc.b
		sc.b = nil
		capturePool.Put(sc)
		return view, true
	case *bytes.Buffer:
		return r.Bytes(), true
	}
	return nil, false
}

func advance(r DecoderReader, n int) {
	switch r := r.(type) {
	case *bytes.Reader:
		_, _ = r.Seek(int64(n), io.SeekCurrent)
	case *bytes.Buffer:
		r.Next(n)
	}
}
