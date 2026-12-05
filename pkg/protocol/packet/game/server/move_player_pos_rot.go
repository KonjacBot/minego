package server

import "github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"

//codec:gen
type MovePlayerPosRot struct {
	X, FeetY, Z float64
	XRot, YRot  float32
	Flags       int8
}

func (*MovePlayerPosRot) PacketID() packetid.ServerboundPacketID {
	return packetid.ServerboundMovePlayerPosRot
}

func init() {
	registerPacket(packetid.ServerboundMovePlayerPosRot, func() ServerboundPacket {
		return &MovePlayerPosRot{}
	})
}
