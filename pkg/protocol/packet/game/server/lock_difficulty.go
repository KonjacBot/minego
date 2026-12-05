package server

import "github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"

//codec:gen
type LockDifficulty struct {
	Locked bool
}

func (*LockDifficulty) PacketID() packetid.ServerboundPacketID {
	return packetid.ServerboundLockDifficulty
}

func init() {
	registerPacket(packetid.ServerboundLockDifficulty, func() ServerboundPacket {
		return &LockDifficulty{}
	})
}
