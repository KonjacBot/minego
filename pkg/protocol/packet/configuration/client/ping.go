package client

import "github.com/KonjacBot/minego/v2/pkg/mc/data/packetid"

//codec:gen
type ConfigPing struct {
	ID int32
}

func (*ConfigPing) PacketID() packetid.ClientboundPacketID {
	return packetid.ClientboundConfigPing
}

func init() {
	registerPacket(packetid.ClientboundConfigPing, func() ClientboundPacket {
		return &ConfigPing{}
	})
}
