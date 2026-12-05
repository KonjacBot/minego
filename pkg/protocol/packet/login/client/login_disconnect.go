package client

import (
	"github.com/KonjacBot/minego/v2/pkg/mc/chat"
	"github.com/KonjacBot/minego/v2/pkg/mc/data/packetid"
)

//codec:gen
type LoginLoginDisconnect struct {
	Reason chat.JsonMessage
}

func (*LoginLoginDisconnect) PacketID() packetid.ClientboundPacketID {
	return packetid.ClientboundLoginLoginDisconnect
}

func init() {
	registerPacket(packetid.ClientboundLoginLoginDisconnect, func() ClientboundPacket {
		return &LoginLoginDisconnect{}
	})
}
