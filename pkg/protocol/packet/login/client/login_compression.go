package client

import "github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"

//codec:gen
type LoginLoginCompression struct {
	Threshold int32 `mc:"VarInt"`
}

func (*LoginLoginCompression) PacketID() packetid.ClientboundPacketID {
	return packetid.ClientboundLoginLoginCompression
}

func init() {
	registerPacket(packetid.ClientboundLoginLoginCompression, func() ClientboundPacket {
		return &LoginLoginCompression{}
	})
}
