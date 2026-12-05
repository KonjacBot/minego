package client

import "github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"

//codec:gen
type ConfigKeepAlive struct {
	ID int64
}

func (*ConfigKeepAlive) PacketID() packetid.ClientboundPacketID {
	return packetid.ClientboundConfigKeepAlive
}

func init() {
	registerPacket(packetid.ClientboundConfigKeepAlive, func() ClientboundPacket {
		return &ConfigKeepAlive{}
	})
}
