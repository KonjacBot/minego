package server

import "github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"

//codec:gen
type LoginLoginAcknowledged struct {
}

func (*LoginLoginAcknowledged) PacketID() packetid.ServerboundPacketID {
	return packetid.ServerboundLoginLoginAcknowledged
}

func init() {
	registerPacket(packetid.ServerboundLoginLoginAcknowledged, func() ServerboundPacket {
		return &LoginLoginAcknowledged{}
	})
}
