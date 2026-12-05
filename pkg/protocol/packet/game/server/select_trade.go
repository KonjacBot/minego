package server

import "github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"

//codec:gen
type SelectTrade struct {
	SelectedSlot int32 `mc:"VarInt"`
}

func (*SelectTrade) PacketID() packetid.ServerboundPacketID {
	return packetid.ServerboundSelectTrade
}

func init() {
	registerPacket(packetid.ServerboundSelectTrade, func() ServerboundPacket {
		return &SelectTrade{}
	})
}
