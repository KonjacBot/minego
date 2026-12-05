package server

import "github.com/KonjacBot/minego/v2/pkg/mc/data/packetid"

//codec:gen
type LoginKey struct {
	SharedSecret []byte `mc:"ByteArray"`
	VerifyToken  []byte `mc:"ByteArray"`
}

func (*LoginKey) PacketID() packetid.ServerboundPacketID {
	return packetid.ServerboundLoginKey
}

func init() {
	registerPacket(packetid.ServerboundLoginKey, func() ServerboundPacket {
		return &LoginKey{}
	})
}
