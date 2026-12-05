package client

import "github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"

//codec:gen
type ConfigCustomPayload struct {
	Channel string `mc:"Identifier"`
	Data    []byte `mc:"ByteArray"`
}

func (*ConfigCustomPayload) PacketID() packetid.ClientboundPacketID {
	return packetid.ClientboundConfigCustomPayload
}

func init() {
	registerPacket(packetid.ClientboundConfigCustomPayload, func() ClientboundPacket {
		return &ConfigCustomPayload{}
	})
}
