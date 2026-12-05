package client

import "github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"

//codec:gen
type ConfigFinishConfiguration struct {
}

func (*ConfigFinishConfiguration) PacketID() packetid.ClientboundPacketID {
	return packetid.ClientboundConfigFinishConfiguration
}

func init() {
	registerPacket(packetid.ClientboundConfigFinishConfiguration, func() ClientboundPacket {
		return &ConfigFinishConfiguration{}
	})
}
