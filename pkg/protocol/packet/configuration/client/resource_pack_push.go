package client

import (
	"github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"

	"github.com/KonjacBot/minego/v3/pkg/protocol/packet/game/client"
)

type ConfigResourcePackPush struct {
	client.AddResourcePack
}

func (*ConfigResourcePackPush) PacketID() packetid.ClientboundPacketID {
	return packetid.ClientboundConfigResourcePackPush
}

func init() {
	registerPacket(packetid.ClientboundConfigResourcePackPush, func() ClientboundPacket {
		return &ConfigResourcePackPush{}
	})
}
