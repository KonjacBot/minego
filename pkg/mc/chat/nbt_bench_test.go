package chat

import (
	"bytes"
	"testing"

	pk "github.com/KonjacBot/minego/v3/pkg/mc/net/packet"
)

func benchMessageNBT(tb testing.TB) []byte {
	tb.Helper()
	m := Message{Text: "[系統] ", Color: Yellow, Extra: []Message{
		{Text: "玩家 ", Color: White},
		{Text: "蒟蒻", Bold: true, Color: Green, Click: &Click{Action: "suggest_command", Command: "/msg 蒟蒻 "}},
		{Text: " 加入了遊戲", Color: White},
	}}
	var buf bytes.Buffer
	if _, err := pk.NBT(&m).WriteTo(&buf); err != nil {
		tb.Fatal(err)
	}
	return buf.Bytes()
}

// BenchmarkMessageReadNBT 是系統聊天、物品名稱與說明、地圖圖示名稱讀成 Message 的熱路徑。
func BenchmarkMessageReadNBT(b *testing.B) {
	data := benchMessageNBT(b)
	b.ReportAllocs()
	b.SetBytes(int64(len(data)))
	for b.Loop() {
		var m Message
		if _, err := m.ReadFrom(bytes.NewReader(data)); err != nil {
			b.Fatal(err)
		}
	}
}
