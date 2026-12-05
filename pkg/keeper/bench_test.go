package keeper

import (
	"bytes"
	"testing"

	"github.com/google/uuid"

	"github.com/KonjacBot/minego/v2/pkg/mc/data/packetid"
	"github.com/KonjacBot/minego/v2/pkg/mc/level/item"
	pk "github.com/KonjacBot/minego/v2/pkg/mc/net/packet"
	_ "github.com/KonjacBot/minego/v2/pkg/protocol/component"
	"github.com/KonjacBot/minego/v2/pkg/protocol/packet/game/client"
	"github.com/KonjacBot/minego/v2/pkg/protocol/slot"
)

func benchSlot(i int) slot.Slot {
	if i%3 == 0 {
		return slot.Slot{}
	}
	s := slot.Slot{Count: int32(i%64 + 1), ItemID: item.ID(100 + i), AddComponent: map[int32]slot.Component{}}
	for _, id := range []int{1, 3, 13} {
		s.AddComponent[int32(id)] = slot.ComponentFromID(id)
	}
	return s
}

// What the relay does for every packet it forwards: work out what to remember.
// The snapshot keeps the server's bytes, so only the extents of fields are
// needed, not their values.
func BenchmarkKeeperState(b *testing.B) {
	slots := make([]slot.Slot, 46)
	for i := range slots {
		slots[i] = benchSlot(i)
	}
	content := pk.Marshal(packetid.ClientboundContainerSetContent, &client.SetContainerContent{WindowID: 0, StateID: 3, Slots: slots, CarriedItem: benchSlot(1)})

	players := map[uuid.UUID][]client.PlayerInfo{}
	for i := range 20 {
		players[uuid.New()] = []client.PlayerInfo{
			&client.PlayerInfoAddPlayer{Name: "player" + string(rune('a'+i))},
			&client.PlayerInfoUpdateLatency{Ping: int32(i)},
			&client.PlayerInfoUpdateListed{Listed: true},
		}
	}
	var buf bytes.Buffer
	if _, err := (client.PlayerInfoUpdate{Players: players}).WriteTo(&buf); err != nil {
		b.Fatal(err)
	}
	info := pk.Packet{ID: int32(packetid.ClientboundPlayerInfoUpdate), Data: buf.Bytes()}

	spawn := pk.Marshal(packetid.ClientboundAddEntity, &client.AddEntity{ID: 77, X: 1, Y: 2, Z: 3})
	move := pk.Marshal(packetid.ClientboundMoveEntityPosRot, &client.UpdateEntityPositionAndRotation{EntityID: 77, DeltaX: 5, DeltaY: 1, DeltaZ: -3, Yaw: 4, Pitch: 2, OnGround: true})

	for name, p := range map[string]pk.Packet{"ContainerSetContent": content, "PlayerInfoUpdate": info, "MoveEntity": move} {
		b.Run(name, func(b *testing.B) {
			s := newState()
			if err := s.fromServer(spawn); err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			b.SetBytes(int64(len(p.Data)))
			for b.Loop() {
				if err := s.fromServer(p); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
