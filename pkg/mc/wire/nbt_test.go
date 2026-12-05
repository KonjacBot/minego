package wire_test

import (
	"bytes"
	"testing"

	"github.com/KonjacBot/minego/v2/pkg/mc/chat"
	"github.com/KonjacBot/minego/v2/pkg/mc/nbt"
	pk "github.com/KonjacBot/minego/v2/pkg/mc/net/packet"
	"github.com/KonjacBot/minego/v2/pkg/mc/wire"
)

func TestReaderNBT(t *testing.T) {
	type plain struct {
		A int32  `nbt:"a"`
		B string `nbt:"b"`
	}
	var buf bytes.Buffer
	if _, err := pk.NBT(&plain{A: 7, B: "x"}).WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	structBytes := append([]byte{}, buf.Bytes()...)
	buf.Reset()
	msg := chat.Message{Text: "hi", Bold: true, Extra: []chat.Message{{Text: "there"}}}
	if _, err := pk.NBT(&msg).WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	msgBytes := buf.Bytes()
	trailer := []byte{0xAA, 0xBB}

	for _, stream := range []bool{false, true} {
		reader := func(b []byte) *wire.Reader {
			b = append(append([]byte{}, b...), trailer...)
			if stream {
				return wire.NewStreamReader(bytes.NewReader(b))
			}
			return wire.NewReader(b)
		}
		t.Run("struct", func(t *testing.T) {
			r := reader(structBytes)
			var got plain
			r.NBT(&got, false)
			if r.Err() != nil || got != (plain{7, "x"}) || r.Uint8() != 0xAA {
				t.Fatalf("got %+v err %v", got, r.Err())
			}
		})
		t.Run("message", func(t *testing.T) {
			r := reader(msgBytes)
			var got chat.Message
			r.NBT(&got, false)
			if r.Err() != nil || got.Text != "hi" || !got.Bold || len(got.Extra) != 1 || got.Extra[0].Text != "there" || r.Uint8() != 0xAA {
				t.Fatalf("got %+v err %v", got, r.Err())
			}
		})
		t.Run("raw", func(t *testing.T) {
			r := reader(msgBytes)
			var got nbt.RawMessage
			r.NBT(&got, false)
			if r.Err() != nil || got.Type != nbt.TagCompound || !bytes.Equal(got.Data, msgBytes[1:]) || r.Uint8() != 0xAA {
				t.Fatalf("got %+v err %v", got, r.Err())
			}
		})
		t.Run("end", func(t *testing.T) {
			r := reader([]byte{nbt.TagEnd})
			got := plain{A: 1}
			r.NBT(&got, false)
			if r.Err() != nil || got.A != 1 || r.Uint8() != 0xAA {
				t.Fatalf("got %+v err %v", got, r.Err())
			}
		})
	}
}
