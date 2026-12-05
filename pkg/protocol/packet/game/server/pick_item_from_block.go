package server

import (
	"github.com/KonjacBot/minego/v2/pkg/mc/data/packetid"
	pk "github.com/KonjacBot/minego/v2/pkg/mc/net/packet"
)

//codec:gen
type PickItemFromBlock struct {
	Location    pk.Position
	IncludeData bool
}

func (*PickItemFromBlock) PacketID() packetid.ServerboundPacketID {
	return packetid.ServerboundPickItemFromBlock
}

func init() {
	registerPacket(packetid.ServerboundPickItemFromBlock, func() ServerboundPacket {
		return &PickItemFromBlock{}
	})
}
