package client

import (
	"github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"
	"github.com/KonjacBot/minego/v3/pkg/mc/nbt"
)

//codec:gen
type RegistryData struct {
	Entry   string `mc:"Identifier"`
	HasData bool
	//opt:optional:HasData
	Data nbt.RawMessage `mc:"NBT"`
}

//codec:gen
type ConfigRegistryData struct {
	RegistryID string `mc:"Identifier"`
	Data       []RegistryData
}

func (*ConfigRegistryData) PacketID() packetid.ClientboundPacketID {
	return packetid.ClientboundConfigRegistryData
}

func init() {
	registerPacket(packetid.ClientboundConfigRegistryData, func() ClientboundPacket {
		return &ConfigRegistryData{}
	})
}
