package client

import (
	"github.com/KonjacBot/minego/v2/pkg/mc/data/packetid"
	pk "github.com/KonjacBot/minego/v2/pkg/mc/net/packet"
)

type ClientboundPacket interface {
	pk.Field
	PacketID() packetid.ClientboundPacketID
}

type packetCreator func() ClientboundPacket

var ClientboundPackets = make(map[packetid.ClientboundPacketID]packetCreator)

func registerPacket(id packetid.ClientboundPacketID, creator packetCreator) {
	ClientboundPackets[id] = creator
}
