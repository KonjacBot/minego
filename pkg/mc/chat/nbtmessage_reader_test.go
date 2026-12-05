package chat

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/KonjacBot/minego/v3/pkg/mc/nbt"
	pk "github.com/KonjacBot/minego/v3/pkg/mc/net/packet"
)

// reflectDecode 是改用 nbt.Reader 之前的解碼方式(反射),拿來對照新版逐欄位相同。
func reflectDecode(t *testing.T, data []byte) (Message, error) {
	t.Helper()
	var m Message
	d := nbt.NewDecoder(bytes.NewReader(data))
	d.NetworkFormat(true)
	var err error
	switch data[0] {
	case nbt.TagString:
		_, err = d.Decode(&m.Text)
	case nbt.TagCompound:
		_, err = d.Decode((*rawMsgStruct)(&m))
	case nbt.TagList:
		_, err = d.Decode(&m.Extra)
	}
	return m, err
}

func TestMessageReaderMatchesReflect(t *testing.T) {
	enc := func(v any) []byte {
		var b bytes.Buffer
		e := nbt.NewEncoder(&b)
		e.NetworkFormat(true)
		if err := e.Encode(v, ""); err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}
	tests := []struct {
		name string
		data []byte
	}{
		{"plain string", enc("hello")},
		{"text", enc(Text("hello"))},
		{"styled", enc(Message{Text: "x", Bold: true, Italic: true, UnderLined: true, StrikeThrough: true, Obfuscated: true, Font: "f", Color: Red, Insertion: "ins"})},
		{"extra", enc(Message{Text: "a", Extra: []Message{{Text: "b", Color: Gold}, {Text: "c", Extra: []Message{{Text: "d"}}}}})},
		{"empty extra", enc(map[string]any{"text": "a", "extra": []Message{}})},
		{"legacy click", enc(Message{Text: "a", ClickEvent: RunCommand("/home")})},
		{"click_event", enc(Message{Text: "a", Click: &Click{Action: "change_page", Page: 3}})},
		{"click url", enc(Message{Text: "a", Click: &Click{Action: "open_url", URL: "https://example.com"}})},
		{"hoverEvent", enc(Message{Text: "a", HoverEvent: &HoverEvent{Action: "show_text", Contents: "tip", Value: Text("tip")}})},
		{"hover_event", enc(Message{Text: "a", Hover: &Hover{Action: "show_item", ID: "minecraft:stone", Count: 2, Components: map[string]any{"minecraft:damage": int32(4)}}})},
		{"translate args as components", enc(TranslateMsg("chat.type.text", Text("a"), Text("b")))},
		{"translate string args", enc(map[string]any{"translate": "k", "with": []string{"a", "b"}})},
		{"translate int args", enc(map[string]any{"translate": "k", "with": []int32{1, 2}})},
		{"translate long list args", enc(map[string]any{"translate": "k", "with": []int64{1, 2}})},
		{"unknown fields", enc(map[string]any{"text": "a", "shadow_color": []int32{1, 2, 3, 4}, "other": map[string]any{"z": "y"}})},
		{"list root", enc([]Message{Text("a"), Text("b")})},
		{"empty list root", enc([]Message{})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want, wantErr := reflectDecode(t, tt.data)
			var got Message
			n, err := pk.NBT(&got).ReadFrom(bytes.NewReader(tt.data))
			if (err != nil) != (wantErr != nil) {
				t.Fatalf("error = %v, reflect decoder gave %v", err, wantErr)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("Reader decode differs from reflect decode\n got %+v\nwant %+v", got, want)
			}
			if err == nil && n != int64(len(tt.data)) {
				t.Errorf("consumed %d bytes, want %d", n, len(tt.data))
			}
		})
	}
}

func TestMessageReaderKeepsFollowingFields(t *testing.T) {
	var buf bytes.Buffer
	m := Message{Text: "a", Extra: []Message{Text("b")}}
	if _, err := m.WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	buf.Write([]byte{0x2a, 0x2b})
	r := bytes.NewReader(buf.Bytes())
	var got Message
	if _, err := got.ReadFrom(r); err != nil {
		t.Fatal(err)
	}
	if rest := r.Len(); rest != 2 {
		t.Fatalf("%d bytes left after the message, want 2", rest)
	}
}

func TestMessageReaderRejectsGarbage(t *testing.T) {
	for _, data := range [][]byte{
		{nbt.TagInt, 0, 0, 0, 1},
		{nbt.TagCompound, nbt.TagInt, 0, 4, 't', 'e', 'x', 't', 0, 0, 0, 1, 0},
		{nbt.TagCompound, nbt.TagString, 0, 4, 't', 'e', 'x', 't', 0, 9, 'x'},
	} {
		var m Message
		if _, err := pk.NBT(&m).ReadFrom(bytes.NewReader(data)); err == nil {
			t.Errorf("%x decoded without an error", data)
		}
	}
}
