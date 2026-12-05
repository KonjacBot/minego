package server

import "github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"

//codec:gen
type AcceptTeleportation struct {
	TeleportID int32 `mc:"VarInt"`
}

func (*AcceptTeleportation) PacketID() packetid.ServerboundPacketID {
	return packetid.ServerboundAcceptTeleportation
}

func init() {
	registerPacket(packetid.ServerboundAcceptTeleportation, func() ServerboundPacket {
		return &AcceptTeleportation{}
	})
}
