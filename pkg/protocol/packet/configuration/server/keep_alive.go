package server

import "github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"

//codec:gen
type ConfigKeepAlive struct {
	ID int64
}

func (*ConfigKeepAlive) PacketID() packetid.ServerboundPacketID {
	return packetid.ServerboundConfigKeepAlive
}

func init() {
	registerPacket(packetid.ServerboundConfigKeepAlive, func() ServerboundPacket {
		return &ConfigKeepAlive{}
	})
}
