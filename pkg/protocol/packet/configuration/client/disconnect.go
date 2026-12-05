package client

import (
	"github.com/KonjacBot/minego/v2/pkg/mc/chat"
	"github.com/KonjacBot/minego/v2/pkg/mc/data/packetid"
)

//codec:gen
type ConfigDisconnect struct {
	Reason chat.Message
}

func (*ConfigDisconnect) PacketID() packetid.ClientboundPacketID {
	return packetid.ClientboundConfigDisconnect
}

func init() {
	registerPacket(packetid.ClientboundConfigDisconnect, func() ClientboundPacket {
		return &ConfigDisconnect{}
	})
}
