package server

import (
	"github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"

	"github.com/KonjacBot/minego/v3/pkg/protocol/packet/game/server"
)

type ConfigClientInformation struct {
	server.ClientInformation
}

func (*ConfigClientInformation) PacketID() packetid.ServerboundPacketID {
	return packetid.ServerboundConfigClientInformation
}

func init() {
	registerPacket(packetid.ServerboundConfigClientInformation, func() ServerboundPacket {
		return &ConfigClientInformation{}
	})
}
