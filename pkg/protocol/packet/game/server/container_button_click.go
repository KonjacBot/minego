package server

import "github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"

//codec:gen
type ContainerButtonClick struct {
	WindowID int32 `mc:"VarInt"`
	ButtonID int32 `mc:"VarInt"`
}

func (*ContainerButtonClick) PacketID() packetid.ServerboundPacketID {
	return packetid.ServerboundContainerButtonClick
}

func init() {
	registerPacket(packetid.ServerboundContainerButtonClick, func() ServerboundPacket {
		return &ContainerButtonClick{}
	})
}
