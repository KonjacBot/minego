package packet

import (
	"bytes"
	"testing"

	"github.com/KonjacBot/minego/v2/pkg/mc/nbt"
)

type benchSignText struct {
	Messages       []benchMsg `nbt:"messages"`
	Color          string     `nbt:"color"`
	HasGlowingText bool       `nbt:"has_glowing_text"`
}

type benchMsg struct {
	Text  string `nbt:"text"`
	Color string `nbt:"color,omitempty"`
}

type benchSign struct {
	ID        string `nbt:"id"`
	X, Y, Z   int32
	IsWaxed   bool          `nbt:"is_waxed"`
	FrontText benchSignText `nbt:"front_text"`
	BackText  benchSignText `nbt:"back_text"`
}

// benchSignNBT 是一個告示牌方塊實體的網路 NBT(根標籤沒有名字),方塊實體封包與區塊封包都是這個形狀。
func benchSignNBT(tb testing.TB) []byte {
	tb.Helper()
	text := benchSignText{
		Messages: []benchMsg{{Text: "蒟蒻商店"}, {Text: "鑽石 x1"}, {Text: "$100"}, {Text: ""}},
		Color:    "black",
	}
	var buf bytes.Buffer
	enc := nbt.NewEncoder(&buf)
	enc.NetworkFormat(true)
	if err := enc.Encode(benchSign{ID: "minecraft:sign", X: 100, Y: 64, Z: -200, FrontText: text, BackText: text}, ""); err != nil {
		tb.Fatal(err)
	}
	return buf.Bytes()
}

// BenchmarkReadRawNBT 是區塊方塊實體、物品元件(custom_data 等)讀成 nbt.RawMessage 的熱路徑。
func BenchmarkReadRawNBT(b *testing.B) {
	data := benchSignNBT(b)
	var raw nbt.RawMessage
	b.ReportAllocs()
	b.SetBytes(int64(len(data)))
	for b.Loop() {
		r := bytes.NewReader(data)
		if _, err := NBT(&raw).ReadFrom(r); err != nil {
			b.Fatal(err)
		}
	}
}
