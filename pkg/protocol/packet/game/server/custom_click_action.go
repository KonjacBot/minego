package server

import (
	"github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"
	"github.com/KonjacBot/minego/v3/pkg/mc/nbt"
)

//codec:gen
type CustomClickAction struct {
	ID      string         `mc:"Identifier"`
	Payload nbt.RawMessage `mc:"NBT"`
}

func (*CustomClickAction) PacketID() packetid.ServerboundPacketID {
	return packetid.ServerboundCustomClickAction
}

func init() {
	registerPacket(packetid.ServerboundCustomClickAction, func() ServerboundPacket {
		return &CustomClickAction{}
	})
}
