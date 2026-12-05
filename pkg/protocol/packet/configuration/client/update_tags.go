package client

import (
	"github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"

	"github.com/KonjacBot/minego/v3/pkg/protocol/packet/game/client"
)

type ConfigUpdateTags struct {
	client.UpdateTags
}

func (*ConfigUpdateTags) PacketID() packetid.ClientboundPacketID {
	return packetid.ClientboundConfigUpdateTags
}

func init() {
	registerPacket(packetid.ClientboundConfigUpdateTags, func() ClientboundPacket {
		return &ConfigUpdateTags{}
	})
}
