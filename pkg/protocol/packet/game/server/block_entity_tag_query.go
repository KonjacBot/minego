package server

import (
	"github.com/KonjacBot/minego/v2/pkg/mc/data/packetid"
	pk "github.com/KonjacBot/minego/v2/pkg/mc/net/packet"
)

//codec:gen
type BlockEntityTagQuery struct {
	TransactionID int32 `mc:"VarInt"`
	Location      pk.Position
}

func (*BlockEntityTagQuery) PacketID() packetid.ServerboundPacketID {
	return packetid.ServerboundBlockEntityTagQuery
}

func init() {
	registerPacket(packetid.ServerboundBlockEntityTagQuery, func() ServerboundPacket {
		return &BlockEntityTagQuery{}
	})
}
