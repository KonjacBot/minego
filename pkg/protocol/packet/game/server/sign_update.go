package server

import (
	"github.com/KonjacBot/minego/v2/pkg/mc/data/packetid"
	pk "github.com/KonjacBot/minego/v2/pkg/mc/net/packet"
)

//codec:gen
type SignUpdate struct {
	Location                   pk.Position
	IsFrontText                bool
	Line1, Line2, Line3, Line4 string
}

func (*SignUpdate) PacketID() packetid.ServerboundPacketID {
	return packetid.ServerboundSignUpdate
}

func init() {
	registerPacket(packetid.ServerboundSignUpdate, func() ServerboundPacket {
		return &SignUpdate{}
	})
}
