package client

import (
	"github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"

	"github.com/KonjacBot/minego/v3/pkg/protocol/packet/game/client"
)

type ConfigShowDialog struct {
	client.ShowDialog
}

func (*ConfigShowDialog) PacketID() packetid.ClientboundPacketID {
	return packetid.ClientboundConfigShowDialog
}

func init() {
	registerPacket(packetid.ClientboundConfigShowDialog, func() ClientboundPacket {
		return &ConfigShowDialog{}
	})
}
