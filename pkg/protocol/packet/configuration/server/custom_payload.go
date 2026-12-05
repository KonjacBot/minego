package server

import (
	"github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"

	"github.com/KonjacBot/minego/v3/pkg/protocol/packet/game/server"
)

type ConfigCustomPayload struct {
	server.CustomPayload
}

func (*ConfigCustomPayload) PacketID() packetid.ServerboundPacketID {
	return packetid.ServerboundConfigCustomPayload
}

func init() {
	registerPacket(packetid.ServerboundConfigCustomPayload, func() ServerboundPacket {
		return &ConfigCustomPayload{}
	})
}
