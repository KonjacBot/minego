package client_test

import (
	"bytes"
	"testing"

	pk "github.com/KonjacBot/minego/v2/pkg/mc/net/packet"
	"github.com/KonjacBot/minego/v2/pkg/mc/wire"
	"github.com/KonjacBot/minego/v2/pkg/protocol/packet/game/client"
)

// benchPackets are typical high-volume play packets: tiny fixed-size movement,
// nested arrays, and a string-heavy login.
func benchPackets() map[string]client.ClientboundPacket {
	attrs := make([]client.Attribute, 8)
	for i := range attrs {
		attrs[i] = client.Attribute{Id: int32(i), Value: 1.5, Modifiers: []client.AttributeModifier{
			{Id: "minecraft:sprinting", Amount: 0.3, Operation: 2},
			{Id: "minecraft:base", Amount: 1, Operation: 0},
		}}
	}
	stats := make([]client.StatsData, 40)
	for i := range stats {
		stats[i] = client.StatsData{CategoryID: int32(i % 8), StatID: int32(i), Value: int32(i * 1000)}
	}
	return map[string]client.ClientboundPacket{
		"MovePosRot": &client.UpdateEntityPositionAndRotation{EntityID: 4242, DeltaX: 12, DeltaY: -3, DeltaZ: 40, Yaw: 17, Pitch: 3, OnGround: true},
		"AddEntity":  &client.AddEntity{ID: 9001, Type: 5, X: 100.5, Y: 64, Z: -33.25, Pitch: 1, Yaw: 2, HeadYaw: 3, Data: 7},
		"Attributes": &client.UpdateAttributes{EntityID: 1, Attributes: attrs},
		"AwardStats": &client.AwardStats{Stats: stats},
		"Login": &client.Login{PlayerID: 12, Levels: []string{"minecraft:overworld", "minecraft:the_nether", "minecraft:the_end"}, MaxPlayers: 100, ChunkRadius: 12, SimulationDistance: 10,
			CommonPlayerSpawnInfo: client.CommonPlayerSpawnInfo{DimensionType: 0, Dimension: "minecraft:overworld", Seed: 123456789}},
	}
}

func BenchmarkPacketDecode(b *testing.B) {
	for name, p := range benchPackets() {
		var buf bytes.Buffer
		if _, err := p.WriteTo(&buf); err != nil {
			b.Fatal(err)
		}
		data := buf.Bytes()
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(data)))
			var r bytes.Reader
			for b.Loop() {
				r.Reset(data)
				pkt := client.ClientboundPackets[p.PacketID()]()
				if _, err := pkt.ReadFrom(&r); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkPacketEncode(b *testing.B) {
	for name, p := range benchPackets() {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			var buf bytes.Buffer
			for b.Loop() {
				buf.Reset()
				if _, err := p.WriteTo(&buf); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkPacketDecodeWire(b *testing.B) {
	for name, p := range benchPackets() {
		data, err := wire.Marshal(p.(wire.Encoder))
		if err != nil {
			b.Fatal(err)
		}
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(data)))
			var r wire.Reader
			for b.Loop() {
				r.Reset(data)
				pkt := client.ClientboundPackets[p.PacketID()]()
				pkt.(wire.Decoder).Decode(&r)
				if r.Err() != nil {
					b.Fatal(r.Err())
				}
			}
		})
	}
}

func BenchmarkPacketEncodeWire(b *testing.B) {
	for name, p := range benchPackets() {
		e := p.(wire.Encoder)
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			w := wire.NewWriter(e.Len())
			for b.Loop() {
				w.Reset()
				e.Encode(w)
			}
		})
	}
}

func BenchmarkPacketMarshal(b *testing.B) {
	for name, p := range benchPackets() {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_ = pk.Marshal(p.PacketID(), p)
			}
		})
	}
}
