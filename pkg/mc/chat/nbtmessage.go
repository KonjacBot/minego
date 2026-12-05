package chat

import (
	"bytes"
	"errors"
	"io"
	"strconv"

	"github.com/KonjacBot/minego/v2/pkg/mc/nbt"
	pk "github.com/KonjacBot/minego/v2/pkg/mc/net/packet"
)

// ReadFrom decode Message in a Text component
func (m *Message) ReadFrom(r io.Reader) (int64, error) {
	return pk.NBT(m).ReadFrom(r)
}

// WriteTo encode Message into a Text component
func (m Message) WriteTo(w io.Writer) (int64, error) {
	return pk.NBT(&m).WriteTo(w)
}

func (m Message) TagType() byte {
	return nbt.TagCompound
}

func (m Message) MarshalNBT(w io.Writer) error {
	var encoded bytes.Buffer
	encoder := nbt.NewEncoder(&encoded)
	encoder.NetworkFormat(true)
	var err error
	if m.Translate != "" {
		err = encoder.Encode(translateMsg(m), "")
	} else {
		err = encoder.Encode(rawMsgStruct(m), "")
	}
	if err != nil {
		return err
	}
	data := encoded.Bytes()
	if len(data) == 0 || data[0] != m.TagType() {
		return errors.New("chat message did not encode as an NBT compound")
	}
	_, err = w.Write(data[1:])
	return err
}

// UnmarshalNBT 走 nbt.Reader,不經過反射;封包欄位是記憶體讀取器時連位元組都不複製。
func (m *Message) UnmarshalNBT(tagType byte, r nbt.DecoderReader) error {
	switch tagType {
	case nbt.TagString, nbt.TagCompound, nbt.TagList:
		return nbt.DecodeWith(tagType, r, m.DecodeNBT)
	default:
		return errors.New("unknown chat message type: '" + strconv.FormatUint(uint64(tagType), 16) + "'")
	}
}

// DecodeNBT 讀聊天元件:純字串、複合標籤、或(第一個元素當本文、其餘當 extra 之外的)元件清單的原樣欄位。
// 欄位與反射版(rawMsgStruct)逐一對應;很少見的 hoverEvent、hover_event 交給反射,
// 其餘欄位直接讀。
func (m *Message) DecodeNBT(r *nbt.Reader) error {
	switch r.Type() {
	case nbt.TagString:
		m.Text = r.String()
	case nbt.TagList:
		return m.decodeExtra(r)
	case nbt.TagCompound:
		for f := range r.Fields() {
			switch {
			case f.Is("text"):
				m.Text = r.String()
			case f.Is("bold"):
				m.Bold = r.Bool()
			case f.Is("italic"):
				m.Italic = r.Bool()
			case f.Is("underlined"):
				m.UnderLined = r.Bool()
			case f.Is("strikethrough"):
				m.StrikeThrough = r.Bool()
			case f.Is("obfuscated"):
				m.Obfuscated = r.Bool()
			case f.Is("font"):
				m.Font = r.String()
			case f.Is("color"):
				m.Color = r.String()
			case f.Is("insertion"):
				m.Insertion = r.String()
			case f.Is("translate"):
				m.Translate = r.String()
			case f.Is("clickEvent"):
				if f.Type != nbt.TagCompound {
					return errors.New("clickEvent is not a compound")
				}
				m.ClickEvent = new(ClickEvent)
				for g := range r.Fields() {
					switch {
					case g.Is("action"):
						m.ClickEvent.Action = r.String()
					case g.Is("value"):
						m.ClickEvent.Value = r.String()
					}
				}
			case f.Is("click_event"):
				if f.Type != nbt.TagCompound {
					return errors.New("click_event is not a compound")
				}
				m.Click = new(Click)
				for g := range r.Fields() {
					switch {
					case g.Is("action"):
						m.Click.Action = r.String()
					case g.Is("command"):
						m.Click.Command = r.String()
					case g.Is("url"):
						m.Click.URL = r.String()
					case g.Is("value"):
						m.Click.Value = r.String()
					case g.Is("page"):
						m.Click.Page = r.Int()
					}
				}
			case f.Is("hoverEvent"):
				if f.Type != nbt.TagCompound {
					return errors.New("hoverEvent is not a compound")
				}
				m.HoverEvent = new(HoverEvent)
				if err := r.Raw().Unmarshal(m.HoverEvent); err != nil {
					return err
				}
			case f.Is("hover_event"):
				if f.Type != nbt.TagCompound {
					return errors.New("hover_event is not a compound")
				}
				m.Hover = new(Hover)
				if err := r.Raw().Unmarshal(m.Hover); err != nil {
					return err
				}
			case f.Is("with"):
				m.With = nil
				if err := m.With.DecodeNBT(r); err != nil {
					return err
				}
			case f.Is("extra"):
				if err := m.decodeExtra(r); err != nil {
					return err
				}
			}
		}
	default:
		return errors.New("unknown chat message type: '" + strconv.FormatUint(uint64(r.Type()), 16) + "'")
	}
	return r.Err()
}

// decodeExtra 讀一個元件清單進 m.Extra。
func (m *Message) decodeExtra(r *nbt.Reader) error {
	n, _, elems := r.List()
	m.Extra = make([]Message, n)
	for i := range elems {
		if err := m.Extra[i].DecodeNBT(r); err != nil {
			return err
		}
	}
	return r.Err()
}

func (t *TranslateArgs) UnmarshalNBT(tagType byte, r nbt.DecoderReader) error {
	return nbt.DecodeWith(tagType, r, t.DecodeNBT)
}

// DecodeNBT 讀翻譯參數:元件清單、原始型別清單(1.26 起參數可以是數字、布林或字串),
// 或數字陣列(轉成十進位字串)。
func (t *TranslateArgs) DecodeNBT(r *nbt.Reader) error {
	switch r.Type() {
	case nbt.TagList:
		n, elem, elems := r.List()
		switch elem {
		case nbt.TagList, nbt.TagCompound:
			for range elems {
				var m Message
				if err := m.DecodeNBT(r); err != nil {
					return err
				}
				*t = append(*t, m)
			}
		case nbt.TagEnd, nbt.TagByte, nbt.TagShort, nbt.TagInt, nbt.TagLong, nbt.TagFloat, nbt.TagDouble, nbt.TagString:
			for range elems {
				switch elem {
				case nbt.TagByte:
					*t = append(*t, r.Byte())
				case nbt.TagShort:
					*t = append(*t, r.Short())
				case nbt.TagInt:
					*t = append(*t, r.Int())
				case nbt.TagLong:
					*t = append(*t, r.Long())
				case nbt.TagFloat:
					*t = append(*t, r.Float())
				case nbt.TagDouble:
					*t = append(*t, r.Double())
				case nbt.TagString:
					*t = append(*t, r.String())
				}
			}
		default:
			return errors.New("unknown translation arg list type: '" + strconv.FormatUint(uint64(elem), 16) + "'")
		}
		_ = n
	case nbt.TagByteArray:
		for _, v := range r.ByteArray() {
			*t = append(*t, strconv.FormatInt(int64(int8(v)), 10))
		}
	case nbt.TagIntArray:
		for _, v := range r.IntArray(nil) {
			*t = append(*t, strconv.FormatInt(int64(v), 10))
		}
	case nbt.TagLongArray:
		for _, v := range r.LongArray(nil) {
			*t = append(*t, strconv.FormatInt(v, 10))
		}
	default:
		return errors.New("unknown translation args type: '" + strconv.FormatUint(uint64(r.Type()), 16) + "'")
	}
	return r.Err()
}
